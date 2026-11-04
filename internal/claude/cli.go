package claude

import (
	"context"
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

// IsValidEmail reports whether s is an email address that is safe to pass to
// the Claude Code CLI.
func IsValidEmail(s string) bool {
	return validEmail.MatchString(s)
}

// Login runs "claude auth login", pre-filling email when it is not empty. The
// browser flow and all messages go through the current terminal.
func Login(ctx context.Context, email string) error {
	args := []string{"auth", "login"}
	if email != "" {
		if !IsValidEmail(email) {
			return fmt.Errorf("email %q không hợp lệ", email)
		}
		args = append(args, "--email", email)
	}
	return run(ctx, args...)
}

// Logout runs "claude auth logout".
func Logout(ctx context.Context) error {
	return run(ctx, "auth", "logout")
}

// run executes the Claude Code CLI attached to the current terminal.
func run(ctx context.Context, args ...string) error {
	bin, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("không tìm thấy lệnh 'claude' trong PATH — hãy cài Claude Code CLI trước")
	}

	// The binary comes from LookPath and every argument is fixed or validated
	// by IsValidEmail, so no user input reaches the command line unchecked.
	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // G204: see comment above.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("'claude %s' thất bại: %w", strings.Join(args, " "), err)
	}
	return nil
}
