package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"toa/internal/claude"
	"toa/internal/i18n"
	"toa/internal/install"
	"toa/internal/profile"
)

func newTestApp(t *testing.T, stdin string) (*App, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	live := filepath.Join(dir, "live")
	if err := os.MkdirAll(live, 0o700); err != nil {
		t.Fatal(err)
	}

	out := &bytes.Buffer{}
	store := profile.NewStore(filepath.Join(dir, "store"))
	return &App{
		paths: claude.Paths{
			Credentials: filepath.Join(live, ".credentials.json"),
			Config:      filepath.Join(live, ".claude.json"),
			Settings:    filepath.Join(live, "settings.json"),
		},
		store:       store,
		configPath:  filepath.Join(store.Root(), "config.json"),
		version:     "test",
		in:          bufio.NewScanner(strings.NewReader(stdin)),
		out:         out,
		lang:        i18n.English,
		getenv:      func(string) string { return "" },
		detectLang:  func() i18n.Lang { return i18n.English },
		isRunning:   func(context.Context) bool { return false },
		isInstalled: func() bool { return false },
		install: func() (install.Result, error) {
			t.Error("install called unexpectedly")
			return install.Result{}, nil
		},
		uninstall: func() error {
			t.Error("uninstall called unexpectedly")
			return nil
		},
		login: func(context.Context, string) error {
			t.Error("login called unexpectedly; it would open a browser")
			return nil
		},
		hasClaudeCLI: func() bool { return true },
	}, out
}

func login(t *testing.T, a *App, uuid, email, token string) {
	t.Helper()
	sess := claude.Session{
		Credentials: fmt.Appendf(nil, `{"claudeAiOauth":{"refreshToken":%q}}`, token),
		Account:     json.RawMessage(fmt.Sprintf(`{"accountUuid":%q,"emailAddress":%q}`, uuid, email)),
	}
	if err := claude.WriteSession(a.paths, sess); err != nil {
		t.Fatal(err)
	}
}

func mustRun(t *testing.T, a *App, args ...string) {
	t.Helper()
	if err := a.Run(t.Context(), args); err != nil {
		t.Fatalf("toa %s: %v", strings.Join(args, " "), err)
	}
}

func liveEmail(t *testing.T, a *App) string {
	t.Helper()
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		t.Fatal(err)
	}
	return live.AccountInfo().Email
}

func TestUseSwitchesAndSyncsRefreshedTokensBack(t *testing.T) {
	a, _ := newTestApp(t, "")

	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")

	// Claude Code refreshes bob's token while bob is active.
	login(t, a, "uuid-b", "bob@example.com", "refB2")

	mustRun(t, a, "alice")
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Fatalf("live account = %s, want alice@example.com", got)
	}

	saved, err := a.store.Load("bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(saved.Credentials, []byte("refB2")) {
		t.Errorf("bob's refreshed token was not synced back: %s", saved.Credentials)
	}

	mustRun(t, a, "use", "bob")
	if got := liveEmail(t, a); got != "bob@example.com" {
		t.Errorf("live account = %s, want bob@example.com", got)
	}
}

func TestUseRefusesWhenLiveAccountIsNotSaved(t *testing.T) {
	a, _ := newTestApp(t, "")

	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-x", "unsaved@example.com", "refX")

	err := a.Run(t.Context(), []string{"alice"})
	if err == nil || !strings.Contains(a.formatError(err), "is not saved") {
		t.Fatalf("Run(alice) error = %v, want refusal for an unsaved account", err)
	}
	if got := liveEmail(t, a); got != "unsaved@example.com" {
		t.Errorf("live account changed to %s despite the refusal", got)
	}
}

func TestAddRejectsDuplicateAccountAndCommandNames(t *testing.T) {
	a, _ := newTestApp(t, "")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")

	if err := a.Run(t.Context(), []string{"add", "other"}); err == nil {
		t.Error("add other: error = nil, want an error for an account saved under another name")
	}
	if err := a.Run(t.Context(), []string{"add", "ls"}); err == nil {
		t.Error("add ls: error = nil, want an error for a name that is a command")
	}
}

func TestMenuAndRemove(t *testing.T) {
	a, _ := newTestApp(t, "1\ny\n")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")

	mustRun(t, a) // The menu lists profiles sorted by name, so "1" picks alice.
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Fatalf("menu choice 1: live account = %s, want alice@example.com", got)
	}

	mustRun(t, a, "rm", "alice")
	if _, err := a.store.Load("alice@example.com"); err == nil {
		t.Error("alice@example.com still exists after rm was confirmed")
	}
}

func TestArgumentErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"missing argument", []string{"rm"}, "Wrong number of arguments; usage: toa rm <name>"},
		{"unknown flag", []string{"--foo"}, `Unknown flag "--foo"`},
		{"unknown command", []string{"foo", "bar"}, `Unknown command "foo"`},
		{"help for unknown command", []string{"help", "nope"}, `Unknown command "nope"`},
		{"unsafe email", []string{"login", "a&b@example.com"}, "Invalid email"},
		{"unknown profile", []string{"nobody"}, `No such profile "nobody"; see 'toa ls'`},
		{"invalid language", []string{"lang", "fr"}, `Unknown language "fr"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, _ := newTestApp(t, "")
			err := a.Run(t.Context(), tt.args)
			if err == nil || !strings.Contains(a.formatError(err), tt.wantErr) {
				t.Errorf("Run(%q) error = %v, want a message containing %q", tt.args, err, tt.wantErr)
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	a, out := newTestApp(t, "")

	mustRun(t, a, "--version")
	if got := out.String(); got != "toa test\n" {
		t.Errorf("--version output = %q, want %q", got, "toa test\n")
	}

	out.Reset()
	mustRun(t, a, "ls", "-h")
	if got := out.String(); !strings.Contains(got, "ALIASES") || !strings.Contains(got, "list") {
		t.Errorf("ls -h output is missing the aliases:\n%s", got)
	}

	out.Reset()
	mustRun(t, a, "--help")
	for i := range commands {
		if c := &commands[i]; !strings.Contains(out.String(), a.t(c.Short)) {
			t.Errorf("--help output is missing command %q", c.Name)
		}
	}
}

func TestFormatError(t *testing.T) {
	a, _ := newTestApp(t, "")
	got := a.formatError(claude.ErrNotLoggedIn)
	if !strings.HasPrefix(got, "Not logged in") || !strings.Contains(got, "toa login") {
		t.Errorf("formatError(ErrNotLoggedIn) = %q, want a capitalized message with a hint", got)
	}
}

func TestExpiryOf(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		expires time.Time
		want    string
	}{
		{"unknown", time.Time{}, "-"},
		{"past", now.Add(-time.Hour), "due for renewal (2026-11-04)"},
		{"today", now.Add(time.Hour), "expires today (2026-11-04)"},
		{"one day", now.AddDate(0, 0, 1), "valid until 2026-11-05 (1 day left)"},
		{"thirty days", now.AddDate(0, 0, 30), "valid until 2026-12-04 (30 days left)"},
	}
	a, _ := newTestApp(t, "")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := a.expiryOf(tt.expires, now); got != tt.want {
				t.Errorf("expiryOf(%v) = %q, want %q", tt.expires, got, tt.want)
			}
		})
	}
}
