package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"toa/internal/claude"
)

// mainClaudeDir gives the live Claude Code folder some shared settings and
// .claude.json some state, as a real installation has.
func mainClaudeDir(t *testing.T, a *App) string {
	t.Helper()
	dir := filepath.Dir(a.paths.Settings)
	files := map[string]string{
		"settings.json":     `{"statusLine":{"type":"command","command":"toa statusline"}}`,
		"CLAUDE.md":         "# My rules",
		"skills/s/SKILL.md": "a skill",
	}
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	setConfigKeys(t, a.paths.Config, map[string]any{
		"hasCompletedOnboarding": true,
		"mcpServers":             map[string]any{"db": map[string]any{"command": "db-mcp"}},
	})
	return dir
}

func setConfigKeys(t *testing.T, path string, keys map[string]any) {
	t.Helper()
	cfg := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range keys {
		cfg[k] = v
	}
	data, _ := json.Marshal(cfg)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func configKeys(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	cfg := map[string]json.RawMessage{}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// fakeLaunch records what toa run starts; inside, it runs during.
type fakeLaunch struct {
	command []string
	dir     string
	code    int
	during  func(dir string)
}

func useFakeLaunch(t *testing.T, a *App) *fakeLaunch {
	t.Helper()
	f := &fakeLaunch{}
	a.launch = func(command, env []string) (int, error) {
		f.command = command
		for _, e := range env {
			if v, ok := strings.CutPrefix(e, "CLAUDE_CONFIG_DIR="); ok {
				f.dir = v // The last one wins, as in os/exec.
			}
		}
		if f.during != nil {
			f.during(f.dir)
		}
		return f.code, nil
	}
	return f
}

func TestRunOpensClaudeAsAnotherAccount(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	mainClaudeDir(t, a)
	f := useFakeLaunch(t, a)
	f.during = func(dir string) {
		sess, err := claude.ReadSession(claude.PathsIn(dir))
		if err != nil || sess.AccountInfo().Email != "alice@example.com" {
			t.Errorf("run folder login: %v, %v", sess.AccountInfo().Email, err)
		}
		for name, want := range map[string]string{"settings.json": "toa statusline", "CLAUDE.md": "My rules", "skills/s/SKILL.md": "a skill"} {
			data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
			if err != nil || !strings.Contains(string(data), want) {
				t.Errorf("%s in the run folder: %q, %v", name, data, err)
			}
		}
		cfg := configKeys(t, filepath.Join(dir, ".claude.json"))
		if string(cfg["hasCompletedOnboarding"]) != "true" || !strings.Contains(string(cfg["mcpServers"]), "db-mcp") {
			t.Errorf("run folder .claude.json = %s", cfg)
		}
		if !strings.Contains(string(cfg["oauthAccount"]), "alice@example.com") {
			t.Errorf("run folder account = %s", cfg["oauthAccount"])
		}
		if !a.running("uuid-a") {
			t.Error("the account is not marked as open during the run")
		}

		// Claude Code renews the token while it runs.
		renewed := claude.Session{
			Credentials: fmt.Appendf(nil, `{"claudeAiOauth":{"refreshToken":"refA-renewed","expiresAt":%d}}`, time.Now().Add(8*time.Hour).UnixMilli()),
			Account:     sess.Account,
		}
		if err := claude.WriteSession(claude.PathsIn(dir), renewed); err != nil {
			t.Fatal(err)
		}
	}

	mustRun(t, a, "run", "alice")
	if !slices.Equal(f.command, []string{"claude"}) {
		t.Errorf("command = %q", f.command)
	}
	if f.dir != a.runDir("uuid-a") {
		t.Errorf("CLAUDE_CONFIG_DIR = %q, want %q", f.dir, a.runDir("uuid-a"))
	}
	if got := liveEmail(t, a); got != "bob@example.com" {
		t.Errorf("active account = %s; toa run must not switch it", got)
	}
	if !strings.Contains(savedCreds(t, a, "alice@example.com"), "refA-renewed") {
		t.Error("the token renewed during the run was not saved")
	}
	if strings.Contains(savedCreds(t, a, "bob@example.com"), "renewed") {
		t.Error("the run touched the token of the active account")
	}
	if a.running("uuid-a") {
		t.Error("still marked as open after the run")
	}
	if !strings.Contains(out.String(), "the active account stays bob@example.com") {
		t.Errorf("output:\n%s", out)
	}
}

func TestRunKeepsSharedSettingsInStep(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	main := mainClaudeDir(t, a)
	useFakeLaunch(t, a)
	mustRun(t, a, "run", "alice")

	// Changes in the main folder reach the run folder on the next start.
	if err := os.WriteFile(filepath.Join(main, "CLAUDE.md"), []byte("# New rules"), 0o600); err != nil {
		t.Fatal(err)
	}
	setConfigKeys(t, a.paths.Config, map[string]any{"mcpServers": map[string]any{"web": map[string]any{"command": "web-mcp"}}})
	runCfg := filepath.Join(a.runDir("uuid-a"), ".claude.json")
	setConfigKeys(t, runCfg, map[string]any{"projects": map[string]any{"/repo": map[string]any{"trusted": true}}})

	mustRun(t, a, "run", "alice")
	if data, _ := os.ReadFile(filepath.Join(a.runDir("uuid-a"), "CLAUDE.md")); string(data) != "# New rules" {
		t.Errorf("CLAUDE.md = %q", data)
	}
	cfg := configKeys(t, runCfg)
	if !strings.Contains(string(cfg["mcpServers"]), "web-mcp") || strings.Contains(string(cfg["mcpServers"]), "db-mcp") {
		t.Errorf("mcpServers = %s", cfg["mcpServers"])
	}
	if !strings.Contains(string(cfg["projects"]), "/repo") {
		t.Error("the run folder's own state was overwritten")
	}
}

func TestRunPassesTheCommandAndItsExitCode(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeLaunch(t, a)
	f.code = 3

	err := a.Run(t.Context(), []string{"run", "alice", "--", "claude", "--resume", "--help"})
	var exit *exitCodeError
	if !errors.As(err, &exit) || exit.code != 3 {
		t.Errorf("err = %v, want exit code 3", err)
	}
	if !slices.Equal(f.command, []string{"claude", "--resume", "--help"}) {
		t.Errorf("command = %q", f.command)
	}
	if strings.Contains(out.String(), "USAGE") {
		t.Error("the --help of claude showed the help of toa")
	}

	if err := a.Run(t.Context(), []string{"run", "alice", "claude"}); err == nil {
		t.Error("a command without '--' was accepted")
	}
}

func TestRunRefusesTheActiveAccountAndRevokedLogins(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	useFakeLaunch(t, a)

	if err := a.Run(t.Context(), []string{"run", "bob"}); err == nil || !strings.Contains(err.Error(), "active account") {
		t.Errorf("run of the active account: %v", err)
	}
	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := a.Run(t.Context(), []string{"run", "alice"}); err == nil || !strings.Contains(err.Error(), "toa login alice@example.com") {
		t.Errorf("run of a revoked login: %v", err)
	}
}

func TestRunFindsTheAccountInAToaFile(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeLaunch(t, a)

	project := t.TempDir()
	sub := filepath.Join(project, "src", "pkg")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".toa"), []byte("# account of this repo\n\nalice  # the company one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)

	mustRun(t, a, "run")
	if f.dir != a.runDir("uuid-a") {
		t.Errorf("ran in %q, want the folder of alice", f.dir)
	}
}

func TestRunWithoutAnAccountAsksForOne(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	useFakeLaunch(t, a)
	t.Chdir(t.TempDir())

	if err := a.Run(t.Context(), []string{"run"}); err == nil || !strings.Contains(err.Error(), ".toa") {
		t.Errorf("err = %v", err)
	}
}

func TestAnOpenRunIsLeftAlone(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	useFakeLaunch(t, a)
	dir := a.runDir("uuid-a")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, runLockFile)
	if err := os.WriteFile(lock, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := a.Run(t.Context(), []string{"use", "alice"}); err == nil || !strings.Contains(err.Error(), "toa run") {
		t.Errorf("use of an account open in a run: %v", err)
	}
	if err := a.Run(t.Context(), []string{"run", "alice"}); err == nil || !strings.Contains(err.Error(), "another terminal") {
		t.Errorf("second run: %v", err)
	}

	f := useFakeRefresher(a)
	out.Reset()
	mustRun(t, a, "refresh")
	if f.count("refA") != 0 {
		t.Error("toa renewed a token that the Claude Code of the run owns")
	}
	if !strings.Contains(out.String(), "open with 'toa run'") {
		t.Errorf("refresh output:\n%s", out)
	}

	// A marker left by a closed terminal does not block anything.
	if err := os.WriteFile(lock, []byte("0"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, a, "run", "alice")
}

func TestListingsBringBackTokensRenewedInARun(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeLaunch(t, a)
	var runDir string
	f.during = func(dir string) { runDir = dir }
	mustRun(t, a, "run", "alice")

	// A run in a terminal that was closed, without toa saving the token.
	acct, _ := a.store.Load("alice@example.com")
	renewed := claude.Session{
		Credentials: fmt.Appendf(nil, `{"claudeAiOauth":{"refreshToken":"refA-later","expiresAt":%d}}`, time.Now().Add(8*time.Hour).UnixMilli()),
		Account:     acct.Account,
	}
	if err := claude.WriteSession(claude.PathsIn(runDir), renewed); err != nil {
		t.Fatal(err)
	}

	mustRun(t, a, "ls")
	if !strings.Contains(savedCreds(t, a, "alice@example.com"), "refA-later") {
		t.Error("toa ls did not bring back the token from the run folder")
	}
}
