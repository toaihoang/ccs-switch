package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"toa/internal/notify"
	"toa/internal/schedule"
)

// fakeScheduler stands in for Task Scheduler, launchd or cron.
type fakeScheduler struct {
	on       bool
	exe      string
	err      error
	upgrades []string // The exe of each Upgrade call.
	old      bool     // Runs come from a schedule an older toa left behind.
}

func useFakeScheduler(a *App) *fakeScheduler {
	s := &fakeScheduler{}
	if a.installedExe == nil {
		a.installedExe = func() string { return "" } // Schedules the running test binary.
	}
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
	a.scheduleUpgrade = func(exe string) error {
		s.upgrades = append(s.upgrades, exe)
		return nil
	}
	a.oldSchedule = func() bool { return s.old }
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

func TestInstallTurnsBackgroundRenewalOnWithoutAsking(t *testing.T) {
	a, out := newTestApp(t, "n\n") // The only question left is the status line.
	stubInstall(a)
	a.installedExe = func() string { return "" }
	s := useFakeScheduler(a)

	mustRun(t, a, "install")
	if !s.on {
		t.Errorf("background renewal not turned on:\n%s", out)
	}
	if !strings.Contains(out.String(), "Turn it off with 'toa schedule off'") {
		t.Errorf("setup does not say how to turn it off:\n%s", out)
	}

	out.Reset()
	mustRun(t, a, "install")
	if strings.Contains(out.String(), "Background renewal is on") {
		t.Errorf("announced again:\n%s", out)
	}
}

func TestEverydayCommandsTurnBackgroundRenewalOnOnce(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	s := useFakeScheduler(a)

	// A download or a development build never schedules itself.
	mustRun(t, a, "ls")
	if s.on {
		t.Fatal("scheduled a copy of toa that is not installed")
	}

	a.isInstalled = func() bool { return true }
	out.Reset()
	mustRun(t, a, "ls")
	if !s.on || !strings.Contains(out.String(), "Background renewal is on") {
		t.Fatalf("ls did not turn background renewal on (on=%v):\n%s", s.on, out)
	}

	// Removed behind toa's back: not forced on again on every run.
	s.on = false
	mustRun(t, a, "ls")
	if s.on {
		t.Error("turned on again although it was done once already")
	}
}

func TestEverydayCommandsUpgradeAnOlderSchedule(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	s := useFakeScheduler(a)
	a.isInstalled = func() bool { return true }
	mustRun(t, a, "ls") // Turns it on and records that in config.json.
	s.upgrades = nil

	mustRun(t, a, "ls")
	if len(s.upgrades) != 1 || s.upgrades[0] != s.exe {
		t.Errorf("upgrades = %q, want one for %q", s.upgrades, s.exe)
	}

	mustRun(t, a, "schedule", "off")
	s.upgrades = nil
	mustRun(t, a, "ls")
	if len(s.upgrades) != 0 {
		t.Errorf("upgraded a schedule the user turned off: %q", s.upgrades)
	}
}

func TestBackgroundRefreshFromAnOldScheduleDoesNothing(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)
	s := useFakeScheduler(a)
	s.old = true

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if f.count("refA") != 0 {
		t.Error("a run from an old crontab line renewed a login")
	}
	if run := schedule.LoadRun(a.runFile()); !run.At.IsZero() {
		t.Errorf("a run from an old crontab line was recorded: %+v", run)
	}
}

func TestScheduleOffIsRespected(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	s := useFakeScheduler(a)
	a.isInstalled = func() bool { return true }
	s.on = true

	mustRun(t, a, "schedule", "off")
	mustRun(t, a, "ls")
	mustRun(t, a, "use", "alice@example.com")
	if s.on {
		t.Error("background renewal came back after 'toa schedule off'")
	}
}

func TestRefusedScheduleIsNotRetriedEveryRun(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	s := useFakeScheduler(a)
	a.isInstalled = func() bool { return true }
	calls := 0
	a.scheduleEnable = func(string) error {
		calls++
		return errors.New("disabled by policy")
	}

	mustRun(t, a, "ls")
	mustRun(t, a, "ls")
	if calls != 1 {
		t.Errorf("tried %d times, want 1", calls)
	}
	if strings.Contains(out.String(), "policy") || s.on {
		t.Errorf("a refused schedule bothered the user:\n%s", out)
	}
}

func TestReinstallTurnsBackgroundRenewalOnAgain(t *testing.T) {
	a, _ := newTestApp(t, "y\n")
	a.uninstall = func() error { return nil }
	s := useFakeScheduler(a)
	a.isInstalled = func() bool { return true }
	mustRun(t, a, "schedule", "on")

	mustRun(t, a, "uninstall")
	if cfg, _ := a.loadConfig(); cfg.Schedule != "" {
		t.Errorf("schedule choice after uninstall = %q, want it forgotten", cfg.Schedule)
	}
	mustRun(t, a, "ls")
	if !s.on {
		t.Error("background renewal not back after reinstalling")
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

// recordNotes collects the notifications the app shows.
func recordNotes(a *App) *[]string {
	var notes []string
	a.notify = func(n notify.Note) error {
		notes = append(notes, n.Title+": "+n.Body)
		return nil
	}
	return &notes
}

func TestBackgroundRefreshNotifiesARefusalOnce(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	f := useFakeRefresher(a)
	f.revoked["refA"] = true
	notes := recordNotes(a)

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	want := "Sign in again: The login of alice@example.com can no longer be renewed. Run: toa login alice@example.com"
	if len(*notes) != 1 || (*notes)[0] != want {
		t.Fatalf("notifications = %q, want [%q]", *notes, want)
	}

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if len(*notes) != 1 {
		t.Errorf("the refusal was notified again: %q", *notes)
	}
	if run := schedule.LoadRun(a.runFile()); len(run.Revoked) != 1 || run.Revoked[0] != "alice@example.com" {
		t.Errorf("a later run forgot the refused login: %+v", run)
	}
}

func TestBackgroundRefreshNotifiesSeveralRefusalsTogether(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	login(t, a, "uuid-c", "carol@example.com", "refC")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "use", "bob@example.com")
	f := useFakeRefresher(a)
	f.revoked["refA"], f.revoked["refC"] = true, true
	notes := recordNotes(a)

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if len(*notes) != 1 || !strings.Contains((*notes)[0], "2 logins can no longer be renewed") {
		t.Errorf("notifications = %q", *notes)
	}
}

func TestNotificationsCanBeTurnedOff(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	useFakeRefresher(a).revoked["refA"] = true
	notes := recordNotes(a)
	a.getenv = func(k string) string {
		if k == noNotifyEnv {
			return "1"
		}
		return ""
	}

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if len(*notes) != 0 {
		t.Errorf("notified although %s is set: %q", noNotifyEnv, *notes)
	}
}

func TestUninstallForgetsTheNotificationName(t *testing.T) {
	a, _ := newTestApp(t, "y\n")
	a.uninstall = func() error { return nil }
	forgot := false
	a.forgetNotify = func() error {
		forgot = true
		return nil
	}

	mustRun(t, a, "uninstall")
	if !forgot {
		t.Error("uninstall left the notification name registered")
	}
}
