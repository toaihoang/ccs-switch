package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"

	"claude-switch/internal/claude"
	"claude-switch/internal/config"
	"claude-switch/internal/i18n"
	"claude-switch/internal/install"
	"claude-switch/internal/profile"
)

// byteOrderMark is dropped from input because PowerShell adds one when piping.
const byteOrderMark = string(rune(0xFEFF))

// yesAnswers accepts English and Vietnamese ("có") answers to [y/N] prompts.
var yesAnswers = []string{"y", "yes", "c", "co", "có"}

// App runs ccs commands against injectable paths and streams.
type App struct {
	paths      claude.Paths
	store      *profile.Store
	configPath string
	version    string
	in         *bufio.Scanner
	out        io.Writer
	color      bool
	lang       i18n.Lang
	langSource langSource

	// System hooks, replaced in tests so they never spawn processes, edit the
	// registry or depend on the machine's language.
	isRunning   func(context.Context) bool
	isInstalled func() bool
	install     func() (install.Result, error)
	uninstall   func() error
	getenv      func(string) string
	detectLang  func() i18n.Lang
}

// Main runs ccs and returns the process exit code.
func Main(args []string, version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app, err := newDefaultApp(version)

	// Explorer closes the console window as soon as ccs exits, so a
	// double-clicked ccs pauses before exiting to let the user read the output.
	doubleClicked := len(args) == 0 && startedByDoubleClick()
	if doubleClicked && app != nil {
		defer app.waitForEnter()
	}

	if err == nil {
		if doubleClicked {
			err = app.runDoubleClick(ctx)
		} else {
			err = app.Run(ctx, args)
		}
	}
	if err != nil {
		msg := err.Error()
		if app != nil {
			msg = app.formatError(err)
		}
		fmt.Fprintln(os.Stderr, "ccs:", msg)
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

	a := &App{
		paths:       paths,
		store:       store,
		configPath:  filepath.Join(store.Root(), "config.json"),
		version:     version,
		in:          bufio.NewScanner(os.Stdin),
		out:         os.Stdout,
		color:       os.Getenv("NO_COLOR") == "" && enableANSI(os.Stdout),
		isRunning:   claude.IsRunning,
		isInstalled: install.IsInstalled,
		install:     install.Install,
		uninstall:   install.Uninstall,
		getenv:      os.Getenv,
		detectLang:  i18n.Detect,
	}

	// A broken config file must not lock the user out; it only loses the
	// saved language until 'ccs lang' rewrites it.
	cfg, _ := config.Load(a.configPath)
	a.lang, a.langSource = resolveLang(a.getenv(langEnv), cfg.Language, a.detectLang)
	return a, nil
}

// formatError translates the errors users can act on and capitalizes the
// rest for display, since Go error strings are lower-case by convention.
func (a *App) formatError(err error) string {
	var (
		notFound  *profile.NotFoundError
		invalid   *profile.InvalidNameError
		ambiguous *profile.AmbiguousNameError
		failed    *claude.CommandError
	)
	switch {
	case errors.Is(err, claude.ErrNotLoggedIn):
		return a.t(msgErrNotLoggedIn)
	case errors.Is(err, claude.ErrCLINotFound):
		return a.t(msgErrClaudeMissing)
	case errors.As(err, &notFound):
		return a.t(msgErrNoProfile, notFound.Name)
	case errors.As(err, &invalid):
		return a.t(msgErrInvalidName, invalid.Name)
	case errors.As(err, &ambiguous):
		return a.t(msgErrAmbiguous, ambiguous.Input, strings.Join(ambiguous.Matches, ", "))
	case errors.As(err, &failed):
		return a.t(msgErrClaudeFailed, strings.Join(failed.Args, " "), failed.Err)
	}
	return capitalize(err.Error())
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

	arg, err := a.checkArgs(c, rest)
	if err != nil {
		return err
	}
	return a.runCommand(ctx, c, arg)
}

// runShortcut handles "ccs <name>", the short form of "ccs use <name>".
func (a *App) runShortcut(ctx context.Context, first string, rest []string) error {
	if strings.HasPrefix(first, "-") {
		return errors.New(a.t(msgErrUnknownFlag, first))
	}
	if len(rest) > 0 {
		return errors.New(a.t(msgErrUnknownCommand, first))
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
	case "lang":
		return a.cmdLang(arg)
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
	return slices.Contains(yesAnswers, strings.ToLower(a.readLine(prompt)))
}

func (a *App) confirmDefaultYes(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	return answer == "" || slices.Contains(yesAnswers, answer)
}

func (a *App) waitForEnter() {
	a.readLine("\n" + a.t(msgPressEnter))
}

func (a *App) printReloadHint(ctx context.Context) {
	if a.isRunning(ctx) {
		a.writeln(a.t(msgReloadHint))
	}
}
