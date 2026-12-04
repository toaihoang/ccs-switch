package cli

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"toa/internal/claude"
	"toa/internal/profile"
	"toa/internal/schedule"
)

const (
	// noRefreshEnv turns off all token renewal by toa.
	noRefreshEnv = "TOA_NO_REFRESH"

	// accessMargin renews a saved token shortly before its access token
	// expires (about eight hours after it was issued), so an account that is
	// not in use is renewed at most a few times a day, and only when toa runs.
	accessMargin = time.Hour

	// autoRefreshBudget caps how long a listing waits for renewals.
	autoRefreshBudget = 8 * time.Second
)

type refreshOutcome int

const (
	refreshNotNeeded refreshOutcome = iota
	refreshDone
	refreshActive
	refreshBusy
	refreshRunning
	refreshRevoked
	refreshFailed
)

type refreshResult struct {
	name    string
	email   string
	outcome refreshOutcome
	expires time.Time // New login expiry after refreshDone, if the server sent one.
	err     error
}

// defaultRefresher renews tokens with Claude Code's OAuth endpoint, or is nil
// when the user turned renewal off.
func defaultRefresher(getenv func(string) string) func(context.Context, []byte) ([]byte, error) {
	if getenv(noRefreshEnv) != "" {
		return nil
	}
	client := &http.Client{Timeout: 20 * time.Second}
	return func(ctx context.Context, creds []byte) ([]byte, error) {
		return claude.Refresh(ctx, client, creds)
	}
}

func needsRefresh(t claude.Token, now time.Time) bool {
	return t.AccessExpires.Before(now.Add(accessMargin))
}

// autoRefresh renews, in the background of a listing, the saved accounts
// whose token is about to expire. Failures only leave the old token in place;
// a refused token is marked so its card asks for a new sign-in.
func (a *App) autoRefresh(ctx context.Context) {
	if a.refreshToken == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, autoRefreshBudget)
	defer cancel()
	_, _ = a.refreshProfiles(ctx, "", false)
}

// refreshProfiles renews the profile named only, or all profiles when only is
// empty. It never touches the active account: Claude Code owns that token, and
// rotating it under Claude Code would sign Claude Code out. Without force, only
// tokens that are about to expire are renewed and refused ones are not retried.
// The error is that of listing the profiles, such as a locked Keychain.
func (a *App) refreshProfiles(ctx context.Context, only string, force bool) ([]refreshResult, error) {
	list, err := a.store.List()
	if err != nil {
		return nil, err
	}
	active := a.activeUUID()
	now := time.Now()

	results := make([]refreshResult, 0, len(list))
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := range list {
		p := &list[i]
		if only != "" && p.Name != only {
			continue
		}
		base := refreshResult{name: p.Name, email: p.Account.Email}
		switch {
		case active != "" && p.Account.UUID == active:
			base.outcome = refreshActive
			results = append(results, base)
			continue
		case a.running(p.Account.UUID):
			base.outcome = refreshRunning
			results = append(results, base)
			continue
		case !force && (p.Revoked || !needsRefresh(p.Token, now)):
			continue
		}

		wg.Add(1)
		go func(base refreshResult) {
			defer wg.Done()
			r := a.refreshProfile(ctx, base.name, force)
			r.email = base.email
			mu.Lock()
			results = append(results, r)
			mu.Unlock()
		}(base)
	}
	wg.Wait()
	return results, nil
}

// refreshProfile renews one profile that is not the active account, unless
// another toa holds its lock.
func (a *App) refreshProfile(ctx context.Context, name string, force bool) refreshResult {
	if a.refreshToken == nil {
		return refreshResult{name: name}
	}
	unlock, err := a.store.Lock(name)
	if errors.Is(err, profile.ErrLocked) {
		return refreshResult{name: name, outcome: refreshBusy}
	}
	if err != nil {
		return refreshResult{name: name, outcome: refreshFailed, err: err}
	}
	defer unlock()
	return a.renewLocked(ctx, name, force)
}

// lockWait is how long 'toa use' and 'toa run' wait for a renewal of the
// account by another toa: the server call takes at most about 20 seconds.
const lockWait = 30 * time.Second

