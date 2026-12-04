package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"toa/internal/claude"
	"toa/internal/profile"
)

// cacheUsage stores a limit snapshot for uuid the way Claude Code does.
func cacheUsage(t *testing.T, a *App, uuid string, session, weekly float64, resets time.Time) {
	t.Helper()
	data, err := os.ReadFile(a.paths.Config)
	if err != nil {
		t.Fatal(err)
	}
	cfg := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	cfg["cachedUsageUtilization"] = json.RawMessage(fmt.Sprintf(
		`{"fetchedAtMs":%d,"accountUuid":%q,"utilization":{`+
			`"five_hour":{"utilization":%g,"resets_at":%q},`+
			`"seven_day":{"utilization":%g,"resets_at":%q}}}`,
		time.Now().UnixMilli(), uuid, session, resets.Format(time.RFC3339Nano), weekly, resets.Format(time.RFC3339Nano)))
	data, err = json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.paths.Config, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func usageOf(t *testing.T, a *App, name string) claude.Usage {
	t.Helper()
	sess, err := a.store.Load(name)
	if err != nil {
		t.Fatal(err)
	}
	return sess.UsageInfo()
}

func TestUsageIsKeptPerAccount(t *testing.T) {
	a, out := newTestApp(t, "")
	resets := time.Now().Add(3 * time.Hour)

	login(t, a, "uuid-a", "alice@example.com", "refA")
	cacheUsage(t, a, "uuid-a", 28, 9, resets)
	mustRun(t, a, "add")

	// Claude Code has not refreshed its cache yet, so it still describes alice.
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")
	if usageOf(t, a, "bob@example.com").Known() {
		t.Fatal("bob got alice's cached limits")
	}

	cacheUsage(t, a, "uuid-b", 0, 61, resets)
	out.Reset()
	mustRun(t, a, "ls", "-l")

	if got := usageOf(t, a, "bob@example.com").Weekly.Percent; got != 61 {
		t.Errorf("bob weekly = %v, want 61 captured by ls", got)
	}
	if got := usageOf(t, a, "alice@example.com").Session.Percent; got != 28 {
		t.Errorf("alice session = %v, want 28 kept from her last use", got)
	}
	for _, want := range []string{"███░░░░░░░   28%", "██████░░░░   61%", "resets in 3h 0m"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("ls output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestLimitBar(t *testing.T) {
	a, _ := newTestApp(t, "")
	now := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		limit *claude.Limit
		want  string
	}{
		{"not started", nil, "░░░░░░░░░░    0%"},
		{"any use shows", &claude.Limit{Percent: 1, ResetsAt: now.Add(time.Hour)}, "█░░░░░░░░░    1%  resets in 1h 0m"},
		{"soon", &claude.Limit{Percent: 28, ResetsAt: now.Add(2*time.Hour + 15*time.Minute)}, "███░░░░░░░   28%  resets in 2h 15m"},
		{"minutes", &claude.Limit{Percent: 85, ResetsAt: now.Add(40 * time.Minute)}, "█████████░   85%  resets in 40m"},
		{"full", &claude.Limit{Percent: 100, ResetsAt: now.Add(48 * time.Hour)}, "██████████  100%  resets Sat Nov 7"},
		{"reset passed", &claude.Limit{Percent: 90, ResetsAt: now.Add(-time.Minute)}, "░░░░░░░░░░    0%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := a.limitBar(tt.limit, now).plain; !strings.HasPrefix(got, tt.want) {
				t.Errorf("limitBar() = %q, want prefix %q", got, tt.want)
			}
		})
	}
}

func TestCardLinesHaveEqualWidth(t *testing.T) {
	a, out := newTestApp(t, "")
	now := time.Now()
	p := profile.Profile{
		Name: "work",
		Account: claude.Account{
			UUID: "uuid-a", Email: "alice@company.example", DisplayName: "Alice Nguyen",
			OrgName: "Acme Corp", OrgRole: "admin", OrgType: "claude_team",
		},
		Token: claude.Token{RateLimitTier: "default_claude_max_20x", RefreshExpires: now.AddDate(0, 0, 29)},
		Usage: claude.Usage{
			FetchedAt: now.Add(-5 * time.Minute),
			Session:   &claude.Limit{Percent: 28, ResetsAt: now.Add(2 * time.Hour)},
			Weekly:    &claude.Limit{Percent: 9, ResetsAt: now.Add(100 * time.Hour)},
		},
	}
	c := a.buildCard(&p, 2, true, now)
	a.drawCard(&c, c.width())

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	for _, want := range []string{"╭─ 2  ● work ", " Max 20x ─╮", "Alice Nguyen · alice@company.example", "Acme Corp · Admin", " updated 5 min ago ─╯"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("card is missing %q:\n%s", want, out.String())
		}
	}
	for _, line := range lines {
		if runes(line) != runes(lines[0]) {
			t.Errorf("line %q is %d wide, want %d:\n%s", line, runes(line), runes(lines[0]), out.String())
		}
	}
}

func TestPlanOf(t *testing.T) {
	tests := []struct {
		p    profile.Profile
		want string
	}{
		{profile.Profile{Account: claude.Account{Plan: "ultra"}}, "Ultra"},
		{profile.Profile{Token: claude.Token{Subscription: "max", RateLimitTier: "default_claude_max_5x"}}, "Max 5x"},
		{profile.Profile{Token: claude.Token{Subscription: "pro", RateLimitTier: "default_claude_ai"}}, "Pro"},
	}
	for _, tt := range tests {
		if got := planOf(&tt.p); got != tt.want {
			t.Errorf("planOf(%+v) = %q, want %q", tt.p, got, tt.want)
		}
	}
}

func TestCardSkipsEmailRepeatedInTitle(t *testing.T) {
	a, _ := newTestApp(t, "")
	p := profile.Profile{
		Name:    "alice@example.com",
		Account: claude.Account{Email: "alice@example.com", DisplayName: "Alice"},
	}
	if got := a.cardBody(&p, time.Now())[0].plain; got != "Alice" {
		t.Errorf("first card line = %q, want only the display name", got)
	}
}
