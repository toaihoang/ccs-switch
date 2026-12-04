package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"toa/internal/schedule"
)

// fakeScheduler stands in for Task Scheduler or cron.
type fakeScheduler struct {
	on  bool
	exe string
	err error
}

func useFakeScheduler(a *App) *fakeScheduler {
	s := &fakeScheduler{}
	a.scheduleEnable = func(exe string) error {
		if s.err != nil {
			return s.err
		}
		s.on, s.exe = true, exe
		return nil
	}
	a.scheduleDisable = func() error {
		if s.err != nil {
			return s.err
		}
		s.on = false
		return nil
	}
	a.scheduleEnabled = func() (bool, error) { return s.on, s.err }
	return s
}

func TestScheduleOnOff(t *testing.T) {
	a, out := newTestApp(t, "")
	s := useFakeScheduler(a)
	exe := filepath.Join(t.TempDir(), "toa.exe")
	if err := os.WriteFile(exe, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	a.installedExe = func() string { return exe }

	mustRun(t, a, "schedule")
	if !strings.Contains(out.String(), "Background renewal is off") {
		t.Errorf("status of a missing schedule:\n%s", out)
	}

	out.Reset()
	mustRun(t, a, "schedule", "on")
	if !s.on || s.exe != exe {
		t.Errorf("schedule on: on=%v exe=%q, want the installed copy %q", s.on, s.exe, exe)
	}
	if !strings.Contains(out.String(), "Background renewal is on") {
		t.Errorf("schedule on says:\n%s", out)
	}

	out.Reset()
	mustRun(t, a, "schedule")
	for _, want := range []string{"Background renewal is on", "It has not run yet."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status is missing %q:\n%s", want, out)
		}
	}

	out.Reset()
	mustRun(t, a, "schedule", "off")
	if s.on {
		t.Error("schedule off left the schedule in place")
	}
	out.Reset()
	mustRun(t, a, "schedule", "off")
	if !strings.Contains(out.String(), "already off") {
		t.Errorf("second schedule off says:\n%s", out)
	}

	if err := a.Run(t.Context(), []string{"schedule", "maybe"}); err == nil {
		t.Error("schedule accepted an unknown argument")
	}

	s.err = errors.New("access denied")
	if err := a.Run(t.Context(), []string{"schedule", "on"}); err == nil || !strings.Contains(err.Error(), "access denied") {
		t.Errorf("schedule on with a failing scheduler: %v", err)
	}
}

func TestBackgroundRefreshRecordsTheRun(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	login(t, a, "uuid-c", "carol@example.com", "refC")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "use", "bob@example.com")
	f := useFakeRefresher(a)
	f.revoked["refC"] = true

	out.Reset()
	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if out.Len() != 0 {
		t.Errorf("the background run printed output nobody reads:\n%s", out)
	}
	if f.count("refA") != 1 || f.count("refB") != 0 {
		t.Errorf("renewals: alice %d, bob %d; want 1 and 0", f.count("refA"), f.count("refB"))
	}

	run := schedule.LoadRun(a.runFile())
	if run.At.IsZero() || len(run.Renewed) != 1 || run.Renewed[0] != "alice@example.com" {
		t.Errorf("recorded run = %+v", run)
	}
	if len(run.Revoked) != 1 || run.Revoked[0] != "carol@example.com" {
		t.Errorf("revoked = %v, want carol", run.Revoked)
	}
	if log, err := os.ReadFile(filepath.Join(a.store.Root(), "renew.log")); err != nil || !strings.Contains(string(log), "renewed 1") {
		t.Errorf("renew.log = %q, %v", log, err)
	}

	s := useFakeScheduler(a)
	s.on = true
	out.Reset()
	mustRun(t, a, "schedule")
	for _, want := range []string{": 1 renewed.", "Need signing in again: carol@example.com."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status is missing %q:\n%s", want, out)
		}
	}
}

func TestInstallOffersBackgroundRenewal(t *testing.T) {
	a, out := newTestApp(t, "n\n\n") // No status line, Enter accepts the schedule.
	stubInstall(a)
	a.installedExe = func() string { return "" }
	s := useFakeScheduler(a)

	mustRun(t, a, "install")
	if !s.on {
		t.Errorf("background renewal not turned on:\n%s", out)
	}

	// Once on, setup does not ask again.
	out.Reset()
	mustRun(t, a, "install")
	if strings.Contains(out.String(), "in the background") {
		t.Errorf("asked again although it is on:\n%s", out)
	}
}

func TestUninstallRemovesTheSchedule(t *testing.T) {
	a, _ := newTestApp(t, "y\n")
	a.uninstall = func() error { return nil }
	s := useFakeScheduler(a)
	s.on = true

	mustRun(t, a, "uninstall")
	if s.on {
		t.Error("uninstall left a schedule that would run a deleted program")
	}
}

func TestDoctorChecksTheSchedule(t *testing.T) {
	a, out := newTestApp(t, "")
	fakeReleases(a, "")
	a.installedExe = func() string { return "" }
	a.toaOnPath = func() []string { return nil }
	s := useFakeScheduler(a)

	_ = a.Run(t.Context(), []string{"doctor"})
	if !strings.Contains(out.String(), "toa schedule on") {
		t.Errorf("doctor does not suggest turning background renewal on:\n%s", out)
	}

	s.on = true
	if err := schedule.SaveRun(a.runFile(), schedule.Run{At: time.Now().Add(-5 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	_ = a.Run(t.Context(), []string{"doctor"})
	if !strings.Contains(out.String(), "has not run since") {
		t.Errorf("doctor does not flag a stale schedule:\n%s", out)
	}

	if err := schedule.SaveRun(a.runFile(), schedule.Run{At: time.Now(), Renewed: []string{"x"}}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	_ = a.Run(t.Context(), []string{"doctor"})
	if !strings.Contains(out.String(), "Background renewal is on. Last run") {
		t.Errorf("doctor does not report a healthy schedule:\n%s", out)
	}
}

func TestScheduleExplainsAnAdministratorTask(t *testing.T) {
	a, _ := newTestApp(t, "")
	s := useFakeScheduler(a)
	s.on = true
	s.err = schedule.ErrAccessDenied

	err := a.Run(t.Context(), []string{"schedule", "off"})
	if err == nil || !strings.Contains(err.Error(), "Run as administrator") {
		t.Errorf("schedule off on an administrator task: %v", err)
	}
}
