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

// Scheme is the URL scheme of toa links such as toaswitch://login/work. On
// Windows, Show registers it to run 'toa OpenURLFlag <link>', so clicking a
// notification opens toa.
const Scheme = "toaswitch"

// OpenURLFlag is the argument the registered scheme passes before the link.
const OpenURLFlag = "--open-url"

// ErrUnsupported means this system has no notification tool toa can use.
var ErrUnsupported = errors.New("no notification tool on this system")

// Note is one notification. Link and Button are used only where notifications
// can be clicked (see Clickable): clicking opens Link, and Button, if set,
// adds a button that does the same.
type Note struct {
	Title, Body  string
	Link, Button string
}

// Show displays n.
func Show(n Note) error {
	return show(n)
}

// run starts name with the notification in its environment and reports its
// error output.
func run(n Note, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...) //nolint:gosec // G204: fixed programs and scripts; the text goes through the environment.
	cmd.Env = append(append(os.Environ(),
		"TOA_NOTIFY_TITLE="+n.Title, "TOA_NOTIFY_BODY="+n.Body,
		"TOA_NOTIFY_LINK="+n.Link, "TOA_NOTIFY_BUTTON="+n.Button), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errors.New(name + ": " + msg)
		}
		return err
	}
	return nil
}
