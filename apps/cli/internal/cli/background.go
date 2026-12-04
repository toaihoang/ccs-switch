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

	"toa/internal/schedule"
)

const (
	backgroundTimeout = 2 * time.Minute
	// staleRun is how old the last background run may be before doctor warns.
	staleRun = 3 * 24 * time.Hour
	maxLog   = 64 << 10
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
	exe, err := a.toaExe()
	if err != nil {
		return err
	}
	if err := a.scheduleEnable(exe); err != nil {
		return a.scheduleError(err)
	}
	a.writeln(a.t(msgScheduleOn, a.scheduleWhen()))
	return nil
}

func (a *App) disableSchedule() error {
	on, err := a.scheduleEnabled()
	if err != nil {
		return a.scheduleError(err)
	}
	if !on {
		a.writeln(a.t(msgScheduleAlreadyOff))
		return nil
	}
	if err := a.scheduleDisable(); err != nil {
		return a.scheduleError(err)
	}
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
	if runtime.GOOS == "windows" {
		return a.t(msgScheduleWhenWindows)
	}
	return a.t(msgScheduleWhenCron)
}

// runBackgroundRefresh is what the scheduler runs. Nobody reads its output, so
// it records the outcome for 'toa schedule' and 'toa doctor' instead, and it
// does not fail: a failure would only fill the scheduler's history.
func (a *App) runBackgroundRefresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, backgroundTimeout)
	defer cancel()

	run := schedule.Run{At: time.Now()}
	if a.refreshToken != nil {
		a.captureLive()
		for _, r := range a.refreshProfiles(ctx, "", false) {
			switch r.outcome {
			case refreshDone:
				run.Renewed = append(run.Renewed, r.name)
			case refreshRevoked:
				run.Revoked = append(run.Revoked, r.name)
			case refreshFailed:
				run.Failed = append(run.Failed, r.name)
				a.logBackground(fmt.Sprintf("%s: %v", r.name, r.err))
			case refreshNotNeeded, refreshActive, refreshBusy:
			}
		}
	}

	_ = schedule.SaveRun(a.runFile(), run)
	a.logBackground(fmt.Sprintf("renewed %d, refused %d, failed %d", len(run.Renewed), len(run.Revoked), len(run.Failed)))
	return nil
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

// offerSchedule asks once, at the end of setup, whether to renew logins in
// the background. Enter means yes; it stays quiet when already on.
func (a *App) offerSchedule() {
	if a.scheduleEnabled == nil {
		return
	}
	if on, err := a.scheduleEnabled(); err != nil || on {
		return
	}
	if a.confirmDefaultYes(a.t(msgSchedulePrompt)) {
		if err := a.enableSchedule(); err != nil {
			a.writeln(a.formatError(err))
		}
	}
	a.writeln()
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
