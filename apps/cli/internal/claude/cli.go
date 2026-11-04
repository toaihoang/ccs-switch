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

// ErrCLINotFound means the Claude Code CLI is not on PATH.
var ErrCLINotFound = errors.New("'claude' not found in PATH; install the Claude Code CLI first")

// CommandError reports a failed Claude Code CLI command.
type CommandError struct {
	Args []string
	Err  error
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("'claude %s' failed: %v", strings.Join(e.Args, " "), e.Err)
}

func (e *CommandError) Unwrap() error {
	return e.Err
}

// validEmail is strict because on Windows the email reaches a cmd.exe command
// line (claude.cmd), where shell metacharacters would run commands.
var validEmail = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$`)

// IsValidEmail reports whether s is safe to pass to the Claude Code CLI.
func IsValidEmail(s string) bool {
	return validEmail.MatchString(s)
}

// IsCLIInstalled reports whether the Claude Code CLI is on PATH.
func IsCLIInstalled() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

// Login runs "claude auth login" in the current terminal.
func Login(ctx context.Context, email string) error {
	args := []string{"auth", "login"}
	if email != "" {
		if !IsValidEmail(email) {
			return fmt.Errorf("invalid email %q", email)
		}
		args = append(args, "--email", email)
	}
	return run(ctx, args...)
}

// Logout runs "claude auth logout".
func Logout(ctx context.Context) error {
	return run(ctx, "auth", "logout")
}

func run(ctx context.Context, args ...string) error {
	bin, err := exec.LookPath("claude")
	if err != nil {
		return ErrCLINotFound
	}

	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // G204: args are constants or an email checked by IsValidEmail.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return &CommandError{Args: args, Err: err}
	}
	return nil
}
