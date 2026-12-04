package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"toa/internal/config"
	"toa/internal/notify"
	"toa/internal/schedule"
)

const (
	backgroundTimeout = 2 * time.Minute
	// staleRun is how old the last background run may be before doctor warns.
	staleRun = 3 * 24 * time.Hour
	maxLog   = 64 << 10

	// noNotifyEnv turns off the notification about logins that need signing
	// in again.
	noNotifyEnv = "TOA_NO_NOTIFY"
)

func (a *App) cmdSchedule(arg string) error {
	switch strings.ToLower(arg) {
	case "":
		return a.printScheduleStatus()
	case "on":
		return a.enableSchedule()
	case "off":
		return a.disableSchedule()
	}
	c, _ := findCommand("schedule")
	return errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
}

// scheduleError explains a refusal of the scheduler.
func (a *App) scheduleError(err error) error {
	if errors.Is(err, schedule.ErrAccessDenied) {
		return errors.New(a.t(msgErrScheduleAdmin))
	}
	return errors.New(a.t(msgErrScheduleFailed, err))
}

func (a *App) enableSchedule() error {
	if err := a.startSchedule(); err != nil {
		return a.scheduleError(err)
	}
	a.saveScheduleChoice(scheduleOn)
	a.writeln(a.t(msgScheduleOn, a.scheduleWhen()))
	return nil
}

// startSchedule points the scheduler at the installed toa.
func (a *App) startSchedule() error {
	exe, err := a.toaExe()
	if err != nil {
		return err
	}
	return a.scheduleEnable(exe)
}

func (a *App) disableSchedule() error {
	on, err := a.scheduleEnabled()
	if err != nil {
		return a.scheduleError(err)
	}
	if !on {
		a.saveScheduleChoice(scheduleOff)
		a.writeln(a.t(msgScheduleAlreadyOff))
		return nil
	}
	if err := a.scheduleDisable(); err != nil {
		return a.scheduleError(err)
	}
	a.saveScheduleChoice(scheduleOff)
	a.writeln(a.t(msgScheduleOff))
	return nil
}

func (a *App) printScheduleStatus() error {
	on, err := a.scheduleEnabled()
	if err != nil {
		return a.scheduleError(err)
	}
	if !on {
		a.writeln(a.t(msgScheduleStatusOff))
		return nil
	}
	a.writeln(a.t(msgScheduleStatusOn, a.scheduleWhen()))
	a.writeln(a.lastRunText(schedule.LoadRun(a.runFile())))
	return nil
}

func (a *App) lastRunText(r schedule.Run) string {
	if r.At.IsZero() {
		return a.t(msgScheduleNeverRun)
	}
	text := a.t(msgScheduleLastRun, r.At.Local().Format("2006-01-02 15:04"), len(r.Renewed))
	if n := len(r.Revoked); n > 0 {
		text += " " + a.t(msgScheduleRunRevoked, strings.Join(r.Revoked, ", "))
	}
	if n := len(r.Failed); n > 0 {
		text += " " + a.t(msgScheduleRunFailed, n)
	}
	return text
}

func (a *App) scheduleWhen() string {
	switch runtime.GOOS {
	case "windows":
		return a.t(msgScheduleWhenWindows)
	case "darwin":
		return a.t(msgScheduleWhenMac)
	}
	return a.t(msgScheduleWhenCron)
}

// runBackgroundRefresh is what the scheduler runs. Nobody reads its output, so
// it records the outcome for 'toa schedule' and 'toa doctor' instead, and it
// does not fail: a failure would only fill the scheduler's history.
func (a *App) runBackgroundRefresh(ctx context.Context) error {
	if a.oldSchedule != nil && a.oldSchedule() {
		return nil // A crontab line left by an older toa; the LaunchAgent does the work.
	}
	ctx, cancel := context.WithTimeout(ctx, backgroundTimeout)
	defer cancel()

	run := schedule.Run{At: time.Now()}
	var refused []refreshResult
	if a.refreshToken != nil {
		a.captureLive()
		results, err := a.refreshProfiles(ctx, "", false)
		if err != nil {
			a.logBackground(err.Error()) // Such as a locked Keychain; the next 'toa' renews instead.
		}
		for _, r := range results {
			switch r.outcome {
			case refreshDone:
				run.Renewed = append(run.Renewed, r.name)
			case refreshRevoked:
				refused = append(refused, r)
			case refreshFailed:
				run.Failed = append(run.Failed, r.name)
				a.logBackground(fmt.Sprintf("%s: %v", r.name, r.err))
			case refreshNotNeeded, refreshActive, refreshBusy, refreshRunning:
			}
		}
	}

	// Logins refused earlier are not tried again, so list them from the store:
	// 'toa schedule' keeps naming them until they are signed in again.
	if list, err := a.store.List(); err == nil {
		for i := range list {
			if list[i].Revoked {
				run.Revoked = append(run.Revoked, list[i].Name)
			}
		}
	}

	_ = schedule.SaveRun(a.runFile(), run)
	a.logBackground(fmt.Sprintf("renewed %d, refused %d, failed %d", len(run.Renewed), len(refused), len(run.Failed)))
	a.notifyRefused(refused)
	return nil
}

