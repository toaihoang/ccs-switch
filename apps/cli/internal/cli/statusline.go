package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"toa/internal/claude"
)

const (
	statusLineArg = "statusline"
	// loginWarnAhead is how close a login's expiry must be to show in the status line.
	loginWarnAhead = 7 * 24 * time.Hour
	maxStatusInput = 1 << 20
)

// statusInput is what Claude Code sends a status line command on standard
// input; only the part toa uses is decoded.
type statusInput struct {
	RateLimits struct {
		FiveHour *statusLimit `json:"five_hour"`
		SevenDay *statusLimit `json:"seven_day"`
	} `json:"rate_limits"`
}

type statusLimit struct {
	UsedPercentage float64         `json:"used_percentage"`
	ResetsAt       json.RawMessage `json:"resets_at"`
}

// limit converts to the type the cards use. resets_at is Unix seconds in
// current Claude Code versions; milliseconds and RFC 3339 text are accepted too.
func (l *statusLimit) limit() *claude.Limit {
	if l == nil {
		return nil
	}
	out := &claude.Limit{Percent: l.UsedPercentage}

	var n float64
	var s string
	switch {
	case json.Unmarshal(l.ResetsAt, &n) == nil && n > 0:
		if n > 1e12 {
			out.ResetsAt = time.UnixMilli(int64(n))
		} else {
			out.ResetsAt = time.Unix(int64(n), 0)
		}
	case json.Unmarshal(l.ResetsAt, &s) == nil:
		out.ResetsAt, _ = time.Parse(time.RFC3339Nano, s)
	}
	return out
}

// readPipedStdin returns standard input when it is a pipe, as when Claude Code
// runs the status line, and nil in a terminal so toa never waits for typing.
func readPipedStdin() []byte {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(os.Stdin, maxStatusInput))
	return data
}

func (a *App) cmdStatusLine(arg string) error {
	switch strings.ToLower(arg) {
	case "":
		a.printStatusLine(time.Now())
		return nil
	case "on":
		return a.enableStatusLine()
	case "off":
		return a.disableStatusLine()
	}
	c, _ := findCommand(statusLineArg)
	return errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
}

// printStatusLine prints one line, e.g. "● alice · Session 11% · Weekly 2%". It
// is run every few seconds by Claude Code, so it reads files only, writes
// nothing and never fails: problems become the text of the line.
func (a *App) printStatusLine(now time.Time) {
	// Claude Code shows ANSI colors even though its output is a pipe.
	a.color = a.getenv("NO_COLOR") == ""
	a.writeln(a.statusLine(now))
}

// statusLine is the text of the status line, also the tray icon's tooltip.
func (a *App) statusLine(now time.Time) string {
	sep := a.style(styleDim, " · ")

	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return a.style(styleDim, "toa · ") + a.t(msgStatusNotLoggedIn)
	}
	acct := live.AccountInfo()

	parts := []string{}
	if name, ok := a.store.FindByUUID(acct.UUID); ok {
		head := a.style(styleGreen, "●") + " " + a.style(styleBold, name)
		if label := a.store.Label(name); label != "" {
			head += " " + a.style(styleCyan, "("+label+")")
		}
		parts = append(parts, head)
	} else {
		parts = append(parts, a.style(styleYellow, "●")+" "+acct.Email+" "+a.style(styleYellow, a.t(msgStatusNotSaved)))
	}

	session, weekly := a.statusLimits(live)
	if session != nil || weekly != nil {
		parts = append(parts,
			a.statusLimit(a.t(msgLabelSession), session, now, true),
			a.statusLimit(a.t(msgLabelWeekly), weekly, now, false))
	}

	if exp := live.TokenInfo().RefreshExpires; !exp.IsZero() && exp.Sub(now) < loginWarnAhead {
		parts = append(parts, a.style(styleYellow, a.expiryOf(exp, now)))
	}
	if n := a.countRevoked(); n > 0 {
		parts = append(parts, a.style(styleRed, a.t(msgStatusNeedSignIn, n)))
	}
	return strings.Join(parts, sep)
}

