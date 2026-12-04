//go:build !windows

package notify

import (
	"os/exec"
	"runtime"
)

func show(title, body string) error {
	if runtime.GOOS == "darwin" {
		// 'system attribute' reads the environment, so the text is never AppleScript.
		return run(title, body, nil, "osascript", "-e",
			`display notification (system attribute "`+bodyEnv+`") with title (system attribute "`+titleEnv+`")`)
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return ErrUnsupported
	}
	return run(title, body, nil, "notify-send", "--app-name=Toa", title, body)
}

// Forget has nothing to remove outside Windows.
func Forget() error {
	return nil
}
