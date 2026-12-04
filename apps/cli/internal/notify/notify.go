// Package notify shows a desktop notification: a toast on Windows, Notification
// Center on macOS and notify-send elsewhere. It is for the background renewal,
// whose output nobody reads. The text is passed through the environment, never
// spliced into a script.
package notify

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// AppID is the Windows AppUserModelID toasts are shown under. It is registered
// under HKCU\Software\Classes\AppUserModelId, where its display name, "Toa",
// is what the toast and Settings > System > Notifications show.
const AppID = "Toa"

// ErrUnsupported means this system has no notification tool toa can use.
var ErrUnsupported = errors.New("no notification tool on this system")

const (
	titleEnv = "TOA_NOTIFY_TITLE"
	bodyEnv  = "TOA_NOTIFY_BODY"
)

// Show displays title and body.
func Show(title, body string) error {
	return show(title, body)
}

// run starts name with the notification text and env in its environment and
// reports its error output.
func run(title, body string, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...) //nolint:gosec // G204: fixed programs and scripts; the text goes through the environment.
	cmd.Env = append(append(os.Environ(), titleEnv+"="+title, bodyEnv+"="+body), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errors.New(name + ": " + msg)
		}
		return err
	}
	return nil
}
