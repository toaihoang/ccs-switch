package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"toa/internal/claude"
	"toa/internal/config"
)

// fakeTray records what toa asks of the tray icon.
type fakeTray struct {
	running, autostart bool
	exe                string
	starts, stops      int
	opened             [][]string
	startErr           error
}

func (f *fakeTray) Running() bool { return f.running }
func (f *fakeTray) Start(exe string) error {
	if f.startErr != nil {
		return f.startErr
	}
	f.running, f.exe = true, exe
	f.starts++
	return nil
}

func (f *fakeTray) Stop() error {
	if f.running {
		f.stops++
	}
	f.running = false
	return nil
}
func (f *fakeTray) Autostart() bool { return f.autostart }
func (f *fakeTray) SetAutostart(exe string) error {
	f.autostart, f.exe = true, exe
	return nil
}
func (f *fakeTray) RemoveAutostart() error { f.autostart = false; return nil }
func (f *fakeTray) OpenConsole(exe string, args ...string) error {
	f.opened = append(f.opened, append([]string{exe}, args...))
	return nil
}

func useFakeTray(t *testing.T, a *App) *fakeTray {
	t.Helper()
	f := &fakeTray{}
	a.trayCtl = f
	exe := filepath.Join(t.TempDir(), "toa.exe")
	if err := os.WriteFile(exe, []byte("MZ"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.installedExe = func() string { return exe }
	return f
}

func trayChoice(t *testing.T, a *App) string {
	t.Helper()
	cfg, err := config.Load(a.configPath)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Tray
}

func TestTrayCommand(t *testing.T) {
	a, out := newTestApp(t, "")
	if err := a.Run(t.Context(), []string{"tray", "on"}); err == nil || !strings.Contains(err.Error(), "only available on Windows") {
		t.Errorf("tray on without a tray: err = %v", err)
	}

	f := useFakeTray(t, a)
	exe := a.installedExe()
	mustRun(t, a, "tray")
	if !strings.Contains(out.String(), "Tray icon: not shown") || !strings.Contains(out.String(), "sign in to Windows: no") {
		t.Errorf("status:\n%s", out)
	}

	out.Reset()
	mustRun(t, a, "tray", "on")
	if !f.running || !f.autostart || f.exe != exe || trayChoice(t, a) != trayOn {
		t.Errorf("tray on: %+v, choice %q", f, trayChoice(t, a))
	}
	if !strings.Contains(out.String(), "notification area") {
		t.Errorf("tray on said:\n%s", out)
	}
	mustRun(t, a, "tray", "on")
	if f.starts != 1 {
		t.Errorf("tray on twice started %d icons", f.starts)
	}

	out.Reset()
	mustRun(t, a, "tray")
	if !strings.Contains(out.String(), "Tray icon: shown") || !strings.Contains(out.String(), "sign in to Windows: yes") {
		t.Errorf("status when on:\n%s", out)
	}

	mustRun(t, a, "tray", "off")
	if f.running || f.autostart || trayChoice(t, a) != trayOff {
		t.Errorf("tray off: %+v, choice %q", f, trayChoice(t, a))
	}
	if err := a.Run(t.Context(), []string{"tray", "maybe"}); err == nil {
		t.Error("tray maybe: no error")
	}
}

func TestTrayIsShownAutomatically(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeTray(t, a)

	a.isInstalled = func() bool { return false }
	mustRun(t, a, "ls")
	if f.starts != 0 {
		t.Error("the icon was shown for a toa that is not installed")
	}

	a.isInstalled = func() bool { return true }
	mustRun(t, a, "ls")
	if f.starts != 1 || !f.autostart || trayChoice(t, a) != trayOn {
		t.Errorf("first run of an installed toa: %+v, choice %q", f, trayChoice(t, a))
	}

	// Closed from its menu: later runs leave it closed.
	f.running = false
	mustRun(t, a, "ls")
	if f.starts != 1 {
		t.Error("a closed icon was shown again by an ordinary run")
	}

	// An update moves a running icon to the new executable.
	f.running = true
	a.ensureTray(true)
	if f.stops != 1 || f.starts != 2 {
		t.Errorf("update: %d stops, %d starts; want the icon restarted", f.stops, f.starts)
	}

	// Turned off on purpose: nothing brings it back.
	mustRun(t, a, "tray", "off")
	a.ensureTray(true)
	if f.running || f.autostart {
		t.Errorf("ensureTray after 'tray off': %+v", f)
	}
}

func TestTrayStartFailureIsRetried(t *testing.T) {
	a, _ := newTestApp(t, "")
	f := useFakeTray(t, a)
	f.startErr = errors.New("no desktop")
	a.ensureTray(false)
	if trayChoice(t, a) != "" {
		t.Errorf("choice after a failure = %q, want it left open to retry", trayChoice(t, a))
	}
	f.startErr = nil
	a.ensureTray(false)
	if !f.running || trayChoice(t, a) != trayOn {
		t.Errorf("retry: %+v, choice %q", f, trayChoice(t, a))
	}
}

func TestOpeningToaReopensAClosedIcon(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeTray(t, a)
	a.isInstalled = func() bool { return true }
	mustRun(t, a, "tray", "on")
	f.running = false // Closed from its menu.

	mustRun(t, a, "ls")
	if f.running {
		t.Error("'toa ls' reopened the icon; only opening Toa should")
	}
	mustRun(t, a) // The Start menu shortcut runs 'toa'.
	if !f.running || f.starts != 2 {
		t.Errorf("opening Toa: running=%v starts=%d, want the icon back", f.running, f.starts)
	}
	mustRun(t, a)
	if f.starts != 2 {
		t.Errorf("a running icon was started again: %d starts", f.starts)
	}

	a.isInstalled = func() bool { return false }
	f.running = false
	mustRun(t, a)
	if f.running {
		t.Error("a development build reopened the icon")
	}

	a.isInstalled = func() bool { return true }
	mustRun(t, a, "tray", "off")
	mustRun(t, a)
	if f.running {
		t.Error("an icon turned off with 'toa tray off' came back")
	}
}

func TestForgetTray(t *testing.T) {
	a, _ := newTestApp(t, "")
	f := useFakeTray(t, a)
	mustRun(t, a, "tray", "on")
	a.forgetTray()
	if f.running || f.autostart || trayChoice(t, a) != "" {
		t.Errorf("after uninstall: %+v, choice %q", f, trayChoice(t, a))
	}
}

func TestTrayMenu(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	f := useFakeTray(t, a)
	notes := recordNotes(a)
	var ran [][]string
	a.runToa = func(args ...string) ([]byte, error) {
		ran = append(ran, args)
		return []byte("Switched to alice@example.com\n"), nil
	}

	items := a.trayMenu()
	titles := make([]string, len(items))
	for i, it := range items {
		titles[i] = it.Title
	}
	if len(items) != 7 || !strings.HasPrefix(titles[0], "alice") || !strings.HasPrefix(titles[1], "bob") {
		t.Fatalf("menu = %q", titles)
	}
	if items[0].Checked || !items[1].Checked || items[1].OnClick != nil {
		t.Errorf("only bob, the account in use, is checked and does nothing: %+v", items[:2])
	}
	if !items[2].Separator || titles[3] != "Open Toa" || titles[5] != "Start with Windows" || !items[6].Quit {
		t.Errorf("toa's own items = %q", titles[2:])
	}

	items[0].OnClick()
	if len(ran) != 1 || !slices.Equal(ran[0], []string{"use", "alice@example.com"}) {
		t.Errorf("switching ran %q", ran)
	}
	if len(*notes) != 1 || !strings.Contains((*notes)[0], "Switched to alice") {
		t.Errorf("notes = %q", *notes)
	}

	items[3].OnClick()
	if len(f.opened) != 1 || len(f.opened[0]) != 1 {
		t.Errorf("Open Toa opened %q, want the menu", f.opened)
	}

	items[5].OnClick()
	if !f.autostart || trayChoice(t, a) != trayOn {
		t.Errorf("start with Windows on: %+v, choice %q", f, trayChoice(t, a))
	}
	if items = a.trayMenu(); !items[5].Checked {
		t.Error("start with Windows is not checked once on")
	}
	items[5].OnClick()
	if f.autostart || trayChoice(t, a) != trayOff {
		t.Errorf("start with Windows off: %+v, choice %q", f, trayChoice(t, a))
	}

	// A refused login opens the sign-in in a console.
	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}
	items = a.trayMenu()
	if !strings.HasSuffix(items[0].Title, "\tsign in again") {
		t.Errorf("refused login title = %q", items[0].Title)
	}
	items[0].OnClick()
	if last := f.opened[len(f.opened)-1]; len(last) != 3 || last[1] != "--open-url" || last[2] != loginLink("alice@example.com") {
		t.Errorf("sign in again opened %q", last)
	}
}

func TestTraySwitchFailureIsShown(t *testing.T) {
	a, _ := newTestApp(t, "")
	notes := recordNotes(a)
	a.runToa = func(...string) ([]byte, error) {
		return []byte("toa: Account is open in 'toa run'\n"), errors.New("exit status 1")
	}
	a.traySwitch("alice")
	if len(*notes) != 1 || (*notes)[0] != "Could not switch to alice: Account is open in 'toa run'" {
		t.Errorf("notes = %q", *notes)
	}
}

func TestTrayUsageNamesEachNumber(t *testing.T) {
	a, _ := newTestApp(t, "")
	if got := a.trayUsage(0, 1, 22, 2); got != "Session 0% · Weekly 22%" {
		t.Errorf("trayUsage = %q", got)
	}
	if got := a.trayUsage(5, 2, 3, 3); got != "Session \u20075% · Weekly \u2007\u20073%" {
		t.Errorf("padded trayUsage = %q", got)
	}
	now := time.Now()
	if got := trayPercent(&claude.Limit{Percent: 21.6, ResetsAt: now.Add(time.Hour)}, now); got != 22 {
		t.Errorf("trayPercent = %d, want 22", got)
	}
}

func TestTrayTooltip(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	if tip := a.trayTooltip(); !strings.HasPrefix(tip, "Toa · ● bob") {
		t.Errorf("tooltip = %q", tip)
	}
	if err := a.store.SetLabel("bob@example.com", strings.Repeat("long label ", 20)); err != nil {
		t.Fatal(err)
	}
	if tip := a.trayTooltip(); len([]rune(tip)) != trayTipMax || !strings.HasSuffix(tip, "…") {
		t.Errorf("long tooltip (%d) = %q", len([]rune(tip)), tip)
	}
}
