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
	"claude-switch/internal/install"
	"claude-switch/internal/profile"
)

// byteOrderMark is dropped from input because PowerShell adds one when piping.
const byteOrderMark = string(rune(0xFEFF))

// App runs ccs commands against injectable paths and streams.
type App struct {
	paths   claude.Paths
	store   *profile.Store
	version string
	in      *bufio.Scanner
	out     io.Writer
	color   bool

	// System hooks, replaced in tests so they never spawn processes or edit the registry.
	isRunning   func(context.Context) bool
	isInstalled func() bool
	install     func() (install.Result, error)
	uninstall   func() error
}

// Main runs ccs and returns the process exit code.
func Main(args []string, version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Explorer closes the console window as soon as ccs exits, so a
	// double-clicked ccs pauses before exiting to let the user read the output.
	doubleClicked := len(args) == 0 && startedByDoubleClick()
	if doubleClicked {
		defer waitForEnter()
	}

	app, err := newDefaultApp(version)
	if err == nil {
		if doubleClicked {
			err = app.runDoubleClick(ctx)
		} else {
			err = app.Run(ctx, args)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ccs:", formatError(err))
		return 1
	}
	return 0
}

func waitForEnter() {
	fmt.Print("\nPress Enter to close this window.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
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
		paths:       paths,
		store:       store,
		version:     version,
		in:          bufio.NewScanner(os.Stdin),
		out:         os.Stdout,
		color:       os.Getenv("NO_COLOR") == "" && enableANSI(os.Stdout),
		isRunning:   claude.IsRunning,
		isInstalled: install.IsInstalled,
		install:     install.Install,
		uninstall:   install.Uninstall,
	}, nil
}

// formatError capitalizes only for display: Go error strings are lower-case by convention.
func formatError(err error) string {
	msg := capitalize(err.Error())
	switch {
	case errors.Is(err, claude.ErrNotLoggedIn):
		msg += "; run 'ccs login [email]' or 'ccs <name>'"
	case errors.Is(err, profile.ErrNotFound):
		msg += "; see 'ccs ls'"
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

// runShortcut handles "ccs <name>", the short form of "ccs use <name>".
func (a *App) runShortcut(ctx context.Context, first string, rest []string) error {
	if strings.HasPrefix(first, "-") {
		return fmt.Errorf("unknown flag %q; see 'ccs --help'", first)
	}
	if len(rest) > 0 {
		return fmt.Errorf("unknown command %q; see 'ccs --help'", first)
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
	case "install":
		return a.cmdInstall()
	case "uninstall":
		return a.cmdUninstall()
	case "help":
		return a.cmdHelp(arg)
	case "version":
		a.printVersion()
		return nil
	}
	return fmt.Errorf("command %q is not implemented", c.Name)
}

func hasHelpFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func (a *App) writef(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
}

func (a *App) writeln(args ...any) {
	fmt.Fprintln(a.out, args...)
}

func (a *App) readLine(prompt string) string {
	a.writef("%s", prompt)
	if !a.in.Scan() {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(a.in.Text(), byteOrderMark))
}

func (a *App) confirm(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "y" || answer == "yes"
}

func (a *App) confirmDefaultYes(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "" || answer == "y" || answer == "yes"
}

func (a *App) printReloadHint(ctx context.Context) {
	if a.isRunning(ctx) {
		a.writeln("Note: Claude Code is running. Start a new session, or run 'Developer: Reload Window' in VS Code, to use the new account.")
	}
}
