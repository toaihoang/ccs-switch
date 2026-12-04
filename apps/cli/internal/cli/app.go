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

	"toa/internal/claude"
	"toa/internal/config"
	"toa/internal/i18n"
	"toa/internal/install"
	"toa/internal/notify"
	"toa/internal/profile"
	"toa/internal/schedule"
	"toa/internal/secret"
	"toa/internal/term"
	"toa/internal/tray"
	"toa/internal/update"
)

// byteOrderMark is dropped from input because PowerShell adds one when piping.
const byteOrderMark = string(rune(0xFEFF))

// yesAnswers accepts English and Vietnamese ("có") answers to [y/N] prompts.
var yesAnswers = []string{"y", "yes", "c", "co", "có"}

// App runs toa commands against injectable paths and streams.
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
	eof        bool // Input is exhausted; prompts then mean "no".

	// System hooks, replaced in tests so they never spawn processes, open a
	// browser, edit the registry or depend on the machine's language.
	isRunning    func(context.Context) bool
	isInstalled  func() bool
	install      func() (install.Result, error)
	uninstall    func() error
	login        func(ctx context.Context, email string) error
	hasClaudeCLI func() bool
	getenv       func(string) string
	detectLang   func() i18n.Lang
	// refreshToken renews saved tokens over the network; nil turns renewal off.
	refreshToken func(ctx context.Context, creds []byte) ([]byte, error)

	// openKeys switches the terminal to key-by-key input for the arrow-key
	// menu; nil when input or output is not an interactive terminal, and the
	// menu then asks for a number instead.
	openKeys func() (keyReader, error)

	// statusInput returns what Claude Code pipes to 'toa statusline'.
	statusInput func() []byte

	// Updates: a nil hook means no network; updateHints enables the daily check.
	latestRelease  func(context.Context) (update.Release, error)
	installRelease func(context.Context, update.Release) (install.Result, error)
	updateHints    bool

	// Doctor: where toa is installed, which copies are on PATH, and their versions.
	installedExe func() string
	toaOnPath    func() []string
	exeVersion   func(ctx context.Context, exe string) string

	// Background renewal; nil hooks mean the system has no scheduler toa uses.
	scheduleEnable  func(exe string) error
	scheduleDisable func() error
	scheduleEnabled func() (bool, error)
	// scheduleUpgrade updates a schedule left by an older toa; oldSchedule
	// reports a background run started by one that could not be removed.
	scheduleUpgrade func(exe string) error
	oldSchedule     func() bool

	// Desktop notifications from the background renewal; nil shows none.
	notify       func(notify.Note) error
	forgetNotify func() error
	// notifyClicks is whether clicking a notification opens its link.
	notifyClicks bool

	// launch runs a command for 'toa run' and returns its exit code.
	launch func(command, env []string) (int, error)

	// trayCtl controls the tray icon; nil where there is none. runToa runs
	// this toa with arguments, as the tray icon does to switch accounts.
	trayCtl trayControl
	runToa  func(args ...string) ([]byte, error)
}

