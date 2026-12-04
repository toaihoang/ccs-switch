// Package proc tells whether a process is still running, so a marker file
// left by a toa that was closed abruptly can be told from one in use.
package proc

// Alive reports whether a process with this id is running. When it cannot
// tell, as for a process of another user, it says yes: a marker is then kept
// rather than taken over.
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return alive(pid)
}