// statusLimits prefers the live numbers Claude Code passes in over the
// snapshot it caches in .claude.json.
func (a *App) statusLimits(live claude.Session) (session, weekly *claude.Limit) {
	if a.statusInput == nil {
		u := live.UsageInfo()
		return u.Session, u.Weekly
	}
	if data := a.statusInput(); len(data) > 0 {
		var in statusInput
		if json.Unmarshal(data, &in) == nil && (in.RateLimits.FiveHour != nil || in.RateLimits.SevenDay != nil) {
			return in.RateLimits.FiveHour.limit(), in.RateLimits.SevenDay.limit()
		}
	}
	u := live.UsageInfo()
	return u.Session, u.Weekly
}

// statusLimit renders "Session 82% (resets in 1h 5m)"; the reset time is
// shown only once half the allowance is used, to keep the line short.
func (a *App) statusLimit(label string, l *claude.Limit, now time.Time, short bool) string {
	pct := math.Min(math.Max(l.At(now), 0), 100)
	code := styleGreen
	switch {
	case pct >= 80:
		code = styleRed
	case pct >= 50:
		code = styleYellow
	}

	s := label + " " + a.style(code, fmt.Sprintf("%.0f%%", pct))
	if pct >= 50 && l != nil && now.Before(l.ResetsAt) {
		reset := a.resetText(l.ResetsAt, now)
		if short {
			reset = a.t(msgResetsIn, a.duration(l.ResetsAt.Sub(now)))
		}
		s += " " + a.style(styleDim, "("+reset+")")
	}
	return s
}

func (a *App) countRevoked() int {
	list, err := a.store.List()
	if err != nil {
		return 0
	}
	n := 0
	for i := range list {
		if list[i].Revoked {
			n++
		}
	}
	return n
}

func (a *App) enableStatusLine() error {
	cur, set, err := claude.ReadStatusLine(a.paths)
	if err != nil {
		return err
	}
	if set && !cur.IsToa() {
		return errors.New(a.t(msgErrStatusLineTaken, cur.Command))
	}

	command, err := a.statusLineCommand()
	if err != nil {
		return err
	}
	if err := claude.SetStatusLine(a.paths, command); err != nil {
		return err
	}
	a.writeln(a.t(msgStatusLineOn, a.paths.Settings))
	return nil
}

func (a *App) disableStatusLine() error {
	cur, set, err := claude.ReadStatusLine(a.paths)
	if err != nil {
		return err
	}
	switch {
	case !set:
		a.writeln(a.t(msgStatusLineAlreadyOff))
		return nil
	case !cur.IsToa():
		a.writeln(a.t(msgStatusLineNotOurs, cur.Command))
		return nil
	}
	if err := claude.RemoveStatusLine(a.paths); err != nil {
		return err
	}
	a.writeln(a.t(msgStatusLineOff))
	return nil
}

// statusLineCommand points at the installed copy when there is one, so the
// status line keeps working after a development build is deleted. Forward
// slashes work in every shell Claude Code may use on Windows, including bash.
func (a *App) statusLineCommand() (string, error) {
	exe, err := a.toaExe()
	if err != nil {
		return "", err
	}
	exe = filepath.ToSlash(exe)
	if strings.ContainsAny(exe, " '") {
		exe = `"` + exe + `"`
	}
	return exe + " " + statusLineArg, nil
}

// toaExe is the installed copy when there is one, so the status line and the
// background job keep working after a development build is deleted.
func (a *App) toaExe() (string, error) {
	exe := a.installedExe()
	if _, err := os.Stat(exe); exe == "" || err != nil {
		return os.Executable()
	}
	return exe, nil
}

// offerStatusLine asks once, at the end of setup, whether to turn the status
// line on. It stays quiet when Claude Code is missing or a status line is set.
func (a *App) offerStatusLine() {
	if !a.hasClaudeCLI() {
		return
	}
	if _, set, err := claude.ReadStatusLine(a.paths); err != nil || set {
		return
	}
	if a.confirmDefaultYes(a.t(msgStatusLinePrompt)) {
		if err := a.enableStatusLine(); err != nil {
			a.writeln(a.formatError(err))
		}
	}
	a.writeln()
}
