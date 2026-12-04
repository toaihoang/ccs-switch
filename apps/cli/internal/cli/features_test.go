package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"toa/internal/claude"
	"toa/internal/install"
	"toa/internal/update"
)

func noColor(a *App) {
	a.getenv = func(k string) string {
		if k == "NO_COLOR" {
			return "1"
		}
		return ""
	}
}

func TestStatusLineUsesLiveLimitsFromClaudeCode(t *testing.T) {
	a, out := newTestApp(t, "")
	noColor(a)
	twoAccounts(t, a) // bob is active.
	now := time.Now()
	reset := now.Add(90 * time.Minute).Unix()
	a.statusInput = func() []byte {
		return []byte(`{"model":{"display_name":"Opus"},"rate_limits":{` +
			`"five_hour":{"used_percentage":82,"resets_at":` + itoa(reset) + `},` +
			`"seven_day":{"used_percentage":12.4,"resets_at":` + itoa(now.Add(72*time.Hour).Unix()) + `}}}`)
	}

	out.Reset()
	mustRun(t, a, "statusline")
	got := strings.TrimSpace(out.String())
	for _, want := range []string{"● bob@example.com", "Session 82% (resets in 1h 30m)", "Weekly 12%"} {
		if !strings.Contains(got, want) {
			t.Errorf("status line %q is missing %q", got, want)
		}
	}
	if strings.Contains(got, "Weekly 12% (") {
		t.Errorf("reset time shown for a window under half used: %q", got)
	}
	if strings.Count(got, "\n") != 0 {
		t.Errorf("status line spans several lines: %q", got)
	}
}

func TestStatusLineFlagsUnsavedAccountsAndRevokedLogins(t *testing.T) {
	a, out := newTestApp(t, "")
	noColor(a)
	a.statusInput = func() []byte { return nil }

	mustRun(t, a, "statusline")
	if !strings.Contains(out.String(), "not logged in") {
		t.Errorf("logged out: %q", out)
	}

	twoAccounts(t, a)
	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}
	login(t, a, "uuid-c", "carol@example.com", "refC")
	out.Reset()
	mustRun(t, a, "statusline")
	for _, want := range []string{"carol@example.com (not saved: toa add)", "1 need sign-in"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status line %q is missing %q", out, want)
		}
	}
}

