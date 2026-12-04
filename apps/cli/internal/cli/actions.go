package cli

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"

	"toa/internal/claude"
	"toa/internal/profile"
)

func (a *App) cmdUse(ctx context.Context, input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}
	a.autoSchedule()
	a.autoTray()

	target, err := a.store.Load(name)
	if err != nil {
		return err
	}
	// Two Claude Codes on one login would sign each other out.
	if a.running(target.AccountInfo().UUID) {
		return errors.New(a.t(msgErrUseRunning, name))
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	alreadyActive, err := a.syncLiveBack(name)
	if err != nil {
		return err
	}
	if alreadyActive {
		a.writeln(a.t(msgAlreadyUsing, name, target.AccountInfo().Email))
		return nil
	}

	target, revoked, err := a.handOver(ctx, name)
	if err != nil {
		return err
	}

	a.writeln(a.t(msgSwitched, name, target.AccountInfo().Email))
	if revoked {
		a.writeln(a.t(msgUseRevoked, target.AccountInfo().Email))
	}
	a.printReloadHint(ctx)
	return nil
}

// handOver gives Claude Code the login of profile name, renewed first if it
// is about to expire, so Claude Code gets a fresh token rather than one that
// sat unused. It holds the profile's lock throughout: a renewal by another toa
// rotates the token, and the one read before it would no longer work.
func (a *App) handOver(ctx context.Context, name string) (target claude.Session, revoked bool, err error) {
	unlock, err := a.waitLock(ctx, name)
	if err != nil {
		return claude.Session{}, false, err
	}
	defer unlock()

	revoked = a.renewLocked(ctx, name, false).outcome == refreshRevoked
	if target, err = a.store.Load(name); err != nil {
		return claude.Session{}, false, err
	}
	if err := claude.WriteSession(a.paths, target); err != nil {
		return claude.Session{}, false, err
	}
	return target, revoked, nil
}

// syncLiveBack saves the live tokens first: Claude Code rotates refresh tokens, so the saved copy goes stale.
func (a *App) syncLiveBack(target string) (bool, error) {
	live, err := claude.ReadSession(a.paths)
	if errors.Is(err, claude.ErrNotLoggedIn) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	acct := live.AccountInfo()
	owner, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		return false, errors.New(a.t(msgErrNotSaved, acct.Email))
	}

	saved, err := a.store.Load(owner)
	if err != nil {
		return false, err
	}
	usageChanged := len(live.Usage) > 0 && !bytes.Equal(saved.Usage, live.Usage)
	if usageChanged || !bytes.Equal(saved.Credentials, live.Credentials) {
		if err := a.store.Save(owner, live); err != nil {
			return false, err
		}
	}
	return owner == target, nil
}

func (a *App) cmdAdd(name string) error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	if name == "" {
		name = acct.Email
	}
	if err := a.checkProfileName(name); err != nil {
		return err
	}
	if owner, ok := a.store.FindByUUID(acct.UUID); ok && owner != name {
		return errors.New(a.t(msgErrAlreadySavedAs, acct.Email, owner, owner))
	}

	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}
	if err := a.store.Save(name, live); err != nil {
		return err
	}

	a.writeln(a.t(msgSaved, name, acct.Email))
	return nil
}

// captureLive saves the live login and its cached limits into their profile so
// listings are current. It is best effort: an unsaved account is simply skipped.
func (a *App) captureLive() {
	_, _ = a.syncLiveBack("")
	a.captureRuns()
}

// cmdList prints the compact table, or with -l the detailed cards.
func (a *App) cmdList(ctx context.Context, flag string) error {
	long, asJSON := false, false
	switch flag {
	case "":
	case "-l", "--long":
		long = true
	case jsonFlag:
		asJSON = true
	default:
		return errors.New(a.t(msgErrUnknownFlag, flag))
	}

	a.captureLive()
	a.autoRefresh(ctx)
	a.autoSchedule()
	a.autoTray()
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if asJSON {
		return a.printJSON(list) // Nothing else, so scripts can parse all of it.
	}
	if len(list) == 0 {
		a.writeln(a.t(msgNoAccounts))
		return nil
	}

	if long {
		if len(list) == 1 {
			a.writeln(a.t(msgSavedAccountsOne))
		} else {
			a.writeln(a.t(msgSavedAccountsMany, len(list)))
		}
		a.printProfiles(list, false)
	} else {
		a.printTable(list, false)
	}
	a.notifyUpdate(ctx)
	return nil
}