// notifyRefused tells about logins the server has just refused. Each refusal
// is found once, as refused logins are not tried again, so the notification
// does not repeat every day.
func (a *App) notifyRefused(refused []refreshResult) {
	if len(refused) == 0 || a.notify == nil || a.getenv(noNotifyEnv) != "" {
		return
	}
	who := func(r refreshResult) string {
		if r.email != "" {
			return r.email
		}
		return r.name
	}

	// Where a click opens the link, the notification says to click; elsewhere
	// it gives the command to run.
	n := notify.Note{Title: a.t(msgNotifyRevokedTitle)}
	if len(refused) == 1 {
		r := refused[0]
		n.Body = a.t(msgNotifyRevokedOne, who(r), who(r))
		if a.notifyClicks {
			n.Body = a.t(msgNotifyRevokedOneClick, who(r))
			n.Link, n.Button = loginLink(r.name), a.t(msgNotifyButtonSignIn)
		}
	} else {
		names := make([]string, len(refused))
		for i, r := range refused {
			names[i] = who(r)
		}
		n.Body = a.t(msgNotifyRevokedMany, len(refused), strings.Join(names, ", "))
		if a.notifyClicks {
			n.Body = a.t(msgNotifyRevokedManyClick, len(refused), strings.Join(names, ", "))
			n.Link, n.Button = openLink(), a.t(msgNotifyButtonOpen)
		}
	}
	if err := a.notify(n); err != nil {
		a.logBackground("notification: " + err.Error())
	}
}

// logBackground appends a line to ~/.toa/renew.log, keeping it small.
func (a *App) logBackground(line string) {
	path := filepath.Join(a.store.Root(), "renew.log")
	if info, err := os.Stat(path); err == nil && info.Size() > maxLog {
		_ = os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), line)
}

func (a *App) runFile() string {
	return filepath.Join(a.store.Root(), "renew.json")
}

// The choice about background renewal kept in config.json.
const (
	scheduleOn  = "on"
	scheduleOff = "off"
)

func (a *App) saveScheduleChoice(choice string) {
	cfg, err := config.Load(a.configPath)
	if err != nil {
		return
	}
	cfg.Schedule = choice
	_ = config.Save(a.configPath, cfg)
}

// ensureSchedule turns background renewal on without asking, so nobody has
// to know it exists, unless the user turned it off with 'toa schedule off'.
// Setup and 'toa update' call it directly; autoSchedule covers people who
// updated with an older toa. The outcome is kept in config.json, so it runs
// once: a system that refuses the schedule is not asked again on every run,
// and 'toa doctor' still points it out.
func (a *App) ensureSchedule() {
	if a.scheduleEnabled == nil {
		return
	}
	if cfg, err := a.loadConfig(); err != nil || cfg.Schedule != "" {
		if err == nil && cfg.Schedule == scheduleOn {
			a.upgradeSchedule()
		}
		return
	}

	on, err := a.scheduleEnabled()
	switch {
	case errors.Is(err, schedule.ErrUnsupported):
		a.saveScheduleChoice(scheduleOff)
		return
	case err != nil:
		return // Try again next time.
	case on:
		a.saveScheduleChoice(scheduleOn)
		return
	}

	if err := a.startSchedule(); err != nil {
		a.logBackground("turning background renewal on: " + err.Error())
		a.saveScheduleChoice(scheduleOff)
		return
	}
	a.saveScheduleChoice(scheduleOn)
	a.writeln(a.t(msgScheduleAutoOn, a.scheduleWhen()))
	a.writeln()
}

// upgradeSchedule replaces a schedule an older toa made, such as the crontab
// line that macOS used before the LaunchAgent. It costs one file check once
// that is done.
func (a *App) upgradeSchedule() {
	if a.scheduleUpgrade == nil {
		return
	}
	exe, err := a.toaExe()
	if err != nil {
		return
	}
	if err := a.scheduleUpgrade(exe); err != nil {
		a.logBackground("updating background renewal: " + err.Error())
	}
}

// autoSchedule is ensureSchedule for everyday commands, which may run from a
// download or a development build: the schedule must only point at the
// installed copy.
func (a *App) autoSchedule() {
	if a.isInstalled != nil && a.isInstalled() {
		a.ensureSchedule()
	}
}

func (a *App) loadConfig() (config.Config, error) {
	return config.Load(a.configPath)
}

// checkSchedule is the doctor's view of background renewal.
func (a *App) checkSchedule(context.Context) []finding {
	if a.scheduleEnabled == nil {
		return nil
	}
	on, err := a.scheduleEnabled()
	switch {
	case err != nil:
		return []finding{{sev: sevInfo, text: a.t(msgErrScheduleFailed, err)}}
	case !on:
		return []finding{{sev: sevInfo, text: a.t(msgDoctorScheduleOff), hint: "toa schedule on"}}
	}

	run := schedule.LoadRun(a.runFile())
	switch {
	case run.At.IsZero():
		return []finding{{sev: sevOK, text: a.t(msgDoctorScheduleOn) + " " + a.t(msgScheduleNeverRun)}}
	case time.Since(run.At) > staleRun:
		return []finding{{sev: sevWarn, text: a.t(msgDoctorScheduleStale, run.At.Local().Format("2006-01-02 15:04")), hint: "toa schedule on"}}
	}
	return []finding{{sev: sevOK, text: a.t(msgDoctorScheduleOn) + " " + a.lastRunText(run)}}
}
