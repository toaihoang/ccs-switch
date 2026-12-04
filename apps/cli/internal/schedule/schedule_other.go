//go:build !windows && !darwin

package schedule

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"toa/internal/atomicfile"
)

// systemctl runs 'systemctl --user'; tests replace it.
var systemctl = func(args ...string) error {
	var stderr bytes.Buffer
	cmd := exec.Command("systemctl", append([]string{"--user"}, args...)...) //nolint:gosec // G204: fixed subcommands and toa's unit names.
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("systemctl --user %s: %s", args[0], msg)
		}
		return err
	}
	return nil
}

// hasSystemd reports whether the user's systemd runs, found the way
// sd_booted(3) and systemctl find it: two file checks, no process. Tests
// replace it.
var hasSystemd = func() bool {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return false
	}
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	_, err := os.Stat(filepath.Join(runtime, "systemd", "private"))
	return err == nil
}

// hasCrontab reports whether cron can be used instead; tests replace it.
var hasCrontab = func() bool {
	_, err := exec.LookPath("crontab")
	return err == nil
}

func userUnitDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return unitDir(home, os.Getenv("XDG_CONFIG_HOME")), nil
}

func timerExists() bool {
	dir, err := userUnitDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, timerName))
	return err == nil
}

// enable prefers the systemd timer and falls back on a crontab line.
func enable(exe string) error {
	if hasSystemd() {
		err := enableTimer(exe)
		if err == nil {
			cleanCron()
			return nil
		}
		removeTimer()
		if !hasCrontab() {
			return err // Nothing to fall back on: say why systemd refused.
		}
	}
	return addCronLine(exe)
}

// addCronLine schedules exe with cron, replacing an earlier line of toa;
// tests replace it.
var addCronLine = func(exe string) error {
	lines, err := readCrontab()
	if err != nil {
		return err
	}
	return writeCrontab(append(withoutToa(lines), cronLine(exe)))
}

func enableTimer(exe string) error {
	dir, err := userUnitDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: systemd's own default for this folder.
		return err
	}
	if err := atomicfile.Write(filepath.Join(dir, serviceName), []byte(serviceUnit(exe)), 0o644); err != nil {
		return err
	}
	if err := atomicfile.Write(filepath.Join(dir, timerName), []byte(timerUnit()), 0o644); err != nil {
		return err
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", "--now", timerName)
}

// removeTimer stops the timer and deletes its units, if there are any.
func removeTimer() {
	dir, err := userUnitDir()
	if err != nil || !timerExists() {
		return
	}
	_ = systemctl("disable", "--now", timerName)
	_ = os.Remove(filepath.Join(dir, timerName))
	_ = os.Remove(filepath.Join(dir, serviceName))
	_ = systemctl("daemon-reload")
}

func disable() error {
	removeTimer()
	if err := cronDisable(); err != nil && !errors.Is(err, ErrUnsupported) {
		return err
	}
	return nil
}

func enabled() (bool, error) {
	if timerExists() {
		return true, nil
	}
	on, err := hasCronLine()
	if errors.Is(err, ErrUnsupported) && hasSystemd() {
		return false, nil // No cron, but the timer can be made.
	}
	return on, err
}

// upgrade replaces the crontab line of toa v1.21 and earlier with the timer
// where systemd runs. Once the timer exists it only checks that file.
func upgrade(exe string) error {
	if timerExists() || !hasSystemd() {
		return nil
	}
	if on, err := hasCronLine(); err != nil || !on {
		return nil //nolint:nilerr // No crontab line, nothing to replace.
	}
	return enable(exe)
}

// startedByOldSchedule reports a run from a crontab line left next to the
// timer, which would only renew a second time.
func startedByOldSchedule() bool {
	return os.Getenv(schedulerEnv) != systemdName && timerExists()
}
