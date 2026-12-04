package cli

import (
	"context"
	"errors"
	"runtime"

	"toa/internal/claude"
)

const claudeCodeURL = "https://claude.com/claude-code"

// runDoubleClick serves people who never open a terminal. The first time, it
// installs toa and walks through adding accounts in the same window; after
// that (File Explorer or the Start menu shortcut) it shows the account menu.
func (a *App) runDoubleClick(ctx context.Context) error {
	if a.isInstalled() {
		return a.cmdMenu(ctx)
	}

	a.writeln(a.t(msgWelcome))
	a.writeln()
	if !a.confirmDefaultYes(a.t(msgInstallPrompt)) {
		a.writeln(a.t(msgCanceled))
		return nil
	}
	a.writeln()

	if err := a.cmdInstall(); err != nil {
		return err
	}
	a.addAccounts(ctx)
	a.offerStatusLine()
	a.ensureSchedule()
	a.ensureTray(true)
	a.writeln(a.t(msgAllSet))
	return nil
}

// runInstallCommand is "toa install" from a terminal: install, then point to
// the commands instead of asking questions.
func (a *App) runInstallCommand() error {
	if err := a.cmdInstall(); err != nil {
		return err
	}
	a.offerStatusLine()
	a.ensureSchedule()
	a.ensureTray(true)
	a.writeln(a.t(msgNextSteps))
	for _, step := range []msgKey{msgStep1, msgStep2, msgStep3, msgStep4} {
		a.writeln(a.t(step))
	}
	return nil
}

func (a *App) cmdInstall() error {
	a.writeln(a.t(msgInstalling))
	res, err := a.install()
	if err != nil {
		return errors.New(a.t(msgErrInstallFailed, err))
	}

	a.writeln(a.t(msgInstalledAt, res.Exe))
	switch {
	case res.PathChanged:
		a.writeln(a.t(msgAddedToPath, res.Dir))
	case !res.OnPath:
		a.writeln(a.t(msgAddToPath, res.Dir))
		if runtime.GOOS == "darwin" {
			a.writeln(a.t(msgAddToPathZsh))
		}
	}
	if res.StartMenu {
		a.writeln(a.t(msgAddedToStartMenu))
	}
	if res.AppsList {
		a.writeln(a.t(msgAddedToApps))
	}
	a.writeln()

	if !a.hasClaudeCLI() {
		a.writeln(a.t(msgClaudeMissing, claudeCodeURL))
		a.writeln()
	}
	a.offerToSaveCurrentAccount()
	return nil
}

func (a *App) offerToSaveCurrentAccount() {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return
	}
	acct := live.AccountInfo()
	if _, saved := a.store.FindByUUID(acct.UUID); saved {
		return
	}

	if a.confirmDefaultYes(a.t(msgSaveCurrentPrompt, acct.Email)) {
		if err := a.cmdAdd(""); err != nil {
			a.writeln(a.t(msgCouldNotSave, a.formatError(err)))
		}
	}
	a.writeln()
}

// addAccounts offers to add accounts one after another. The first offer
// defaults to yes, later ones to no, so pressing Enter never loops.
func (a *App) addAccounts(ctx context.Context) {
	if !a.hasClaudeCLI() {
		return
	}
	for {
		list, _ := a.store.List()
		if len(list) == 0 {
			if !a.confirmDefaultYes(a.t(msgAddFirstPrompt)) {
				return
			}
		} else if !a.confirm(a.t(msgAddAnotherPrompt)) {
			a.writeln()
			return
		}

		if err := a.addAccountInteractive(ctx); err != nil {
			a.writeln(a.formatError(err))
		}
		a.writeln()
	}
}

// addAccountInteractive asks for an optional email and logs in through the browser.
func (a *App) addAccountInteractive(ctx context.Context) error {
	a.writeln(a.t(msgBrowserHint))
	email := a.readLine(a.t(msgEmailPrompt))
	if a.eof {
		return nil
	}
	return a.cmdLogin(ctx, email)
}

func (a *App) cmdUninstall() error {
	if !a.confirm(a.t(msgUninstallPrompt, a.store.Root())) {
		a.writeln(a.t(msgCanceled))
		return nil
	}
	// A schedule left behind would run a deleted executable every day.
	if a.scheduleDisable != nil {
		if err := a.scheduleDisable(); err != nil {
			a.writeln(a.scheduleError(err).Error())
		}
		// ~/.toa is kept: a later install should turn the schedule on again,
		// unless it was turned off on purpose.
		if cfg, err := a.loadConfig(); err == nil && cfg.Schedule == scheduleOn {
			a.saveScheduleChoice("")
		}
	}
	if a.forgetNotify != nil {
		_ = a.forgetNotify()
	}
	// A running icon keeps toa.exe open, which could then not be deleted.
	a.forgetTray()
	if err := a.uninstall(); err != nil {
		return errors.New(a.t(msgErrUninstallFailed, err))
	}

	a.writeln(a.t(msgUninstalled, a.store.Root()))
	return nil
}
