package claude

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// validEmail is deliberately strict: on Windows the email ends up on a cmd.exe
// command line (claude.cmd), so shell metacharacters must never get through.
var validEmail = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$`)

// IsValidEmail reports whether s is an email address safe to pass to the Claude CLI.
func IsValidEmail(s string) bool {
	return validEmail.MatchString(s)
}

// Login runs "claude auth login", pre-filling email when it is not empty.
// The browser flow and all messages go through the current terminal.
func Login(email string) error {
	args := []string{"auth", "login"}
	if email != "" {
		if !IsValidEmail(email) {
			return fmt.Errorf("email %q không hợp lệ", email)
		}
		args = append(args, "--email", email)
	}
	return run(args...)
}

// Logout runs "claude auth logout".
func Logout() error {
	return run("auth", "logout")
}

func run(args ...string) error {
	bin, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("không tìm thấy lệnh 'claude' trong PATH — hãy cài Claude Code CLI trước")
	}

	// bin comes from LookPath("claude") and args are fixed or validated (IsValidEmail).
	cmd := exec.Command(bin, args...) //nolint:gosec // G204: see comment above
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("'claude %s' thất bại: %w", strings.Join(args, " "), err)
	}
	return nil
}
