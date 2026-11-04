package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"claude-switch/internal/claude"
	"claude-switch/internal/profile"
)

// byteOrderMark is dropped from input because PowerShell adds one when piping.
const byteOrderMark = string(rune(0xFEFF))

// App holds everything a command needs. Tests build one with temp
// directories and in-memory input and output.
type App struct {
	paths   claude.Paths
	store   *profile.Store
	version string
	in      *bufio.Scanner
	out     io.Writer
	// color enables bold section titles in help output.
	color bool
	// isRunning reports whether a Claude Code process is running.
	isRunning func(context.Context) bool
}

// Main runs ccs with the given arguments and returns the process exit code.
// Ctrl+C cancels a running "claude auth" command.
func Main(args []string, version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app, err := newDefaultApp(version)
	if err == nil {
		err = app.Run(ctx, args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ccs:", formatError(err))
		return 1
	}
	return 0
}

// newDefaultApp returns an App wired to the real Claude Code files, the
// default profile store and the process's standard streams.
func newDefaultApp(version string) (*App, error) {
	paths, err := claude.DefaultPaths()
	if err != nil {
		return nil, err
	}
	store, err := profile.DefaultStore()
	if err != nil {
		return nil, err
	}

	return &App{
		paths:     paths,
		store:     store,
		version:   version,
		in:        bufio.NewScanner(os.Stdin),
		out:       os.Stdout,
		color:     os.Getenv("NO_COLOR") == "" && enableANSI(os.Stdout),
		isRunning: claude.IsRunning,
	}, nil
}

// formatError capitalizes the message for display, since Go error strings
// are lower-case by convention, and adds the next step for errors the user
// can fix.
func formatError(err error) string {
	msg := capitalize(err.Error())
	switch {
	case errors.Is(err, claude.ErrNotLoggedIn):
		msg += " — chạy 'ccs login [email]' hoặc 'ccs <tên>'"
	case errors.Is(err, profile.ErrNotFound):
		msg += " — xem danh sách bằng 'ccs ls'"
	}
	return msg
}

// Run executes one ccs invocation with args excluding the program name.
func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return a.cmdMenu(ctx)
	}

	first, rest := args[0], args[1:]
	switch first {
	case "-h", "--help":
		a.printHelp()
		return nil
	case "-v", "--version":
		a.printVersion()
		return nil
	}

	c, ok := findCommand(first)
	if !ok {
		return a.runShortcut(ctx, first, rest)
	}
	if hasHelpFlag(rest) {
		a.printCommandHelp(c)
		return nil
	}

	arg, err := c.checkArgs(rest)
	if err != nil {
		return err
	}
	return a.runCommand(ctx, c, arg)
}

// runShortcut handles "ccs <tên>", the short form of "ccs use <tên>".
func (a *App) runShortcut(ctx context.Context, first string, rest []string) error {
	if strings.HasPrefix(first, "-") {
		return fmt.Errorf("tùy chọn %q không hợp lệ — xem 'ccs --help'", first)
	}
	if len(rest) > 0 {
		return fmt.Errorf("lệnh %q không tồn tại — xem 'ccs --help'", first)
	}
	return a.cmdUse(ctx, first)
}

// runCommand dispatches a parsed command to its implementation.
func (a *App) runCommand(ctx context.Context, c *command, arg string) error {
	switch c.Name {
	case "use":
		return a.cmdUse(ctx, arg)
	case "ls":
		return a.cmdList()
	case "current":
		return a.cmdCurrent()
	case "add":
		return a.cmdAdd(arg)
	case "rm":
		return a.cmdRemove(arg)
	case "login":
		return a.cmdLogin(ctx, arg)
	case "logout":
		return a.cmdLogout(ctx)
	case "help":
		return a.cmdHelp(arg)
	case "version":
		a.printVersion()
		return nil
	}
	return fmt.Errorf("lệnh %q chưa được cài đặt", c.Name)
}

// hasHelpFlag reports whether args ask for help.
func hasHelpFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

// writef writes formatted text to the app's output. Write errors to a
// terminal are not actionable, so they are ignored.
func (a *App) writef(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
}

// writeln writes args and a newline to the app's output.
func (a *App) writeln(args ...any) {
	fmt.Fprintln(a.out, args...)
}

// readLine prints prompt and returns one trimmed line of input, or "" at EOF.
func (a *App) readLine(prompt string) string {
	a.writef("%s", prompt)
	if !a.in.Scan() {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(a.in.Text(), byteOrderMark))
}

// confirm asks a yes/no question; only "y" or "yes" count as yes.
func (a *App) confirm(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "y" || answer == "yes"
}

// printReloadHint reminds the user to restart running Claude Code sessions,
// which still hold the previous account's token.
func (a *App) printReloadHint(ctx context.Context) {
	if a.isRunning(ctx) {
		a.writeln("Lưu ý: Claude Code đang chạy — mở session mới hoặc 'Developer: Reload Window' trong VS Code để áp dụng.")
	}
}
