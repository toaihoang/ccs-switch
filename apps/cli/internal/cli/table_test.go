package cli

import (
	"strings"
	"testing"
)

func TestTableIsOneLinePerAccount(t *testing.T) {
	a, out := newTestApp(t, "")
	loginIndividual(t, a, "uuid-w", "dev@company.example")
	mustRun(t, a, "add")
	mustRun(t, a, "rename", "dev@company.example", "dev")
	mustRun(t, a, "label", "dev", "R1 Concepts")
	login(t, a, "uuid-m", "me@example.com", "refM")
	mustRun(t, a, "add")
	if err := a.store.MarkRevoked("dev"); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	mustRun(t, a, "ls")
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	// Header, two accounts, a blank line and one note.
	if len(lines) != 5 {
		t.Fatalf("got %d lines, want 5:\n%s", len(lines), out)
	}
	for _, want := range []string{"Name", "Email", "Label", "5h", "Week"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("header %q is missing %q", lines[0], want)
		}
	}
	if !strings.Contains(lines[1], "dev") || !strings.Contains(lines[1], "dev@company.example") || !strings.Contains(lines[1], "R1 Concepts") {
		t.Errorf("dev row = %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "●") || strings.Count(lines[2], "me@example.com") != 1 {
		t.Errorf("active row should be marked and not repeat the email: %q", lines[2])
	}
	if strings.Contains(out.String(), "Individual plan") || strings.Contains(out.String(), "╭") {
		t.Errorf("table shows card details:\n%s", out)
	}
	if !strings.Contains(lines[4], "dev: login expired, run 'toa login dev@company.example'") {
		t.Errorf("note = %q", lines[4])
	}

	if err := a.Run(t.Context(), []string{"ls", "-x"}); err == nil {
		t.Error("'toa ls -x' was accepted")
	}
}

func TestMenuNumbersTheTable(t *testing.T) {
	a, out := newTestApp(t, "\n")
	twoAccounts(t, a)
	out.Reset()
	mustRun(t, a)
	if !strings.Contains(out.String(), "#") || !strings.Contains(out.String(), "1  alice@example.com") {
		t.Errorf("menu table is not numbered:\n%s", out)
	}
}
