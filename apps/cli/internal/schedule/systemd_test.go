package schedule

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceUnit(t *testing.T) {
	unit := serviceUnit(`/home/o"neil/100%/$bin/toa`)
	for _, want := range []string{
		`ExecStart="/home/o\"neil/100%%/$$bin/toa" refresh ` + BackgroundFlag + "\n",
		"Environment=" + schedulerEnv + "=" + systemdName + "\n",
		"Type=oneshot\n",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("the service unit is missing %q:\n%s", want, unit)
		}
	}
}

func TestTimerUnit(t *testing.T) {
	unit := timerUnit()
	for _, want := range []string{"OnCalendar=*-*-* 00,12:17:00\n", "Persistent=true\n", "WantedBy=timers.target\n"} {
		if !strings.Contains(unit, want) {
			t.Errorf("the timer unit is missing %q:\n%s", want, unit)
		}
	}
}

func TestUnitDir(t *testing.T) {
	home := filepath.FromSlash("/home/alice")
	if got, want := unitDir(home, ""), filepath.FromSlash("/home/alice/.config/systemd/user"); got != want {
		t.Errorf("unitDir without XDG_CONFIG_HOME = %q, want %q", got, want)
	}
	if got, want := unitDir(home, filepath.FromSlash("/cfg")), filepath.FromSlash("/cfg/systemd/user"); got != want {
		t.Errorf("unitDir with XDG_CONFIG_HOME = %q, want %q", got, want)
	}
}
