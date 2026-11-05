package cli

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"toa/internal/install"
)

// stubInstall makes a.install succeed and reports whether it ran.
func stubInstall(a *App) *bool {
	called := false
	a.install = func() (install.Result, error) {
		called = true
		return install.Result{
			Dir: `C:\toa`, Exe: `C:\toa\toa.exe`,
			PathChanged: true, OnPath: true, StartMenu: true, AppsList: true,
		}, nil
	}
	return &called
}

// stubLogin makes a.login act like a successful browser login: each call logs
// in a new account and records the email it was given.
func stubLogin(t *testing.T, a *App) *[]string {
	t.Helper()
	var emails []string
	a.login = func(_ context.Context, email string) error {
		emails = append(emails, email)
		n := len(emails)
		login(t, a, fmt.Sprintf("uuid-%d", n), fmt.Sprintf("user%d@example.com", n), "ref")
		return nil
	}
	return &emails
}

func TestInstallCommandSavesLoggedInAccountAndPrintsCommands(t *testing.T) {
	a, out := newTestApp(t, "\n") // Enter accepts the default "yes".
	installed := stubInstall(a)
	login(t, a, "uuid-a", "alice@example.com", "refA")

	mustRun(t, a, "install")

	if !*installed {
		t.Fatal("install was not called")
	}
	if _, err := a.store.Load("alice@example.com"); err != nil {
		t.Errorf("logged-in account was not saved: %v", err)
	}
	for _, want := range []string{`Added C:\toa to your PATH`, "Start menu", "Settings > Apps", "Next steps:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("install output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestDoubleClickGuidesThroughAddingAccounts(t *testing.T) {
	// Enter to install, Enter to add a first account, an email, "y" for a
	// second account, Enter to skip its email, then Enter for "no more".
	a, out := newTestApp(t, "\n\nalice@example.com\ny\n\n\n")
	installed := stubInstall(a)
	emails := stubLogin(t, a)

	if err := a.runDoubleClick(t.Context()); err != nil {
		t.Fatal(err)
	}

	if !*installed {
		t.Error("install was not called")
	}
	if got := *emails; len(got) != 2 || got[0] != "alice@example.com" || got[1] != "" {
		t.Errorf("logins = %q, want [alice@example.com \"\"]", got)
	}
	if list, _ := a.store.List(); len(list) != 2 {
		t.Errorf("saved profiles = %d, want 2", len(list))
	}
	if !strings.Contains(out.String(), "All set!") {
		t.Errorf("output does not end with the closing hint:\n%s", out.String())
	}
}

func TestDoubleClick(t *testing.T) {
	t.Run("declined", func(t *testing.T) {
		a, out := newTestApp(t, "n\n")

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Canceled") {
			t.Errorf("output = %q, want it to contain Canceled", out.String())
		}
	})

	t.Run("closed input never logs in", func(t *testing.T) {
		a, _ := newTestApp(t, "\n") // Installs, then input ends at the first account prompt.
		stubInstall(a)

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("without Claude Code no account is offered", func(t *testing.T) {
		a, out := newTestApp(t, "\n\n")
		stubInstall(a)
		a.hasClaudeCLI = func() bool { return false }

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Claude Code is not installed") {
			t.Errorf("output does not explain that Claude Code is missing:\n%s", out.String())
		}
	})

	t.Run("installed shows the menu", func(t *testing.T) {
		a, out := newTestApp(t, "")
		a.isInstalled = func() bool { return true }

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "No saved accounts") {
			t.Errorf("output = %q, want the empty menu", out.String())
		}
	})
}

func TestMenuAddsAccountWithA(t *testing.T) {
	a, _ := newTestApp(t, "a\nbob@example.com\n")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	emails := stubLogin(t, a)

	mustRun(t, a)

	if got := *emails; len(got) != 1 || got[0] != "bob@example.com" {
		t.Errorf("logins = %q, want [bob@example.com]", got)
	}
}

func TestUninstall(t *testing.T) {
	tests := []struct {
		name       string
		stdin      string
		wantCalled bool
	}{
		{"confirmed", "y\n", true},
		{"default is no", "\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, _ := newTestApp(t, tt.stdin)
			called := false
			a.uninstall = func() error {
				called = true
				return nil
			}

			mustRun(t, a, "uninstall")
			if called != tt.wantCalled {
				t.Errorf("uninstall called = %v, want %v", called, tt.wantCalled)
			}
		})
	}
}
