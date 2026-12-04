//go:build !windows && !darwin

package schedule

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeLinux struct {
	systemd   bool
	crontab   bool
	cronLine  bool
	refuse    error // systemctl fails with this.
	systemctl []string
	cronExe   string
}

func useFakeLinux(t *testing.T) *fakeLinux {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv(schedulerEnv, "")
	f := &fakeLinux{systemd: true, crontab: true}
	savedCtl, savedSystemd, savedCrontab := systemctl, hasSystemd, hasCrontab
	savedHas, savedClean, savedAdd := hasCronLine, cleanCron, addCronLine
	systemctl = func(args ...string) error {
		f.systemctl = append(f.systemctl, strings.Join(args, " "))
		return f.refuse
	}
	hasSystemd = func() bool { return f.systemd }
	hasCrontab = func() bool { return f.crontab }
	hasCronLine = func() (bool, error) {
		if !f.crontab {
			return false, ErrUnsupported
		}
		return f.cronLine, nil
	}
	cleanCron = func() { f.cronLine = false }
	addCronLine = func(exe string) error {
		f.cronLine, f.cronExe = true, exe
		return nil
	}
	t.Cleanup(func() {
		systemctl, hasSystemd, hasCrontab = savedCtl, savedSystemd, savedCrontab
		hasCronLine, cleanCron, addCronLine = savedHas, savedClean, savedAdd
	})
	return f
}

func unitFile(t *testing.T, name string) string {
	t.Helper()
	dir, err := userUnitDir()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, name)
}

func TestLinuxPrefersTheTimer(t *testing.T) {
	f := useFakeLinux(t)
	f.cronLine = true // Left by toa v1.21.

	if err := enable("/usr/local/bin/toa"); err != nil {
		t.Fatal(err)
	}
	service, err := os.ReadFile(unitFile(t, serviceName))
	if err != nil || !strings.Contains(string(service), `ExecStart="/usr/local/bin/toa" refresh`) {
		t.Fatalf("service unit = %q, %v", service, err)
	}
	if got := strings.Join(f.systemctl, ", "); got != "daemon-reload, enable --now "+timerName {
		t.Errorf("systemctl calls = %s", got)
	}
	if f.cronLine {
		t.Error("the old crontab line is still there")
	}
	if on, err := enabled(); err != nil || !on {
		t.Errorf("enabled = %v, %v", on, err)
	}

	f.systemctl = nil
	if err := disable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(unitFile(t, timerName)); !os.IsNotExist(err) {
		t.Errorf("the timer unit is still there: %v", err)
	}
	if !strings.HasPrefix(strings.Join(f.systemctl, ", "), "disable --now "+timerName) {
		t.Errorf("systemctl calls on disable = %q", f.systemctl)
	}
	if on, err := enabled(); err != nil || on {
		t.Errorf("enabled after disable = %v, %v", on, err)
	}
}

func TestLinuxFallsBackOnCron(t *testing.T) {
	f := useFakeLinux(t)
	f.systemd = false
	if err := enable("/opt/toa"); err != nil || !f.cronLine || f.cronExe != "/opt/toa" {
		t.Fatalf("without systemd: err %v, crontab line %v for %q", err, f.cronLine, f.cronExe)
	}

	// systemd present but refusing: cron again, and no half-made timer left.
	f = useFakeLinux(t)
	f.refuse = errors.New("Failed to connect to bus")
	if err := enable("/opt/toa"); err != nil || !f.cronLine {
		t.Fatalf("with a refusing systemd: err %v, crontab line %v", err, f.cronLine)
	}
	if _, err := os.Stat(unitFile(t, timerName)); !os.IsNotExist(err) {
		t.Errorf("a refused timer was left behind: %v", err)
	}

	// Neither works: the systemd error is the one worth showing.
	f = useFakeLinux(t)
	f.crontab = false
	f.refuse = errors.New("Failed to connect to bus")
	if err := enable("/opt/toa"); err == nil || !strings.Contains(err.Error(), "bus") {
		t.Errorf("with nothing working: err = %v", err)
	}
}

func TestLinuxWithoutCronCanStillBeTurnedOn(t *testing.T) {
	f := useFakeLinux(t)
	f.crontab = false
	if on, err := enabled(); err != nil || on {
		t.Errorf("enabled = %v, %v; want off and no error, so it gets turned on", on, err)
	}
	f.systemd = false
	if _, err := enabled(); !errors.Is(err, ErrUnsupported) {
		t.Errorf("enabled without systemd or cron: err = %v, want ErrUnsupported", err)
	}
}

func TestLinuxUpgradeReplacesTheCrontabLine(t *testing.T) {
	f := useFakeLinux(t)
	if err := upgrade("/opt/toa"); err != nil || len(f.systemctl) != 0 {
		t.Fatalf("upgrade with nothing to replace: %v, %q", err, f.systemctl)
	}

	f.cronLine = true
	f.systemd = false
	if err := upgrade("/opt/toa"); err != nil || !f.cronLine {
		t.Fatalf("upgrade without systemd changed the crontab: %v", err)
	}

	f.systemd = true
	if err := upgrade("/opt/toa"); err != nil {
		t.Fatal(err)
	}
	if !timerExists() || f.cronLine {
		t.Errorf("after upgrade: timer %v, crontab line %v", timerExists(), f.cronLine)
	}
	calls := len(f.systemctl)
	if err := upgrade("/opt/toa"); err != nil || len(f.systemctl) != calls {
		t.Errorf("a second upgrade did work again: %v, %q", err, f.systemctl)
	}
}

func TestLinuxOldScheduleDoesNothing(t *testing.T) {
	useFakeLinux(t)
	if startedByOldSchedule() {
		t.Error("without a timer, every run counts")
	}
	if err := enable("/opt/toa"); err != nil {
		t.Fatal(err)
	}
	if !startedByOldSchedule() {
		t.Error("a run from cron next to the timer is not skipped")
	}
	t.Setenv(schedulerEnv, systemdName)
	if startedByOldSchedule() {
		t.Error("the timer's own run is skipped")
	}
}
