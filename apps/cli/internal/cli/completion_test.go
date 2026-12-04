package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestListJSON(t *testing.T) {
	a, out := newTestApp(t, "")
	mustRun(t, a, "ls", "--json")
	if strings.TrimSpace(out.String()) != `{
  "accounts": []
}` {
		t.Errorf("no accounts: %s", out)
	}

	twoAccounts(t, a) // bob is active.
	if err := a.store.SetLabel("alice@example.com", "Work"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.MarkRevoked("alice@example.com"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	mustRun(t, a, "ls", "--json")

	var got jsonAccounts
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(got.Accounts) != 2 {
		t.Fatalf("accounts = %+v", got.Accounts)
	}
	alice, bob := got.Accounts[0], got.Accounts[1]
	if alice.Name != "alice@example.com" || alice.Email != "alice@example.com" || alice.Label != "Work" ||
		alice.Active || !alice.NeedsSignIn {
		t.Errorf("alice = %+v", alice)
	}
	if !bob.Active || bob.NeedsSignIn {
		t.Errorf("bob = %+v", bob)
	}
	for _, secret := range []string{"refA", "refB", "accessToken", "refreshToken"} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("JSON output holds %q:\n%s", secret, out)
		}
	}
}

func complete(t *testing.T, a *App, words ...string) []string {
	t.Helper()
	out := a.out.(interface {
		Reset()
		String() string
	})
	out.Reset()
	mustRun(t, a, append([]string{completeArg}, words...)...)
	return strings.Fields(out.String())
}

func TestCompletion(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)

	tests := []struct {
		words []string // The word being typed, behind "_", then the words before it.
		want  []string
	}{
		{[]string{"_sch"}, []string{"schedule"}},
		{[]string{"_al"}, []string{"alice@example.com"}}, // 'toa <name>' switches.
		{[]string{"_--v"}, []string{"--version"}},
		{[]string{"_", "use"}, []string{"alice@example.com", "bob@example.com"}},
		{[]string{"_B", "rm"}, []string{"bob@example.com"}},
		{[]string{"_", "tray"}, []string{"on", "off"}},
		{[]string{"_v", "lang"}, []string{"vi"}},
		{[]string{"_--j", "ls"}, []string{"--json"}},
		{[]string{"_", "help"}, nil}, // Checked below: every command.
		{[]string{"_p", "completion"}, []string{"powershell"}},
		{[]string{"_", "login"}, []string{"alice@example.com", "bob@example.com"}},
		{[]string{"_--", "run", "alice@example.com"}, []string{"--help", "--"}},
		{[]string{"_", "run", "alice@example.com", "--"}, nil},
		{[]string{"_", "rename", "alice@example.com"}, nil}, // A new name: anything.
		{[]string{"_", "alice@example.com"}, nil},
		{[]string{"no underscore"}, nil},
	}
	for _, tt := range tests {
		got := complete(t, a, tt.words...)
		if tt.words[0] == "_" && len(tt.words) == 2 && tt.words[1] == "help" {
			if !slices.Contains(got, "use") || !slices.Contains(got, "completion") {
				t.Errorf("help completions = %q", got)
			}
			continue
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("complete %q = %q, want %q", tt.words, got, tt.want)
		}
	}
}

func TestCompletionScripts(t *testing.T) {
	a, out := newTestApp(t, "")
	for shell, want := range map[string]string{
		"powershell": "Register-ArgumentCompleter", "bash": "complete -o default -F _toa toa", "zsh": "compdef _toa toa",
	} {
		out.Reset()
		mustRun(t, a, "completion", shell)
		if !strings.Contains(out.String(), want) || !strings.Contains(out.String(), "toa __complete") {
			t.Errorf("%s script:\n%s", shell, out)
		}
	}
	if err := a.Run(t.Context(), []string{"completion", "fish"}); err == nil || !strings.Contains(err.Error(), "fish") {
		t.Errorf("unknown shell: err = %v", err)
	}
}
