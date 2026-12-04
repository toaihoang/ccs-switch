package cli

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"toa/internal/claude"
	"toa/internal/config"
	"toa/internal/notify"
	"toa/internal/tray"
)

const (
	trayOn  = "on"
	trayOff = "off"
	// trayTipMax is the longest tooltip Windows shows.
	trayTipMax = 127
)

// trayControl starts, stops and registers the tray icon process; nil where
// there is no tray icon. Tests replace it so they never touch the desktop.
type trayControl interface {
	Running() bool
	Start(exe string) error
	Stop() error
	Autostart() bool
	SetAutostart(exe string) error
	RemoveAutostart() error
	// OpenConsole runs toa with args in a new console window.
	OpenConsole(exe string, args ...string) error
}

type systemTray struct{}

func (systemTray) Running() bool                           { return tray.Running() }
func (systemTray) Start(exe string) error                  { return tray.Start(exe) }
func (systemTray) Stop() error                             { return tray.Stop() }
func (systemTray) Autostart() bool                         { return tray.Autostart() }
func (systemTray) SetAutostart(exe string) error           { return tray.SetAutostart(exe) }
func (systemTray) RemoveAutostart() error                  { return tray.RemoveAutostart() }
func (systemTray) OpenConsole(e string, a ...string) error { return tray.OpenConsole(e, a...) }

func defaultTray() trayControl {
	if !tray.Supported {
		return nil
	}
	return systemTray{}
}

// runToaCommand runs this toa with args, as the tray does to switch accounts,
// and returns what it printed.
func runToaCommand(args ...string) ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return exec.Command(exe, args...).CombinedOutput() //nolint:gosec // G204: toa runs itself.
}

func (a *App) cmdTray(arg string) error {
	if strings.EqualFold(arg, tray.RunFlag) {
		return a.runTray()
	}
	if a.trayCtl == nil {
		return errors.New(a.t(msgErrTrayUnsupported))
	}
	switch strings.ToLower(arg) {
	case "":
		a.printTrayStatus()
		return nil
	case trayOn:
		if err := a.startTray(false); err != nil {
			return errors.New(a.t(msgErrTrayFailed, err))
		}
		a.saveTrayChoice(trayOn)
		a.writeln(a.t(msgTrayOn))
		return nil
	case trayOff:
		if err := a.stopTray(); err != nil {
			return errors.New(a.t(msgErrTrayFailed, err))
		}
		a.saveTrayChoice(trayOff)
		a.writeln(a.t(msgTrayOff))
		return nil
	}
	c, _ := findCommand("tray")
	return errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
}

// startTray registers the icon to start at sign-in and shows it now; with
// restart, a running icon is replaced, so it runs the toa just installed.
func (a *App) startTray(restart bool) error {
	exe, err := a.toaExe()
	if err != nil {
		return err
	}
	if err := a.trayCtl.SetAutostart(exe); err != nil {
		return err
	}
	if a.trayCtl.Running() {
		if !restart {
			return nil
		}
		if err := a.trayCtl.Stop(); err != nil {
			return err
		}
	}
	return a.trayCtl.Start(exe)
}

// stopTray closes the icon and keeps it from starting at sign-in.
func (a *App) stopTray() error {
	if err := a.trayCtl.Stop(); err != nil {
		return err
	}
	return a.trayCtl.RemoveAutostart()
}

func (a *App) printTrayStatus() {
	if a.trayCtl.Running() {
		a.writeln(a.t(msgTrayShown))
	} else {
		a.writeln(a.t(msgTrayHidden))
	}
	if a.trayCtl.Autostart() {
		a.writeln(a.t(msgTrayAutostartYes))
	} else {
		a.writeln(a.t(msgTrayAutostartNo))
	}
}

func (a *App) saveTrayChoice(choice string) {
	cfg, err := config.Load(a.configPath)
	if err != nil {
		return
	}
	cfg.Tray = choice
	_ = config.Save(a.configPath, cfg)
}

// ensureTray shows the tray icon without asking, as background renewal is
// turned on, unless the user turned it off with 'toa tray off'. Setup and
// 'toa update' call it with restart, so a running icon moves to the new toa;
// autoTray covers people who updated with an older toa, once.
func (a *App) ensureTray(restart bool) {
	if a.trayCtl == nil {
		return
	}
	cfg, err := a.loadConfig()
	if err != nil || cfg.Tray == trayOff || (cfg.Tray == trayOn && !restart) {
		return
	}
	if err := a.startTray(restart); err != nil {
		a.logBackground("showing the tray icon: " + err.Error())
		return // Try again next time.
	}
	a.saveTrayChoice(trayOn)
}

func (a *App) autoTray() {
	if a.isInstalled != nil && a.isInstalled() {
		a.ensureTray(false)
	}
}

// reopenTray shows the icon again when it is on but was closed from its
// menu, so opening Toa from the Start menu brings it back without a
// command. An icon turned off with 'toa tray off' stays off.
func (a *App) reopenTray() {
	if a.trayCtl == nil || a.isInstalled == nil || !a.isInstalled() {
		return
	}
	if cfg, err := a.loadConfig(); err != nil || cfg.Tray != trayOn || a.trayCtl.Running() {
		return
	}
	exe, err := a.toaExe()
	if err == nil {
		err = a.trayCtl.Start(exe)
	}
	if err != nil {
		a.logBackground("showing the tray icon again: " + err.Error())
	}
}

// forgetTray closes the icon and removes it from sign-in, for uninstall. A
// choice of "on" is forgotten, so a later install shows the icon again.
func (a *App) forgetTray() {
	if a.trayCtl == nil {
		return
	}
	if err := a.stopTray(); err != nil {
		a.writeln(a.t(msgErrTrayFailed, err))
	}
	if cfg, err := a.loadConfig(); err == nil && cfg.Tray == trayOn {
		a.saveTrayChoice("")
	}
}

