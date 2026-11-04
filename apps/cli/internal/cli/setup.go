package cli

import (
	"context"
	"errors"

	"claude-switch/internal/claude"
)

const claudeCodeURL = "https://claude.com/claude-code"

// runDoubleClick serves users who open ccs.exe from File Explorer: the first
// time it offers to install, afterward it shows the account menu.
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
	return a.cmdInstall()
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
	}
	a.writeln()

	if !claude.IsCLIInstalled() {
		a.writeln(a.t(msgClaudeMissing, claudeCodeURL))
		a.writeln()
	}
	a.offerToSaveCurrentAccount()

	a.writeln(a.t(msgNextSteps))
	for _, step := range []msgKey{msgStep1, msgStep2, msgStep3, msgStep4} {
		a.writeln(a.t(step))
	}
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

func (a *App) cmdUninstall() error {
	if !a.confirm(a.t(msgUninstallPrompt, a.store.Root())) {
		a.writeln(a.t(msgCanceled))
		return nil
	}
	if err := a.uninstall(); err != nil {
		return errors.New(a.t(msgErrUninstallFailed, err))
	}

	a.writeln(a.t(msgUninstalled, a.store.Root()))
	return nil
}
