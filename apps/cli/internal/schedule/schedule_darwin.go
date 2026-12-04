//go:build darwin

package schedule

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"toa/internal/atomicfile"
)

// launchctl runs launchctl(1); tests replace it.
var launchctl = func(args ...string) error {
	var stderr bytes.Buffer
	cmd := exec.Command("launchctl", args...) //nolint:gosec // G204: fixed subcommands, toa's label and its agent file.
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("launchctl %s: %s", args[0], msg)
		}
		return err
	}
	return nil
}

// hasCronLine and cleanCron find and remove the crontab line of an older
// toa; tests replace them.
var (
	hasCronLine = cronEnabled
	cleanCron   = func() {
		if on, err := hasCronLine(); err == nil && on {
			// macOS may ask once to let the terminal change the crontab. If the
			// answer is no, the line stays, and startedByOldSchedule makes it
			// do nothing.
			_ = cronDisable()
		}
	}
)

func agentFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return agentPath(home), nil
}

func guiDomain() string {
	return fmt.Sprintf("gui/%d", os.Getuid())
}

func enable(exe string) error {
	path, err := agentFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // G301: ~/Library/LaunchAgents is normally 0755.
		return err
	}
	if err := atomicfile.Write(path, agentPlist(exe), 0o644); err != nil {
		return err
	}

	// Unload an earlier version first, since bootstrap refuses a loaded label.
	_ = launchctl("bootout", guiDomain()+"/"+agentLabel)
	// Without a desktop session, as over SSH, this fails; the agent is then
	// loaded at the next sign-in, which is all that is needed.
	_ = launchctl("bootstrap", guiDomain(), path)

	cleanCron()
	return nil
}

func disable() error {
	path, err := agentFile()
	if err != nil {
		return err
	}
	_ = launchctl("bootout", guiDomain()+"/"+agentLabel) // Not loaded is fine.
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	cleanCron()
	return nil
}

// enabled counts the crontab line of an older toa as on: upgrade replaces it.
func enabled() (bool, error) {
	path, err := agentFile()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); err == nil {
		return true, nil
	}
	on, err := hasCronLine()
	if err != nil {
		return false, nil //nolint:nilerr // An unreadable crontab holds no schedule of toa.
	}
	return on, nil
}

// upgrade replaces the crontab line of toa v1.21 and earlier with the
// LaunchAgent. Once the agent exists it only checks that file.
func upgrade(exe string) error {
	path, err := agentFile()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if on, err := hasCronLine(); err != nil || !on {
		return nil //nolint:nilerr // No crontab line, nothing to replace.
	}
	return enable(exe)
}

// startedByOldSchedule reports a background run started by a crontab line
// that is still there next to the LaunchAgent: it must do nothing, as the
// Keychain cannot be opened from cron and the agent does the work.
func startedByOldSchedule() bool {
	if os.Getenv(schedulerEnv) == launchdName {
		return false
	}
	path, err := agentFile()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
