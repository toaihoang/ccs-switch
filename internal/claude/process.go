package claude

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
)

// IsRunning reports whether a Claude Code process is running. A running
// session keeps its old token in memory and may write it back when it
// refreshes, so callers warn the user to restart it.
func IsRunning(ctx context.Context) bool {
	if runtime.GOOS != "windows" {
		out, err := exec.CommandContext(ctx, "pgrep", "-x", "claude").Output()
		return err == nil && len(bytes.TrimSpace(out)) > 0
	}

	out, err := exec.CommandContext(ctx, "tasklist", "/FI", "IMAGENAME eq claude.exe", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	return bytes.Contains(bytes.ToLower(out), []byte("claude.exe"))
}
