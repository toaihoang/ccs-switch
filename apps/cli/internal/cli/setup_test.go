package cli

import (
	"strings"
	"testing"

	"claude-switch/internal/install"
)

// stubInstall makes a.install succeed and reports whether it ran.
func stubInstall(a *App) *bool {
	called := false
	a.install = func() (install.Result, error) {
		called = true
		return install.Result{Dir: `C:\ccs`, Exe: `C:\ccs\ccs.exe`, PathChanged: true, OnPath: true}, nil
	}
	return &called
}

func TestInstallOffersToSaveTheLoggedInAccount(t *testing.T) {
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
	for _, want := range []string{`Added C:\ccs to your PATH`, "Next steps:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("install output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestDoubleClick(t *testing.T) {
	t.Run("not installed installs after confirmation", func(t *testing.T) {
		a, _ := newTestApp(t, "\n")
		installed := stubInstall(a)

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !*installed {
			t.Error("install was not called")
		}
	})

	t.Run("not installed and declined", func(t *testing.T) {
		a, out := newTestApp(t, "n\n")

		if err := a.runDoubleClick(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Canceled") {
			t.Errorf("output = %q, want it to contain Canceled", out.String())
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
