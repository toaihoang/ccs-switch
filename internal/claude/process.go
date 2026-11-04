package claude

import (
	"bytes"
	"os/exec"
	"runtime"
)

// IsRunning reports whether a Claude Code process is running. A running session
// keeps its old token in memory and may write it back when it refreshes.
func IsRunning() bool {
	if runtime.GOOS != "windows" {
		out, err := exec.Command("pgrep", "-x", "claude").Output()
		return err == nil && len(bytes.TrimSpace(out)) > 0
	}

	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq claude.exe", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	return bytes.Contains(bytes.ToLower(out), []byte("claude.exe"))
}