// waitLock takes the profile's lock, waiting while another toa renews it.
// What is read under the lock is current: a token read before could have
// been rotated by that renewal, and handing it to Claude Code would sign
// Claude Code out.
func (a *App) waitLock(ctx context.Context, name string) (func(), error) {
	ctx, cancel := context.WithTimeout(ctx, lockWait)
	defer cancel()
	for {
		unlock, err := a.store.Lock(name)
		if !errors.Is(err, profile.ErrLocked) {
			return unlock, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(lockRetry):
		}
	}
}

// lockRetry is how often waitLock tries again; tests shorten it.
var lockRetry = 200 * time.Millisecond

// renewLocked renews a profile whose lock the caller holds.
func (a *App) renewLocked(ctx context.Context, name string, force bool) refreshResult {
	r := refreshResult{name: name}
	if a.refreshToken == nil {
		return r
	}

	// Read again under the lock: another toa may have just renewed it.
	sess, err := a.store.Load(name)
	if err != nil {
		r.outcome, r.err = refreshFailed, err
		return r
	}
	// The account may have become the active one, or been opened with
	// 'toa run', since the profiles were listed; its token then belongs to
	// that Claude Code.
	if uuid := sess.AccountInfo().UUID; uuid != "" {
		switch {
		case uuid == a.activeUUID():
			r.outcome = refreshActive
			return r
		case a.running(uuid):
			r.outcome = refreshRunning
			return r
		}
	}
	if !force && !needsRefresh(sess.TokenInfo(), time.Now()) {
		return r
	}

	creds, err := a.refreshToken(ctx, sess.Credentials)
	switch {
	case errors.Is(err, claude.ErrRefreshRevoked):
		_ = a.store.MarkRevoked(name)
		r.outcome = refreshRevoked
		return r
	case err != nil:
		r.outcome, r.err = refreshFailed, err
		return r
	}

	if err := a.store.SaveCredentials(name, creds); err != nil {
		r.outcome, r.err = refreshFailed, err
		return r
	}
	r.outcome = refreshDone
	r.expires = claude.ParseToken(creds).RefreshExpires
	return r
}

func (a *App) cmdRefresh(ctx context.Context, input string) error {
	if a.refreshToken == nil {
		return errors.New(a.t(msgErrRefreshOff, noRefreshEnv))
	}

	if input == schedule.BackgroundFlag {
		return a.runBackgroundRefresh(ctx)
	}

	name := ""
	if input != "" {
		var err error
		if name, err = a.store.Resolve(input); err != nil {
			return err
		}
	}
	a.captureLive() // So the active account is recognized and its copy is current.

	results, err := a.refreshProfiles(ctx, name, true)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		a.writeln(a.t(msgNoAccounts))
		return nil
	}
	slices.SortFunc(results, func(x, y refreshResult) int { return strings.Compare(x.name, y.name) })

	failed := 0
	for i := range results {
		r := &results[i]
		switch r.outcome {
		case refreshDone:
			if r.expires.IsZero() {
				a.writeln(a.style(styleGreen, "✓") + " " + a.t(msgRefreshDoneNoDate, r.name))
			} else {
				a.writeln(a.style(styleGreen, "✓") + " " + a.t(msgRefreshDone, r.name, r.expires.Format(time.DateOnly)))
			}
		case refreshActive:
			a.writeln(a.style(styleDim, "-") + " " + a.t(msgRefreshActive, r.name))
		case refreshBusy:
			a.writeln(a.style(styleDim, "-") + " " + a.t(msgRefreshBusy, r.name))
		case refreshRunning:
			a.writeln(a.style(styleDim, "-") + " " + a.t(msgRefreshRunning, r.name))
		case refreshRevoked:
			failed++
			a.writeln(a.style(styleRed, "✗") + " " + a.t(msgRefreshRevoked, r.name, r.email))
		case refreshFailed:
			failed++
			a.writeln(a.style(styleRed, "✗") + " " + a.t(msgRefreshFailed, r.name, r.err))
		case refreshNotNeeded:
		}
	}
	if failed > 0 {
		return errors.New(a.t(msgErrRefreshSome, failed))
	}
	return nil
}