// Main runs toa and returns the process exit code.
func Main(args []string, version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app, err := newDefaultApp(version)

	// A console that toa owns alone (File Explorer, the Start menu shortcut or
	// "Uninstall" in Settings) closes as soon as toa exits, so pause first to
	// let the user read the output.
	// Claude Code and the scheduler run toa in a console of its own, where
	// nobody can press Enter; never pause there.
	unattended := len(args) > 0 && (args[0] == statusLineArg || slices.Contains(args, schedule.BackgroundFlag) ||
		(args[0] == "tray" && slices.Contains(args, tray.RunFlag)))
	ownConsole := startedByDoubleClick() && !unattended
	doubleClicked := len(args) == 0 && ownConsole
	if ownConsole && app != nil {
		defer app.waitForEnter()
	}

	if err == nil {
		if doubleClicked {
			err = app.runDoubleClick(ctx)
		} else {
			err = app.Run(ctx, args)
		}
	}
	var exitCode *exitCodeError
	if errors.As(err, &exitCode) {
		return exitCode.code
	}
	if err != nil {
		msg := err.Error()
		if app != nil {
			msg = app.formatError(err)
		}
		fmt.Fprintln(os.Stderr, "toa:", msg)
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

	ansi := enableANSI(os.Stdout)
	a := &App{
		paths:        paths,
		store:        store,
		configPath:   filepath.Join(store.Root(), "config.json"),
		version:      version,
		in:           bufio.NewScanner(os.Stdin),
		out:          os.Stdout,
		color:        os.Getenv("NO_COLOR") == "" && ansi,
		isRunning:    claude.IsRunning,
		isInstalled:  install.IsInstalled,
		install:      func() (install.Result, error) { return install.Install(version) },
		uninstall:    install.Uninstall,
		login:        claude.Login,
		hasClaudeCLI: claude.IsCLIInstalled,
		getenv:       os.Getenv,
		detectLang:   i18n.Detect,
	}
	a.refreshToken = defaultRefresher(a.getenv)
	a.statusInput = readPipedStdin
	a.latestRelease, a.installRelease = defaultUpdater(a.getenv)
	a.updateHints = a.getenv(noUpdateCheckEnv) == ""
	a.installedExe = func() string {
		exe, _ := install.Exe()
		return exe
	}
	a.toaOnPath = findToaOnPath
	a.exeVersion = versionOf
	a.scheduleEnable, a.scheduleDisable, a.scheduleEnabled = schedule.Enable, schedule.Disable, schedule.Enabled
	a.scheduleUpgrade, a.oldSchedule = schedule.Upgrade, schedule.StartedByOldSchedule
	a.notify, a.forgetNotify, a.notifyClicks = notify.Show, notify.Forget, notify.Clickable
	a.launch = launchCommand
	a.trayCtl, a.runToa = defaultTray(), runToaCommand
	if ansi && term.IsTerminal(os.Stdin) && os.Getenv("TERM") != "dumb" {
		a.openKeys = openTerminalKeys
	}

	// A broken config file must not lock the user out; it only loses the
	// saved language until 'toa lang' rewrites it.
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
		exists    *profile.ExistsError
		failed    *claude.CommandError
	)
	switch {
	case errors.Is(err, claude.ErrNotLoggedIn):
		return a.t(msgErrNotLoggedIn)
	case errors.Is(err, claude.ErrCLINotFound):
		return a.t(msgErrClaudeMissing)
	case errors.As(err, &notFound):
		return a.t(msgErrNoProfile, notFound.Name)
	case errors.As(err, &exists):
		return a.t(msgErrProfileExists, exists.Name)
	case errors.Is(err, profile.ErrLocked):
		return a.t(msgErrProfileBusy)
	case errors.Is(err, secret.ErrKeychainLocked):
		return a.t(msgErrKeychainLocked)
	case errors.As(err, &invalid):
		return a.t(msgErrInvalidName, invalid.Name)
	case errors.As(err, &ambiguous):
		return a.t(msgErrAmbiguous, ambiguous.Input, strings.Join(ambiguous.Matches, ", "))
	case errors.As(err, &failed):
		return a.t(msgErrClaudeFailed, strings.Join(failed.Args, " "), failed.Err)
	}
	return capitalize(err.Error())
}

// Run executes one toa invocation; args excludes the program name.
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
	case notify.OpenURLFlag:
		return a.cmdOpenURL(ctx, rest)
	case completeArg:
		return a.cmdComplete(rest)
	}

	c, ok := findCommand(first)
	if !ok {
		return a.runShortcut(ctx, first, rest)
	}
	if hasHelpFlag(rest) {
		a.printCommandHelp(c)
		return nil
	}

	args, err := a.checkArgs(c, rest)
	if err != nil {
		return err
	}
	return a.runCommand(ctx, c, args)
}

// runShortcut handles "toa <name>", the short form of "toa use <name>".
func (a *App) runShortcut(ctx context.Context, first string, rest []string) error {
	if strings.HasPrefix(first, "-") {
		return errors.New(a.t(msgErrUnknownFlag, first))
	}
	if len(rest) > 0 {
		return errors.New(a.t(msgErrUnknownCommand, first))
	}
	return a.cmdUse(ctx, first)
}

func (a *App) runCommand(ctx context.Context, c *command, args []string) error {
	arg, arg2 := "", ""
	if len(args) > 0 {
		arg = args[0]
	}
	if len(args) > 1 {
		arg2 = args[1]
	}

	switch c.Name {
	case "run":
		return a.cmdRun(ctx, args)
	case "label":
		return a.cmdLabel(arg, arg2, len(args) > 1)
	case "rename":
		return a.cmdRename(arg, arg2)
	case "use":
		return a.cmdUse(ctx, arg)
	case "ls":
		return a.cmdList(ctx, arg)
	case "refresh":
		return a.cmdRefresh(ctx, arg)
	case "statusline":
		return a.cmdStatusLine(arg)
	case "doctor":
		return a.cmdDoctor(ctx)
	case "schedule":
		return a.cmdSchedule(arg)
	case "tray":
		return a.cmdTray(arg)
	case "completion":
		return a.cmdCompletion(arg)
	case "update":
		return a.cmdUpdate(ctx)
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
		return a.runInstallCommand()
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
		if arg == "--" {
			return false // What follows belongs to another command.
		}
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
		a.eof = true
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(a.in.Text(), byteOrderMark))
}

func (a *App) confirm(prompt string) bool {
	return slices.Contains(yesAnswers, strings.ToLower(a.readLine(prompt)))
}

// confirmDefaultYes treats Enter as yes but end of input as no, so closed or
// piped input can never loop through a "yes" prompt.
func (a *App) confirmDefaultYes(prompt string) bool {
	answer := strings.ToLower(a.readLine(prompt))
	if a.eof {
		return false
	}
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
