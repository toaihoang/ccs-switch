//go:build darwin

package schedule

import (
	"os"
	"strings"
	"testing"
)

type fakeMac struct {
	launchctl []string
	cronLine  bool
	cleaned   int
}

func useFakeMac(t *testing.T) *fakeMac {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(schedulerEnv, "")
	f := &fakeMac{}
	savedCtl, savedHas, savedClean := launchctl, hasCronLine, cleanCron
	launchctl = func(args ...string) error {
		f.launchctl = append(f.launchctl, strings.Join(args, " "))
		return nil
	}
	hasCronLine = func() (bool, error) { return f.cronLine, nil }
	cleanCron = func() {
		if f.cronLine {
			f.cronLine = false
			f.cleaned++
		}
	}
	t.Cleanup(func() { launchctl, hasCronLine, cleanCron = savedCtl, savedHas, savedClean })
	return f
}

func TestMacEnableAndDisable(t *testing.T) {
	f := useFakeMac(t)
	f.cronLine = true // Left by toa v1.21.

	if err := enable("/usr/local/bin/toa"); err != nil {
		t.Fatal(err)
	}
	path, _ := agentFile()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "/usr/local/bin/toa") {
		t.Fatalf("agent file = %q, %v", data, err)
	}
	if f.cleaned != 1 {
		t.Errorf("the old crontab line was removed %d times, want 1", f.cleaned)
	}
	if len(f.launchctl) != 2 || !strings.HasPrefix(f.launchctl[0], "bootout gui/") || !strings.HasPrefix(f.launchctl[1], "bootstrap gui/") {
		t.Errorf("launchctl calls = %q, want bootout then bootstrap", f.launchctl)
	}
	if on, err := enabled(); err != nil || !on {
		t.Errorf("enabled = %v, %v after enable", on, err)
	}

	if err := disable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the agent file is still there: %v", err)
	}
	if on, err := enabled(); err != nil || on {
		t.Errorf("enabled = %v, %v after disable", on, err)
	}
	if err := disable(); err != nil {
		t.Errorf("a second disable failed: %v", err)
	}
}

func TestMacUpgradeReplacesTheCrontabLine(t *testing.T) {
	f := useFakeMac(t)
	if err := upgrade("/usr/local/bin/toa"); err != nil {
		t.Fatal(err)
	}
	if len(f.launchctl) != 0 {
		t.Errorf("upgrade without an old schedule called launchctl: %q", f.launchctl)
	}

	f.cronLine = true
	if on, _ := enabled(); !on {
		t.Error("the crontab line of an older toa does not count as on")
	}
	if err := upgrade("/usr/local/bin/toa"); err != nil {
		t.Fatal(err)
	}
	if path, _ := agentFile(); !fileExists(path) || f.cronLine {
		t.Errorf("after upgrade: agent %v, crontab line %v", fileExists(path), f.cronLine)
	}

	calls := len(f.launchctl)
	if err := upgrade("/usr/local/bin/toa"); err != nil || len(f.launchctl) != calls {
		t.Errorf("a second upgrade did work again: %v, %q", err, f.launchctl)
	}
}

func TestMacOldScheduleDoesNothing(t *testing.T) {
	useFakeMac(t)
	if startedByOldSchedule() {
		t.Error("without a LaunchAgent, every run counts")
	}
	if err := enable("/usr/local/bin/toa"); err != nil {
		t.Fatal(err)
	}
	if !startedByOldSchedule() {
		t.Error("a run from cron next to the LaunchAgent is not skipped")
	}
	t.Setenv(schedulerEnv, launchdName)
	if startedByOldSchedule() {
		t.Error("the LaunchAgent's own run is skipped")
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