func (a *App) cmdCurrent() error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	name, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		name = a.t(msgNotSaved)
	}
	a.writef("%s\t%s\t%s\n", name, acct.Email, capitalize(acct.Plan))
	return nil
}

func (a *App) cmdRemove(input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}
	if !a.confirm(a.t(msgDeletePrompt, name)) {
		a.writeln(a.t(msgCanceled))
		return nil
	}
	if err := a.store.Remove(name); err != nil {
		return err
	}

	a.writeln(a.t(msgDeleted, name))
	return nil
}

func (a *App) cmdLogin(ctx context.Context, email string) error {
	if email != "" && !claude.IsValidEmail(email) {
		return errors.New(a.t(msgErrInvalidEmail, email))
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	// Save the outgoing account first: the login below overwrites its tokens.
	if _, err := a.saveLive(); err != nil && !errors.Is(err, claude.ErrNotLoggedIn) {
		return err
	}

	if err := a.login(ctx, email); err != nil {
		return err
	}

	name, err := a.saveLive()
	if err != nil {
		return err
	}

	a.writeln(a.t(msgLoggedInSaved, name))
	a.printReloadHint(ctx)
	return nil
}

// cmdLogout also deletes the profile, because logging out may revoke its tokens.
func (a *App) cmdLogout(ctx context.Context) error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	name, saved := a.store.FindByUUID(acct.UUID)

	prompt := a.t(msgLogoutPrompt, acct.Email)
	if saved {
		prompt = a.t(msgLogoutDeletePrompt, acct.Email, name)
	}
	if !a.confirm(prompt) {
		a.writeln(a.t(msgCanceled))
		return nil
	}

	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}
	if err := claude.Logout(ctx); err != nil {
		return err
	}
	if saved {
		if err := a.store.Remove(name); err != nil {
			return err
		}
	}

	a.writeln(a.t(msgLoggedOut, acct.Email))
	return nil
}

func (a *App) saveLive() (string, error) {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return "", err
	}

	acct := live.AccountInfo()
	name, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		name = acct.Email
		if err := a.checkProfileName(name); err != nil {
			return "", err
		}
		if _, err := a.store.Load(name); err == nil {
			return "", errors.New(a.t(msgErrProfileTaken, name))
		}
	}

	if err := a.store.Save(name, live); err != nil {
		return "", err
	}
	return name, nil
}

func (a *App) cmdMenu(ctx context.Context) error {
	a.captureLive()
	a.autoRefresh(ctx)
	a.autoSchedule()
	a.autoTray()
	a.reopenTray()
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		a.writeln(a.t(msgNoAccounts))
		if a.hasClaudeCLI() && a.confirmDefaultYes(a.t(msgAddFirstPrompt)) {
			return a.addAccountInteractive(ctx)
		}
		return nil
	}

	if a.openKeys != nil {
		if keys, err := a.openKeys(); err == nil {
			a.notifyUpdate(ctx)
			return a.menuInteractive(ctx, list, keys)
		}
	}

	a.printTable(list, true)
	a.notifyUpdate(ctx)
	a.writeln()
	input := strings.ToLower(a.readLine(a.t(msgMenuPrompt)))
	switch input {
	case "":
		return nil
	case "a", "+":
		return a.addAccountInteractive(ctx)
	}
	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(list) {
		return errors.New(a.t(msgErrInvalidChoice, input))
	}
	return a.cmdUse(ctx, list[n-1].Name)
}

func (a *App) cmdHelp(topic string) error {
	if topic == "" {
		a.printHelp()
		return nil
	}

	c, ok := findCommand(topic)
	if !ok {
		return errors.New(a.t(msgErrUnknownCommand, topic))
	}
	a.printCommandHelp(c)
	return nil
}

// checkProfileName rejects command names: "toa <name>" would run the command instead.
func (a *App) checkProfileName(name string) error {
	if err := profile.ValidateName(name); err != nil {
		return err
	}
	if isCommandName(name) {
		return errors.New(a.t(msgErrNameIsCommand, name))
	}
	return nil
}

func (a *App) activeUUID() string {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return ""
	}
	return live.AccountInfo().UUID
}