// runTray is the process that shows the icon, until it is closed.
func (a *App) runTray() error {
	a.color = false
	a.statusInput = func() []byte { return nil }
	err := tray.Run(tray.Options{Tooltip: a.trayTooltip, Menu: a.trayMenu, Every: time.Minute})
	if errors.Is(err, tray.ErrRunning) {
		return nil
	}
	return err
}

func (a *App) trayTooltip() string {
	tip := "Toa · " + a.statusLine(time.Now())
	if r := []rune(tip); len(r) > trayTipMax {
		tip = string(r[:trayTipMax-1]) + "…"
	}
	return tip
}

// trayMenu lists the saved accounts, the one in use checked, then toa's own
// actions. It reads files only, so it opens at once.
func (a *App) trayMenu() []tray.Item {
	now := time.Now()
	list, _ := a.store.List()
	live, liveErr := claude.ReadSession(a.paths)
	active := ""
	if liveErr == nil {
		active = live.AccountInfo().UUID
	}

	var items []tray.Item
	type usageRow struct{ item, session, weekly int }
	var usage []usageRow
	for i := range list {
		p := &list[i]
		name := p.Name
		title := name
		if label := a.tableLabel(p); label != "" {
			title += " (" + label + ")"
		}
		isActive := p.Account.UUID != "" && p.Account.UUID == active
		session, weekly, known := p.Usage.Session, p.Usage.Weekly, p.Usage.Known()
		if isActive {
			if u := live.UsageInfo(); u.Known() {
				session, weekly, known = u.Session, u.Weekly, true
			}
		}

		// A tab puts what follows in a right-aligned column of the menu.
		item := tray.Item{Title: title, Checked: isActive}
		switch {
		case p.Revoked:
			item.Title += "\t" + a.t(msgTrayNeedsSignIn)
			item.OnClick = func() { a.trayOpen("--open-url", loginLink(name)) }
		case known:
			usage = append(usage, usageRow{len(items), trayPercent(session, now), trayPercent(weekly, now)})
		}
		if !p.Revoked && !isActive {
			item.OnClick = func() { a.traySwitch(name) }
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		items = append(items, tray.Item{Title: a.t(msgTrayNoAccounts), Disabled: true})
	}
	// Numbers padded to the same width keep the labels of every line in line.
	sessionWidth, weeklyWidth := 0, 0
	for _, u := range usage {
		sessionWidth = max(sessionWidth, len(strconv.Itoa(u.session)))
		weeklyWidth = max(weeklyWidth, len(strconv.Itoa(u.weekly)))
	}
	for _, u := range usage {
		items[u.item].Title += "\t" + a.trayUsage(u.session, sessionWidth, u.weekly, weeklyWidth)
	}

	autostart := a.trayCtl != nil && a.trayCtl.Autostart()
	return append(items,
		tray.Item{Separator: true},
		tray.Item{Title: a.t(msgTrayOpen), OnClick: func() { a.trayOpen() }},
		tray.Item{Separator: true},
		tray.Item{Title: a.t(msgTrayAutostart), Checked: autostart, OnClick: func() { a.trayToggleAutostart(!autostart) }},
		tray.Item{Title: a.t(msgTrayQuit), Quit: true},
	)
}

// trayUsage names each number, as the status line does: "Session 0% · Weekly 22%".
// Each number is padded to width digits with figure spaces, which are as wide
// as a digit, so the right-aligned column lines up on every line.
func (a *App) trayUsage(session, sessionWidth, weekly, weeklyWidth int) string {
	return a.t(msgLabelSession) + " " + padPercent(session, sessionWidth) + " · " +
		a.t(msgLabelWeekly) + " " + padPercent(weekly, weeklyWidth)
}

const figureSpace = "\u2007"

func padPercent(n, width int) string {
	s := strconv.Itoa(n)
	return strings.Repeat(figureSpace, max(width-len(s), 0)) + s + "%"
}

func trayPercent(l *claude.Limit, now time.Time) int {
	return int(math.Round(math.Min(math.Max(l.At(now), 0), 100)))
}

// traySwitch runs 'toa use' and shows what it said as a notification.
func (a *App) traySwitch(name string) {
	out, err := a.runToa("use", name)
	title := "Toa"
	if err != nil {
		title = a.t(msgTraySwitchFailed, name)
	}
	body := strings.TrimSpace(strings.ReplaceAll(string(out), "toa: ", ""))
	if body == "" && err != nil {
		body = err.Error()
	}
	if a.notify != nil {
		_ = a.notify(notify.Note{Title: title, Body: body})
	}
}

// trayOpen opens toa in a console window: the menu, or args such as a login.
func (a *App) trayOpen(args ...string) {
	exe, err := a.toaExe()
	if err == nil && a.trayCtl != nil {
		err = a.trayCtl.OpenConsole(exe, args...)
	}
	if err != nil {
		a.logBackground("opening toa from the tray icon: " + err.Error())
	}
}

func (a *App) trayToggleAutostart(on bool) {
	if a.trayCtl == nil {
		return
	}
	var err error
	if on {
		var exe string
		if exe, err = a.toaExe(); err == nil {
			err = a.trayCtl.SetAutostart(exe)
		}
	} else {
		err = a.trayCtl.RemoveAutostart()
	}
	if err != nil {
		a.logBackground("changing the tray icon's start at sign-in: " + err.Error())
		return
	}
	if on {
		a.saveTrayChoice(trayOn)
	} else {
		a.saveTrayChoice(trayOff)
	}
}
