// Package cli implements the ccs command line: argument parsing, help and the
// user-facing commands built on top of the profile and claude packages.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"claude-switch/internal/claude"
	"claude-switch/internal/profile"
)

// App holds everything a command needs; tests build one with temp dirs and buffers.
type App struct {
	paths     claude.Paths
	store     *profile.Store
	version   string
	in        *bufio.Scanner
	out       io.Writer
	color     bool
	isRunning func() bool // reports a running Claude Code process
}

// Main runs ccs with the given arguments and returns the process exit code.
func Main(args []string, version string) int {
	app, err := newDefaultApp(version)
	if err == nil {
		err = app.Run(args)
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

// formatError capitalizes the message for display (Go errors are lower-case by
// convention) and adds the next step for errors the user can fix.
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

// Run executes one ccs invocation.
func (a *App) Run(args []string) error {
	if len(args) == 0 {
		return a.cmdMenu()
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
		return a.runShortcut(first, rest)
	}
	if hasHelpFlag(rest) {
		a.printCommandHelp(c)
		return nil
	}

	arg, err := c.checkArgs(rest)
	if err != nil {
		return err
	}
	return a.runCommand(c, arg)
}

// runShortcut handles "ccs <tên>", the short form of "ccs use <tên>".
func (a *App) runShortcut(first string, rest []string) error {
	if strings.HasPrefix(first, "-") {
		return fmt.Errorf("tùy chọn %q không hợp lệ — xem 'ccs --help'", first)
	}
	if len(rest) > 0 {
		return fmt.Errorf("lệnh %q không tồn tại — xem 'ccs --help'", first)
	}
	return a.cmdUse(first)
}

func (a *App) runCommand(c command, arg string) error {
	switch c.Name {
	case "use":
		return a.cmdUse(arg)
	case "ls":
		return a.cmdList()
	case "current":
		return a.cmdCurrent()
	case "add":
		return a.cmdAdd(arg)
	case "rm":
		return a.cmdRemove(arg)
	case "login":
		return a.cmdLogin(arg)
	case "logout":
		return a.cmdLogout()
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

// printf writes to the app's output; write errors to a terminal are not actionable.
func (a *App) printf(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
}

func (a *App) println(args ...any) {
	fmt.Fprintln(a.out, args...)
}

// readLine prints prompt and returns one trimmed input line ("" on EOF).
// A leading BOM is dropped because PowerShell adds one when piping input.
func (a *App) readLine(prompt string) string {
	a.printf("%s", prompt)
	if !a.in.Scan() {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(a.in.Text(), "\ufeff"))
}

func (a *App) confirm(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "y" || answer == "yes"
}

func (a *App) printReloadHint() {
	if a.isRunning() {
		a.println("Lưu ý: Claude Code đang chạy — mở session mới hoặc 'Developer: Reload Window' trong VS Code để áp dụng.")
	}
}
