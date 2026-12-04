//go:build !windows

package notify

import (
	"os/exec"
	"runtime"
)

// Clickable reports whether clicking a notification opens its Link: neither
// osascript nor notify-send can, without staying open to wait for the click.
const Clickable = false

func show(n Note) error {
	if runtime.GOOS == "darwin" {
		// 'system attribute' reads the environment, so the text is never AppleScript.
		return run(n, nil, "osascript", "-e",
			`display notification (system attribute "TOA_NOTIFY_BODY") with title (system attribute "TOA_NOTIFY_TITLE")`)
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return ErrUnsupported
	}
	return run(n, nil, "notify-send", "--app-name=Toa", n.Title, n.Body)
}

// Forget has nothing to remove outside Windows.
func Forget() error {
	return nil
}
