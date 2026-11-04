package cli

import (
	"context"
	"fmt"

	"claude-switch/internal/claude"
)

const claudeCodeURL = "https://claude.com/claude-code"

// runDoubleClick serves users who open ccs.exe from File Explorer: the first
// time it offers to install, afterward it shows the account menu.
func (a *App) runDoubleClick(ctx context.Context) error {
	if a.isInstalled() {
		return a.cmdMenu(ctx)
	}

	a.writeln("Welcome to ccs, the Claude Code account switcher.")
	a.writeln()
	if !a.confirmDefaultYes("Install ccs for your user account? [Y/n] ") {
		a.writeln("Canceled")
		return nil
	}
	a.writeln()
	return a.cmdInstall()
}

func (a *App) cmdInstall() error {
	a.writeln("Installing ccs for your user account...")
	res, err := a.install()
	if err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}

	a.writef("  Installed %s\n", res.Exe)
	switch {
	case res.PathChanged:
		a.writef("  Added %s to your PATH\n", res.Dir)
	case !res.OnPath:
		a.writef("  Add %s to your PATH to run ccs from any terminal\n", res.Dir)
	}
	a.writeln()

	if !claude.IsCLIInstalled() {
		a.writef("Claude Code is not installed yet. Install it first: %s\n\n", claudeCodeURL)
	}
	a.offerToSaveCurrentAccount()

	a.writeln("Next steps:")
	a.writeln("  1. Open a new terminal window (PowerShell, Command Prompt or the VS Code terminal).")
	a.writeln("  2. Run 'ccs login <email>' once for each Claude account.")
	a.writeln("  3. Run 'ccs' at any time to switch accounts.")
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

	if a.confirmDefaultYes(fmt.Sprintf("Save the account you are logged in with (%s) now? [Y/n] ", acct.Email)) {
		if err := a.cmdAdd(""); err != nil {
			a.writef("Could not save it: %s\n", formatError(err))
		}
	}
	a.writeln()
}

func (a *App) cmdUninstall() error {
	prompt := fmt.Sprintf("Remove ccs from this computer? Saved accounts in %s are kept. [y/N] ", a.store.Root())
	if !a.confirm(prompt) {
		a.writeln("Canceled")
		return nil
	}
	if err := a.uninstall(); err != nil {
		return fmt.Errorf("uninstall failed: %w", err)
	}

	a.writef("ccs was removed. To delete the saved accounts as well, delete %s.\n", a.store.Root())
	return nil
}
