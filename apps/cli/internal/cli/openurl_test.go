package cli

import (
	"context"
	"strings"
	"testing"

	"toa/internal/notify"
	"toa/internal/schedule"
)

// recordNoteLinks collects the notifications with their links.
func recordNoteLinks(a *App) *[]notify.Note {
	var notes []notify.Note
	a.notify = func(n notify.Note) error {
		notes = append(notes, n)
		return nil
	}
	a.notifyClicks = true
	return &notes
}

func TestClickableNotificationLinksToTheLogin(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	useFakeRefresher(a).revoked["refA"] = true
	notes := recordNoteLinks(a)

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if len(*notes) != 1 {
		t.Fatalf("notifications = %+v", *notes)
	}
	n := (*notes)[0]
	if n.Link != "toaswitch://login/alice@example.com" || n.Button != "Sign in again" {
		t.Errorf("link %q, button %q", n.Link, n.Button)
	}
	if !strings.Contains(n.Body, "Click to sign in again") || strings.Contains(n.Body, "toa login") {
		t.Errorf("body of a clickable notification: %q", n.Body)
	}
}

func TestClickableNotificationForSeveralOpensToa(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	login(t, a, "uuid-c", "carol@example.com", "refC")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "use", "bob@example.com")
	f := useFakeRefresher(a)
	f.revoked["refA"], f.revoked["refC"] = true, true
	notes := recordNoteLinks(a)

	mustRun(t, a, "refresh", schedule.BackgroundFlag)
	if len(*notes) != 1 || (*notes)[0].Link != "toaswitch://open" {
		t.Errorf("notifications = %+v", *notes)
	}
}

func TestLoginLinkSignsInAgainAndSwitchesBack(t *testing.T) {
	a, out := newTestApp(t, "\n") // Enter confirms.
	twoAccounts(t, a)             // bob is active.
	var asked []string
	a.login = func(_ context.Context, email string) error {
		asked = append(asked, email)
		login(t, a, "uuid-a", "alice@example.com", "refA2")
		return nil
	}

	mustRun(t, a, notify.OpenURLFlag, "toaswitch://login/alice@example.com/")
	if len(asked) != 1 || asked[0] != "alice@example.com" {
		t.Fatalf("login asked for %q", asked)
	}
	if got := liveEmail(t, a); got != "bob@example.com" {
		t.Errorf("active account after the click = %s, want bob back", got)
	}
	if !strings.Contains(savedCreds(t, a, "alice@example.com"), "refA2") {
		t.Error("the new login of alice was not saved")
	}
	if !strings.Contains(out.String(), "Sign in again to alice@example.com?") {
		t.Errorf("not asked before signing in:\n%s", out)
	}
}

func TestLoginLinkCanBeDeclined(t *testing.T) {
	a, _ := newTestApp(t, "n\n")
	twoAccounts(t, a)
	mustRun(t, a, notify.OpenURLFlag, "toaswitch://login/alice@example.com")
	// newTestApp fails the test if login runs.
}

func TestLinksToaDidNotMakeAreRefused(t *testing.T) {
	for _, args := range [][]string{
		{"toaswitch://login/mallory@example.com"},        // Not a saved profile.
		{"toaswitch://login/../alice@example.com"},       // Not a profile name.
		{"toaswitch://delete/alice@example.com"},         // Not an action toa links to.
		{"https://login/alice@example.com"},              // Not toa's scheme.
		{"toaswitch://login/alice@example.com", "extra"}, // Extra arguments.
		{},
	} {
		a, _ := newTestApp(t, "\n")
		twoAccounts(t, a)
		if err := a.Run(t.Context(), append([]string{notify.OpenURLFlag}, args...)); err == nil ||
			!strings.Contains(err.Error(), "not a link toa made") {
			t.Errorf("%q: err = %v", args, err)
		}
	}
}

func TestOpenLinkShowsTheMenu(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	mustRun(t, a, notify.OpenURLFlag, "toaswitch://open")
	if !strings.Contains(out.String(), "alice@example.com") {
		t.Errorf("the menu was not shown:\n%s", out)
	}
}