func TestStatusLineOnOff(t *testing.T) {
	a, out := newTestApp(t, "")
	exe := filepath.Join(t.TempDir(), "Programs", "toa", "toa.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	a.installedExe = func() string { return exe }

	mustRun(t, a, "statusline", "on")
	s, set, err := claude.ReadStatusLine(a.paths)
	if err != nil || !set || s.Command != filepath.ToSlash(exe)+" statusline" {
		t.Fatalf("status line = %+v, set %v, err %v", s, set, err)
	}
	mustRun(t, a, "statusline", "on") // Running it again is fine.

	mustRun(t, a, "statusline", "off")
	if _, set, _ := claude.ReadStatusLine(a.paths); set {
		t.Error("status line still set after 'off'")
	}

	// Someone else's status line is never replaced or removed.
	if err := claude.SetStatusLine(a.paths, "node ~/.claude/my-line.js"); err != nil {
		t.Fatal(err)
	}
	if err := a.Run(t.Context(), []string{"statusline", "on"}); err == nil || !strings.Contains(err.Error(), "my-line.js") {
		t.Errorf("'on' over another status line: err = %v", err)
	}
	out.Reset()
	mustRun(t, a, "statusline", "off")
	if s, _, _ := claude.ReadStatusLine(a.paths); s.Command != "node ~/.claude/my-line.js" {
		t.Errorf("'off' removed another tool's status line: %+v", s)
	}
	if err := a.Run(t.Context(), []string{"statusline", "maybe"}); err == nil {
		t.Error("'statusline maybe' was accepted")
	}
}

func TestInstallOffersTheStatusLine(t *testing.T) {
	a, out := newTestApp(t, "\n") // Enter accepts the status line.
	stubInstall(a)
	a.installedExe = func() string { return "" }

	mustRun(t, a, "install")
	if _, set, _ := claude.ReadStatusLine(a.paths); !set {
		t.Errorf("status line not turned on:\n%s", out)
	}
}

// fakeReleases serves latest as the newest release and records installs.
func fakeReleases(a *App, latest string) (checks *int, installed *[]string) {
	checks, installed = new(int), new([]string)
	a.latestRelease = func(context.Context) (update.Release, error) {
		*checks++
		if latest == "" {
			return update.Release{}, errors.New("offline")
		}
		return update.Release{Version: latest}, nil
	}
	a.installRelease = func(_ context.Context, rel update.Release) (install.Result, error) {
		*installed = append(*installed, rel.Version)
		return install.Result{Exe: `C:\toa\toa.exe`}, nil
	}
	return checks, installed
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		current, latest string
		wantInstall     bool
		wantText        string
	}{
		{"v1.9.0", "v1.10.0", true, "Updated to v1.10.0"},
		{"v1.10.0", "v1.10.0", false, "is up to date"},
		{"v1.10.0-3-gabc1234", "v1.10.0", false, "is up to date"},
		{"dev", "v1.10.0", true, "development build"},
	}
	for _, tt := range tests {
		t.Run(tt.current, func(t *testing.T) {
			a, out := newTestApp(t, "")
			a.version = tt.current
			_, installed := fakeReleases(a, tt.latest)

			mustRun(t, a, "update")
			if got := len(*installed) == 1; got != tt.wantInstall {
				t.Errorf("installed = %v, want install %v", *installed, tt.wantInstall)
			}
			if !strings.Contains(out.String(), tt.wantText) {
				t.Errorf("output is missing %q:\n%s", tt.wantText, out)
			}
		})
	}

	a, _ := newTestApp(t, "")
	fakeReleases(a, "")
	if err := a.Run(t.Context(), []string{"update"}); err == nil {
		t.Error("update succeeded while offline")
	}
}

func TestListHintsAtUpdatesOnceADay(t *testing.T) {
	a, out := newTestApp(t, "")
	a.version = "v1.9.0"
	a.updateHints = true
	checks, _ := fakeReleases(a, "v1.10.0")
	twoAccounts(t, a)

	mustRun(t, a, "ls")
	mustRun(t, a, "ls")
	if *checks != 1 {
		t.Errorf("website asked %d times, want once a day", *checks)
	}
	if strings.Count(out.String(), "toa v1.10.0 is available") != 2 {
		t.Errorf("update hint not shown on each listing:\n%s", out)
	}

	a.updateHints = false
	out.Reset()
	mustRun(t, a, "ls")
	if strings.Contains(out.String(), "is available") {
		t.Error("hint shown with update checks off")
	}
}

func TestDoctor(t *testing.T) {
	a, out := newTestApp(t, "")
	a.version = "v1.10.0"
	fakeReleases(a, "v1.10.0")
	a.installedExe = func() string { return "" }
	a.toaOnPath = func() []string { return []string{`D:\dev\toa.exe`, `C:\Programs\toa\toa.exe`} }
	a.exeVersion = func(_ context.Context, exe string) string {
		if strings.HasPrefix(exe, "D:") {
			return "v1.10.0"
		}
		return "v1.9.0"
	}
	twoAccounts(t, a)
	if err := claude.SetStatusLine(a.paths, "toa statusline"); err != nil {
		t.Fatal(err)
	}

	mustRun(t, a, "doctor")
	for _, want := range []string{
		"2 copies of toa are on PATH", `D:\dev\toa.exe  (v1.10.0)`, `C:\Programs\toa\toa.exe  (v1.9.0)`,
		"toa is up to date", `Logged in as "bob@example.com"`, "2 saved account(s), all signed in",
		"The status line shows the toa account", "Saved logins are", "No problems found.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("doctor output is missing %q:\n%s", want, out)
		}
	}

	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.Run(t.Context(), []string{"doctor"}); err == nil {
		t.Error("doctor passed with a revoked login")
	}
	if !strings.Contains(out.String(), "toa login alice@example.com") {
		t.Errorf("doctor does not say how to fix the revoked login:\n%s", out)
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
