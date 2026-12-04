//go:build !windows

package schedule

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// cronMarker ends the crontab line of toa, so it can be found and replaced
// without touching the user's other jobs.
const cronMarker = "# toa: renew saved logins"

func enable(exe string) error {
	lines, err := readCrontab()
	if err != nil {
		return err
	}
	return writeCrontab(append(withoutToa(lines), cronLine(exe)))
}

func disable() error {
	lines, err := readCrontab()
	if err != nil {
		return err
	}
	kept := withoutToa(lines)
	if len(kept) == len(lines) {
		return nil
	}
	return writeCrontab(kept)
}

func enabled() (bool, error) {
	lines, err := readCrontab()
	if err != nil {
		return false, err
	}
	return len(withoutToa(lines)) != len(lines), nil
}

// cronLine runs toa every 12 hours, at a minute few other jobs use.
func cronLine(exe string) string {
	quoted := "'" + strings.ReplaceAll(exe, "'", `'\''`) + "'"
	return fmt.Sprintf("17 */12 * * * %s refresh %s >/dev/null 2>&1 %s", quoted, BackgroundFlag, cronMarker)
}

func withoutToa(lines []string) []string {
	var kept []string
	for _, l := range lines {
		if !strings.HasSuffix(strings.TrimSpace(l), cronMarker) {
			kept = append(kept, l)
		}
	}
	return kept
}

func readCrontab() ([]string, error) {
	if _, err := exec.LookPath("crontab"); err != nil {
		return nil, ErrUnsupported
	}
	out, err := exec.Command("crontab", "-l").Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, nil // The user has no crontab yet.
		}
		return nil, err
	}
	text := strings.TrimRight(string(out), "\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

func writeCrontab(lines []string) error {
	cmd := exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("crontab: %s", msg)
		}
		return err
	}
	return nil
}
