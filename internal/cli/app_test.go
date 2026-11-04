package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-switch/internal/claude"
	"claude-switch/internal/profile"
)

// newTestApp returns an App that works only inside a temp dir and reads input from stdin.
func newTestApp(t *testing.T, stdin string) (*App, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	live := filepath.Join(dir, "live")
	if err := os.MkdirAll(live, 0o700); err != nil {
		t.Fatal(err)
	}

	out := &bytes.Buffer{}
	return &App{
		paths: claude.Paths{
			Credentials: filepath.Join(live, ".credentials.json"),
			Config:      filepath.Join(live, ".claude.json"),
		},
		store:     profile.NewStore(filepath.Join(dir, "store")),
		version:   "test",
		in:        bufio.NewScanner(strings.NewReader(stdin)),
		out:       out,
		isRunning: func() bool { return false },
	}, out
}

// login simulates "claude auth login" (or a token refresh) by writing the live files.
func login(t *testing.T, a *App, uuid, email, token string) {
	t.Helper()
	sess := claude.Session{
		Credentials: []byte(fmt.Sprintf(`{"claudeAiOauth":{"refreshToken":%q}}`, token)),
		Account:     json.RawMessage(fmt.Sprintf(`{"accountUuid":%q,"emailAddress":%q}`, uuid, email)),
	}
	if err := claude.WriteSession(a.paths, sess); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, a *App, args ...string) {
	t.Helper()
	if err := a.Run(args); err != nil {
		t.Fatalf("ccs %s: %v", strings.Join(args, " "), err)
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
	run(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	run(t, a, "add")

	// Claude Code refreshes bob's token while bob is active.
	login(t, a, "uuid-b", "bob@example.com", "refB2")

	run(t, a, "alice")
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Fatalf("live account = %s, want alice", got)
	}

	saved, err := a.store.Load("bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved.Credentials), "refB2") {
		t.Errorf("bob's refreshed token was not synced back: %s", saved.Credentials)
	}

	run(t, a, "use", "bob")
	if got := liveEmail(t, a); got != "bob@example.com" {
		t.Errorf("live account = %s, want bob", got)
	}
}

func TestUseRefusesWhenLiveAccountIsNotSaved(t *testing.T) {
	a, _ := newTestApp(t, "")

	login(t, a, "uuid-a", "alice@example.com", "refA")
	run(t, a, "add")
	login(t, a, "uuid-x", "unsaved@example.com", "refX")

	err := a.Run([]string{"alice"})
	if err == nil || !strings.Contains(err.Error(), "chưa được lưu") {
		t.Fatalf("err = %v, want refusal for unsaved account", err)
	}
	if got := liveEmail(t, a); got != "unsaved@example.com" {
		t.Errorf("live account changed to %s despite refusal", got)
	}
}

func TestAddRejectsDuplicateAccountAndCommandNames(t *testing.T) {
	a, _ := newTestApp(t, "")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	run(t, a, "add")

	if err := a.Run([]string{"add", "other"}); err == nil {
		t.Error("saving the same account under a second name should fail")
	}
	if err := a.Run([]string{"add", "ls"}); err == nil {
		t.Error("a profile named like a command should be rejected")
	}
}

func TestMenuAndRemove(t *testing.T) {
	a, _ := newTestApp(t, "1\ny\n")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	run(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	run(t, a, "add")

	run(t, a) // menu lists profiles sorted by name; "1" picks alice
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Fatalf("menu choice 1: live account = %s, want alice", got)
	}

	run(t, a, "rm", "alice") // answers "y"

	if _, err := a.store.Load("alice@example.com"); err == nil {
		t.Error("alice should be removed after confirming with y")
	}
}

func TestArgumentErrors(t *testing.T) {
	cases := map[string][]string{
		"sai cú pháp":      {"rm"},
		"tùy chọn":         {"--foo"},
		"không tồn tại":    {"foo", "bar"},
		"không có lệnh":    {"help", "nope"},
		"không hợp lệ":     {"login", "a&b@example.com"},
		"không có profile": {"nobody"},
	}
	for want, args := range cases {
		a, _ := newTestApp(t, "")
		err := a.Run(args)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ccs %v: err = %v, want it to contain %q", args, err, want)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	a, out := newTestApp(t, "")

	run(t, a, "--version")
	if out.String() != "ccs test\n" {
		t.Errorf("version output = %q", out.String())
	}

	out.Reset()
	run(t, a, "ls", "-h")
	if !strings.Contains(out.String(), "BÍ DANH") || !strings.Contains(out.String(), "list") {
		t.Errorf("ls -h output missing aliases:\n%s", out.String())
	}

	out.Reset()
	run(t, a, "--help")
	for _, c := range commands {
		if !strings.Contains(out.String(), c.Short) {
			t.Errorf("--help is missing command %q", c.Name)
		}
	}
}

func TestFormatError(t *testing.T) {
	got := formatError(claude.ErrNotLoggedIn)
	if !strings.HasPrefix(got, "Chưa đăng nhập") || !strings.Contains(got, "ccs login") {
		t.Errorf("formatError(ErrNotLoggedIn) = %q", got)
	}
}

func TestExpiryOf(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		expires time.Time
		want    string
	}{
		{time.Time{}, "-"},
		{now.Add(-time.Hour), "2026-11-04 (đã hết hạn)"},
		{now.Add(time.Hour), "2026-11-04 (hôm nay)"},
		{now.AddDate(0, 0, 30), "2026-12-04 (còn 30 ngày)"},
	}
	for _, c := range cases {
		if got := expiryOf(c.expires, now); got != c.want {
			t.Errorf("expiryOf(%v) = %q, want %q", c.expires, got, c.want)
		}
	}
}
