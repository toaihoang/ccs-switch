package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"

	"claude-switch/internal/claude"
	"claude-switch/internal/profile"
)

func (a *App) cmdUse(ctx context.Context, input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}

	target, err := a.store.Load(name)
	if err != nil {
		return err
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	alreadyActive, err := a.syncLiveBack(name)
	if err != nil {
		return err
	}
	if alreadyActive {
		a.writef("Already using %q (%s)\n", name, target.AccountInfo().Email)
		return nil
	}

	if err := claude.WriteSession(a.paths, target); err != nil {
		return err
	}

	a.writef("Switched to %q (%s)\n", name, target.AccountInfo().Email)
	a.printReloadHint(ctx)
	return nil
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
		return false, fmt.Errorf("the logged-in account (%s) is not saved; run 'ccs add' first so you do not lose that login", acct.Email)
	}

	saved, err := a.store.Load(owner)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(saved.Credentials, live.Credentials) {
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
	if err := checkProfileName(name); err != nil {
		return err
	}
	if owner, ok := a.store.FindByUUID(acct.UUID); ok && owner != name {
		return fmt.Errorf("account %s is already saved as %q (run 'ccs rm %s' to rename it)", acct.Email, owner, owner)
	}

	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}
	if err := a.store.Save(name, live); err != nil {
		return err
	}

	a.writef("Saved %q (%s)\n", name, acct.Email)
	return nil
}

func (a *App) cmdList() error {
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		a.writeln("No saved accounts. Add one with 'ccs login <email>'.")
		return nil
	}

	a.writef("%s:\n", countNoun(len(list), "saved account"))
	a.printProfiles(list, false)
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
		name = "(Not saved)"
	}
	a.writef("%s\t%s\t%s\n", name, acct.Email, capitalize(acct.Plan))
	return nil
}

func (a *App) cmdRemove(input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}
	if !a.confirm(fmt.Sprintf("Delete profile %q? [y/N] ", name)) {
		a.writeln("Canceled")
		return nil
	}
	if err := a.store.Remove(name); err != nil {
		return err
	}

	a.writef("Deleted %q (the logged-in account is not affected)\n", name)
	return nil
}

func (a *App) cmdLogin(ctx context.Context, email string) error {
	if email != "" && !claude.IsValidEmail(email) {
		return fmt.Errorf("invalid email %q", email)
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	// Save the outgoing account first: the login below overwrites its tokens.
	if _, err := a.saveLive(); err != nil && !errors.Is(err, claude.ErrNotLoggedIn) {
		return err
	}

	if err := claude.Login(ctx, email); err != nil {
		return err
	}

	name, err := a.saveLive()
	if err != nil {
		return err
	}

	a.writef("Logged in and saved profile %q\n", name)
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

	prompt := fmt.Sprintf("Log %s out of Claude Code? [y/N] ", acct.Email)
	if saved {
		prompt = fmt.Sprintf("Log %s out of Claude Code and delete profile %q? [y/N] ", acct.Email, name)
	}
	if !a.confirm(prompt) {
		a.writeln("Canceled")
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

	a.writef("Logged out %s. Run 'ccs <name>' or 'ccs login' to use another account.\n", acct.Email)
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
		if err := checkProfileName(name); err != nil {
			return "", err
		}
		if _, err := a.store.Load(name); err == nil {
			return "", fmt.Errorf("profile %q already exists for a different account", name)
		}
	}

	if err := a.store.Save(name, live); err != nil {
		return "", err
	}
	return name, nil
}

func (a *App) cmdMenu(ctx context.Context) error {
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		a.writeln("No saved accounts. Add one with 'ccs login <email>'.")
		a.writeln()
		a.printHelp()
		return nil
	}

	a.printProfiles(list, true)
	input := a.readLine("Choose a number (Enter to quit): ")
	if input == "" {
		return nil
	}
	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(list) {
		return fmt.Errorf("invalid choice %q", input)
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
		return fmt.Errorf("unknown command %q; see 'ccs --help'", topic)
	}
	a.printCommandHelp(c)
	return nil
}

// checkProfileName rejects command names: "ccs <name>" would run the command instead.
func checkProfileName(name string) error {
	if err := profile.ValidateName(name); err != nil {
		return err
	}
	if isCommandName(name) {
		return fmt.Errorf("name %q is a ccs command; choose another name", name)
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
