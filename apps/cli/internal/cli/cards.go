package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"toa/internal/claude"
	"toa/internal/i18n"
	"toa/internal/profile"
)

const (
	barCells     = 10
	minCardWidth = 48
)

// ANSI SGR codes used by style.
const (
	styleBold   = "1"
	styleDim    = "2"
	styleRed    = "31"
	styleGreen  = "32"
	styleYellow = "33"
	styleCyan   = "36"
)

var viWeekdays = [...]string{"CN", "T2", "T3", "T4", "T5", "T6", "T7"}

// cell is text measured by plain and printed as styled.
type cell struct {
	plain, styled string
}

func (a *App) text(code, s string) cell {
	return cell{plain: s, styled: a.style(code, s)}
}

func (a *App) style(code, s string) string {
	if !a.color || code == "" || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func join(parts ...cell) cell {
	var c cell
	for _, p := range parts {
		c.plain += p.plain
		c.styled += p.styled
	}
	return c
}

func (a *App) printProfiles(list []profile.Profile, numbered bool) {
	active := a.activeUUID()
	now := time.Now()

	cards := make([]card, len(list))
	inner := minCardWidth
	for i := range list {
		p := &list[i]
		number := 0
		if numbered {
			number = i + 1
		}
		cards[i] = a.buildCard(p, number, p.Account.UUID != "" && p.Account.UUID == active, now)
		inner = max(inner, cards[i].width())
	}

	// One width for all cards keeps the stack aligned.
	for i := range cards {
		a.drawCard(&cards[i], inner)
	}
	a.writeln(a.style(styleGreen, "●") + " " + a.style(styleDim, a.t(msgLegendActive)))
}

type card struct {
	head, plan, footer cell
	body               []cell
}

func (a *App) buildCard(p *profile.Profile, number int, active bool, now time.Time) card {
	c := card{
		head: a.text(styleBold, p.Name),
		plan: a.text("", planOf(p)),
		body: a.cardBody(p, now),
	}
	if active {
		c.head = join(a.text(styleGreen, "●"), cell{" ", " "}, c.head)
	}
	if number > 0 {
		c.head = join(a.text(styleBold, strconv.Itoa(number)), cell{"  ", "  "}, c.head)
	}
	if p.Usage.Known() {
		c.footer = a.text(styleDim, a.updatedAgo(p.Usage.FetchedAt, now))
	}
	return c
}

// width is the inner width the card needs between its side borders; it counts
// runes, which is exact for ASCII, box drawing and precomposed accented text,
// not for wide CJK characters.
func (c *card) width() int {
	w := max(runes(c.head.plain)+runes(c.plan.plain)+7, runes(c.footer.plain)+4)
	for _, row := range c.body {
		w = max(w, runes(row.plain)+3) // Two spaces before the text, one after.
	}
	return w
}

func (a *App) drawCard(c *card, inner int) {
	a.writeln(a.edge("╭", "╮", c.head, c.plan, inner))
	for _, row := range c.body {
		pad := strings.Repeat(" ", inner-3-runes(row.plain))
		a.writeln(a.style(styleDim, "│") + "  " + row.styled + pad + " " + a.style(styleDim, "│"))
	}
	a.writeln(a.edge("╰", "╯", cell{}, c.footer, inner))
}

// edge draws a top or bottom border with optional labels at either end.
func (a *App) edge(left, right string, head, tail cell, inner int) string {
	var b strings.Builder
	fill := inner

	b.WriteString(a.style(styleDim, left))
	if head.plain != "" {
		b.WriteString(a.style(styleDim, "─") + " " + head.styled + " ")
		fill -= runes(head.plain) + 3
	}

	end := ""
	if tail.plain != "" {
		end = " " + tail.styled + " " + a.style(styleDim, "─")
		fill -= runes(tail.plain) + 3
	}

	b.WriteString(a.style(styleDim, strings.Repeat("─", max(fill, 1))))
	b.WriteString(end)
	b.WriteString(a.style(styleDim, right))
	return b.String()
}

func (a *App) cardBody(p *profile.Profile, now time.Time) []cell {
	acct := p.Account
	var rows []cell

	who := acct.Email
	if acct.DisplayName != "" && acct.DisplayName != acct.Email {
		who = acct.DisplayName + " · " + acct.Email
		if p.Name == acct.Email {
			who = acct.DisplayName // The title already shows the email.
		}
	}
	if who != "" {
		rows = append(rows, a.text("", who))
	}
	// The user's label says whose account it is better than "Individual plan",
	// which only names the kind of plan; a Team or Enterprise name still shows.
	org := a.organization(acct)
	if p.Label != "" {
		rows = append(rows, a.text(styleCyan, p.Label))
		if acct.Personal() {
			org = ""
		}
	}
	if org != "" {
		rows = append(rows, a.text(styleDim, org))
	}
	rows = append(rows, cell{})

	labels := []string{a.t(msgLabelSession), a.t(msgLabelWeekly), a.t(msgLabelLimits), a.t(msgLabelLogin)}
	width := 0
	for _, l := range labels {
		width = max(width, runes(l))
	}
	label := func(s string) cell {
		return a.text("", s+strings.Repeat(" ", width-runes(s)+2))
	}

	if p.Usage.Known() {
		rows = append(rows,
			join(label(labels[0]), a.limitBar(p.Usage.Session, now)),
			join(label(labels[1]), a.limitBar(p.Usage.Weekly, now)))
	} else {
		rows = append(rows, join(label(labels[2]), a.text(styleDim, a.t(msgUsageNone))))
	}

	switch expires := p.Token.RefreshExpires; {
	case p.Revoked:
		rows = append(rows, join(label(labels[3]), a.text(styleRed, a.t(msgLoginRevoked, acct.Email))))
	case !expires.IsZero():
		// A past date is not final: the server may still accept the token, and
		// the next renewal or use tells.
		code := ""
		if now.After(expires) {
			code = styleYellow
		}
		rows = append(rows, join(label(labels[3]), a.text(code, a.expiryOf(expires, now))))
	}
	return rows
}

func (a *App) organization(acct claude.Account) string {
	switch {
	case acct.Personal():
		return a.t(msgPersonalAccount)
	case acct.OrgName == "":
		return ""
	case acct.OrgRole == "":
		return acct.OrgName
	}
	return acct.OrgName + " · " + capitalize(acct.OrgRole)
}

// limitBar renders "███░░░░░░░   28%  resets in 2h 15m"; green, yellow and red
// mark how close the window is to its limit.
func (a *App) limitBar(l *claude.Limit, now time.Time) cell {
	pct := math.Min(math.Max(l.At(now), 0), 100)
	filled := int(math.Round(pct / 100 * barCells))
	if pct > 0 && filled == 0 {
		filled = 1 // Any use shows.
	}

	code := styleGreen
	switch {
	case pct >= 80:
		code = styleRed
	case pct >= 50:
		code = styleYellow
	}

	c := join(
		a.text(code, strings.Repeat("█", filled)),
		a.text(styleDim, strings.Repeat("░", barCells-filled)),
		a.text("", fmt.Sprintf(" %4.0f%%", pct)),
	)
	if l != nil && now.Before(l.ResetsAt) {
		c = join(c, cell{"  ", "  "}, a.text(styleDim, a.resetText(l.ResetsAt, now)))
	}
	return c
}

func (a *App) resetText(at, now time.Time) string {
	if d := at.Sub(now); d < 24*time.Hour {
		return a.t(msgResetsIn, a.duration(d))
	}

	local := at.Local()
	if a.lang == i18n.Vietnamese {
		return a.t(msgResetsAt, viWeekdays[local.Weekday()]+" "+local.Format("02/01 15:04"))
	}
	return a.t(msgResetsAt, local.Format("Mon Jan 2 15:04"))
}

func (a *App) duration(d time.Duration) string {
	minutes := int(math.Ceil(d.Minutes()))
	if minutes < 60 {
		return a.t(msgDurationM, minutes)
	}
	return a.t(msgDurationHM, minutes/60, minutes%60)
}

func (a *App) updatedAgo(at, now time.Time) string {
	d := now.Sub(at)
	switch {
	case d < time.Minute:
		return a.t(msgUpdatedNow)
	case d < time.Hour:
		return a.t(msgUpdatedMinutes, int(d.Minutes()))
	case d < 24*time.Hour:
		return a.t(msgUpdatedHours, int(d.Hours()))
	}
	return a.t(msgUpdatedDays, int(d.Hours()/24))
}

// planOf prefers the plan name, then the Max tier ("default_claude_max_20x"
// becomes "Max 20x"), then the subscription type.
func planOf(p *profile.Profile) string {
	if p.Account.Plan != "" {
		return capitalize(p.Account.Plan)
	}
	if _, size, ok := strings.Cut(p.Token.RateLimitTier, "_max_"); ok && size != "" {
		return "Max " + size
	}
	return capitalize(p.Token.Subscription)
}

func (a *App) expiryOf(expires, now time.Time) string {
	if expires.IsZero() {
		return "-"
	}

	date := expires.Format(time.DateOnly)
	days := int(expires.Sub(now).Hours() / 24)
	switch {
	case now.After(expires):
		return a.t(msgExpired, date)
	case days == 0:
		return a.t(msgToday, date)
	case days == 1:
		return a.t(msgInOneDay, date)
	}
	return a.t(msgInDays, date, days)
}

func runes(s string) int {
	return utf8.RuneCountInString(s)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
