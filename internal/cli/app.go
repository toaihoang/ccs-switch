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

// App holds everything a command needs, so tests can run commands against
// temp directories and in-memory streams.
type App struct {
	paths     claude.Paths
	store     *profile.Store
	version   string
	in        *bufio.Scanner
	out       io.Writer
	color     bool                       // Bold help titles; off when output is redirected.
	isRunning func(context.Context) bool // Replaced in tests to avoid spawning tasklist.
}

// Main runs ccs and returns the process exit code.
func Main(args []string, version string) int {
	// Ctrl+C cancels a running "claude auth" command instead of orphaning it.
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

// formatError capitalizes the message, since Go error strings are lower-case
// by convention, and tells the user what to do next where possible.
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

// Run executes one ccs invocation; args excludes the program name.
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

func hasHelpFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

// writef and writeln ignore write errors: there is nothing useful to do when
// the terminal itself fails.
func (a *App) writef(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
}

func (a *App) writeln(args ...any) {
	fmt.Fprintln(a.out, args...)
}

// readLine returns "" at EOF, which callers treat as "cancel".
func (a *App) readLine(prompt string) string {
	a.writef("%s", prompt)
	if !a.in.Scan() {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(a.in.Text(), byteOrderMark))
}

// confirm defaults to no: anything but "y" or "yes" cancels.
func (a *App) confirm(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "y" || answer == "yes"
}

// printReloadHint warns that running sessions still hold the previous
// account's token until they restart.
func (a *App) printReloadHint(ctx context.Context) {
	if a.isRunning(ctx) {
		a.writeln("Lưu ý: Claude Code đang chạy — mở session mới hoặc 'Developer: Reload Window' trong VS Code để áp dụng.")
	}
}
