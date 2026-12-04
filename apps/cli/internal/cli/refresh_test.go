package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"toa/internal/claude"
)

// fakeRefresher renews a token "X" into "X+" valid for eight hours, or refuses
// the tokens in revoked, and counts the calls per token.
type fakeRefresher struct {
	mu      sync.Mutex
	calls   map[string]int
	revoked map[string]bool
}

func useFakeRefresher(a *App) *fakeRefresher {
	f := &fakeRefresher{calls: map[string]int{}, revoked: map[string]bool{}}
	a.refreshToken = f.refresh
	return f
}

func (f *fakeRefresher) refresh(_ context.Context, creds []byte) ([]byte, error) {
	var c struct {
		ClaudeAiOauth struct {
			RefreshToken string `json:"refreshToken"`
		} `json:"claudeAiOauth"`
	}
	if err := json.Unmarshal(creds, &c); err != nil {
		return nil, err
	}
	tok := c.ClaudeAiOauth.RefreshToken

	f.mu.Lock()
	f.calls[tok]++
	revoked := f.revoked[tok]
	f.mu.Unlock()
	if revoked {
		return nil, claude.ErrRefreshRevoked
	}

	now := time.Now()
	return fmt.Appendf(nil, `{"claudeAiOauth":{"refreshToken":%q,"expiresAt":%d,"refreshTokenExpiresAt":%d}}`,
		tok+"+", now.Add(8*time.Hour).UnixMilli(), now.AddDate(0, 0, 30).UnixMilli()), nil
}

func (f *fakeRefresher) count(tok string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[tok]
}

func savedCreds(t *testing.T, a *App, name string) string {
	t.Helper()
	s, err := a.store.Load(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(s.Credentials)
}

// twoAccounts saves alice and bob, with bob active. Their tokens carry no
// expiry, so both count as about to expire.
func twoAccounts(t *testing.T, a *App) {
	t.Helper()
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")
}

func TestListRenewsInactiveAccountsOnly(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)

	mustRun(t, a, "ls")
	if f.count("refA") != 1 {
		t.Errorf("alice renewed %d times, want 1", f.count("refA"))
	}
	if f.count("refB") != 0 {
		t.Error("the active account was renewed; that would sign Claude Code out")
	}
	if got := savedCreds(t, a, "alice@example.com"); !strings.Contains(got, `"refA+"`) {
		t.Errorf("alice's renewed token was not saved: %s", got)
	}

	// The new token is valid for hours, so a second listing leaves it alone.
	mustRun(t, a, "ls")
	if f.count("refA+") != 0 {
		t.Error("a fresh token was renewed again")
	}
}

func TestUseHandsClaudeCodeARenewedToken(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)

	mustRun(t, a, "use", "alice")
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(live.Credentials, []byte(`"refA+"`)) {
		t.Errorf("Claude Code got %s, want the renewed token", live.Credentials)
	}
	if f.count("refB") != 0 {
		t.Error("the outgoing active account was renewed")
	}
}

func TestRevokedTokenIsMarkedAndNotRetriedByListings(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)
	f.revoked["refA"] = true

	mustRun(t, a, "ls")
	if !a.store.IsRevoked("alice@example.com") {
		t.Fatal("refused token was not marked")
	}
	if !strings.Contains(out.String(), "toa login alice@example.com") {
		t.Errorf("listing does not ask to sign in again:\n%s", out)
	}

	mustRun(t, a, "ls")
	if f.count("refA") != 1 {
		t.Errorf("refused token tried %d times by listings, want 1", f.count("refA"))
	}

	// An explicit 'toa refresh' tries again and reports the failure.
	out.Reset()
	if err := a.Run(t.Context(), []string{"refresh"}); err == nil {
		t.Error("toa refresh succeeded with a refused token, want an error")
	}
	if f.count("refA") != 2 {
		t.Errorf("toa refresh did not retry the refused token")
	}
	if !strings.Contains(out.String(), "bob@example.com: active in Claude Code") {
		t.Errorf("toa refresh does not say it skipped the active account:\n%s", out)
	}
}

func TestRefreshCommandRenewsFreshTokensToo(t *testing.T) {
	a, out := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)

	mustRun(t, a, "refresh", "alice")
	mustRun(t, a, "refresh", "alice")
	if f.count("refA") != 1 || f.count("refA+") != 1 {
		t.Errorf("calls = %v, want one renewal of refA and one of refA+", f.calls)
	}
	if !strings.Contains(out.String(), "alice@example.com: renewed, login valid until") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestRefreshCanBeTurnedOff(t *testing.T) {
	if defaultRefresher(func(string) string { return "1" }) != nil {
		t.Error("TOA_NO_REFRESH=1 did not turn renewal off")
	}
	if defaultRefresher(func(string) string { return "" }) == nil {
		t.Error("renewal is off by default")
	}

	a, _ := newTestApp(t, "") // Tests run with renewal off.
	twoAccounts(t, a)
	if err := a.Run(t.Context(), []string{"refresh"}); err == nil || !strings.Contains(err.Error(), noRefreshEnv) {
		t.Errorf("toa refresh with renewal off: err = %v, want a hint about %s", err, noRefreshEnv)
	}
}

// A renewal by another toa may hold alice's lock while she is switched to:
// 'toa use' waits for it and hands Claude Code the token it saved, not the one
// read before, which that renewal has rotated.
func TestUseWaitsForARenewalByAnotherToa(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a)
	f := useFakeRefresher(a)
	saved := lockRetry
	lockRetry = 5 * time.Millisecond
	t.Cleanup(func() { lockRetry = saved })

	unlock, err := a.store.Lock("alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	renewed := fmt.Appendf(nil, `{"claudeAiOauth":{"refreshToken":"refA-other","expiresAt":%d}}`,
		time.Now().Add(8*time.Hour).UnixMilli())
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = a.store.SaveCredentials("alice@example.com", renewed)
		unlock()
	}()

	mustRun(t, a, "use", "alice")
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(live.Credentials, []byte(`"refA-other"`)) {
		t.Errorf("Claude Code got %s, want the token the other toa saved", live.Credentials)
	}
	if f.count("refA") != 0 {
		t.Error("the rotated token was renewed again")
	}
}

// The active account is checked again under the lock: it may have become
// active since the profiles were listed.
func TestRenewalSkipsTheActiveAccountUnderTheLock(t *testing.T) {
	a, _ := newTestApp(t, "")
	twoAccounts(t, a) // bob is active.
	f := useFakeRefresher(a)

	if r := a.refreshProfile(t.Context(), "bob@example.com", true); r.outcome != refreshActive {
		t.Errorf("outcome = %v, want refreshActive", r.outcome)
	}
	if f.count("refB") != 0 {
		t.Error("the active account's token was renewed")
	}
}
