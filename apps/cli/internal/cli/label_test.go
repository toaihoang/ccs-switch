package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"toa/internal/claude"
)

// loginIndividual logs in an account on an individual Max plan, which Claude
// reports the same way whether a company or a person pays for it.
func loginIndividual(t *testing.T, a *App, uuid, email string) {
	t.Helper()
	sess := claude.Session{
		Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"ref-` + uuid + `"}}`),
		Account: json.RawMessage(fmt.Sprintf(`{"accountUuid":%q,"emailAddress":%q,`+
			`"organizationType":"claude_max","organizationName":"%s's Organization"}`, uuid, email, email)),
	}
	if err := claude.WriteSession(a.paths, sess); err != nil {
		t.Fatal(err)
	}
}

func TestLabelShowsOnCardsAndStatusLine(t *testing.T) {
	a, out := newTestApp(t, "")
	noColor(a)
	a.statusInput = func() []byte { return nil }
	loginIndividual(t, a, "uuid-w", "dev@company.example")
	mustRun(t, a, "add")

	out.Reset()
	mustRun(t, a, "ls", "-l")
	if !strings.Contains(out.String(), "Individual plan") {
		t.Errorf("unlabeled individual plan:\n%s", out)
	}

	// Words after the name form the label; no quotes needed.
	mustRun(t, a, "label", "dev", "R1", "Concepts", "-", "Work")
	if got := a.store.Label("dev@company.example"); got != "R1 Concepts - Work" {
		t.Fatalf("label = %q", got)
	}

	out.Reset()
	mustRun(t, a, "ls", "-l")
	if !strings.Contains(out.String(), "R1 Concepts - Work") || strings.Contains(out.String(), "Individual plan") {
		t.Errorf("card should show the label instead of the plan kind:\n%s", out)
	}

	out.Reset()
	mustRun(t, a, "statusline")
	if !strings.Contains(out.String(), "● dev@company.example (R1 Concepts - Work)") {
		t.Errorf("status line = %q", out)
	}

	out.Reset()
	mustRun(t, a, "label", "dev")
	if !strings.Contains(out.String(), "R1 Concepts - Work") {
		t.Errorf("label not shown: %q", out)
	}

	mustRun(t, a, "label", "dev", "--clear")
	if got := a.store.Label("dev@company.example"); got != "" {
		t.Errorf("label after --clear = %q", got)
	}
}

func TestLabelSurvivesTokenUpdates(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	mustRun(t, a, "label", "bob", "Work")

	login(t, a, "uuid-b", "bob@example.com", "refB2") // Claude Code renews bob's token.
	mustRun(t, a, "alice")                            // Saves bob's new token to his profile.
	if got := a.store.Label("bob@example.com"); got != "Work" {
		t.Errorf("label after a token update = %q, want Work", got)
	}
}

func TestLabelRejectsControlCharacters(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	for _, bad := range []string{"\x1b[31mred", "bell\x07", strings.Repeat("x", maxLabelRunes+1)} {
		if err := a.Run(t.Context(), []string{"label", "bob", bad}); err == nil {
			t.Errorf("label %q was accepted", bad)
		}
	}
}

func TestLabelCollapsesWhitespace(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	mustRun(t, a, "label", "bob", "  two"+"\n"+"lines  ")
	if got := a.store.Label("bob@example.com"); got != "two lines" {
		t.Errorf("label = %q, want %q", got, "two lines")
	}
}

func TestRename(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	mustRun(t, a, "label", "bob", "Work")
	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}

	mustRun(t, a, "rename", "bob", "work")
	if !strings.Contains(out.String(), "'toa work'") {
		t.Errorf("output does not say how to use the new name:\n%s", out)
	}
	if got := a.store.Label("work"); got != "Work" {
		t.Errorf("label not kept: %q", got)
	}
	if name, ok := a.store.FindByUUID("uuid-b"); !ok || name != "work" {
		t.Errorf("active account found as %q, %v; want work", name, ok)
	}

	mustRun(t, a, "mv", "alice", "Me")
	if !a.store.IsRevoked("Me") {
		t.Error("revoked mark not kept")
	}

	// A change of letter case only works on file systems that ignore case too.
	mustRun(t, a, "rename", "Me", "me")
	if _, err := a.store.Load("me"); err != nil {
		t.Errorf("case-only rename: %v", err)
	}

	// Switching by the new name still works.
	mustRun(t, a, "me")
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Errorf("live account = %s, want alice@example.com", got)
	}

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"rename", "me", "work"}, `A profile named "work" already exists`},
		{[]string{"rename", "me", "ls"}, "is a toa command"},
		{[]string{"rename", "nobody", "x"}, "No such profile"},
		{[]string{"rename", "me"}, "Wrong number of arguments; usage: toa rename <name> <new name>"},
	} {
		err := a.Run(t.Context(), tt.args)
		if err == nil || !strings.Contains(a.formatError(err), tt.want) {
			t.Errorf("toa %s: err = %v, want %q", strings.Join(tt.args, " "), err, tt.want)
		}
	}
}

func TestLabelNeedsAName(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	err := a.Run(t.Context(), []string{"label"})
	if err == nil || !strings.Contains(err.Error(), "usage: toa label <name> [label]") {
		t.Errorf("toa label without a name: err = %v", err)
	}
}
