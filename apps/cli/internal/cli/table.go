package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"toa/internal/claude"
	"toa/internal/profile"
)

// printTable prints one line per account, the default view of 'toa' and
// 'toa ls'; 'toa ls -l' prints the detailed cards instead. Columns that are
// empty for every account are left out, and problems follow as short notes.
func (a *App) printTable(list []profile.Profile, numbered bool) {
	active := a.activeUUID()
	now := time.Now()

	headers := []cell{
		{}, // Active mark.
		a.text(styleDim, "#"),
		a.text(styleDim, a.t(msgColName)),
		a.text(styleDim, a.t(msgColEmail)),
		a.text(styleDim, a.t(msgColLabel)),
		a.text(styleDim, a.t(msgColPlan)),
		a.text(styleDim, a.t(msgColSession)),
		a.text(styleDim, a.t(msgColWeek)),
	}
	const colNumber, colEmail, colLabel, colPlan = 1, 3, 4, 5
	rightAligned := map[int]bool{6: true, 7: true}

	rows := make([][]cell, 0, len(list))
	for i := range list {
		p := &list[i]
		mark := cell{" ", " "}
		if p.Account.UUID != "" && p.Account.UUID == active {
			mark = a.text(styleGreen, "●")
		}
		email := p.Account.Email
		if email == p.Name {
			email = "" // The name already is the email.
		}
		rows = append(rows, []cell{
			mark,
			a.text("", strconv.Itoa(i+1)),
			a.text(styleBold, p.Name),
			a.text("", email),
			a.text(styleCyan, a.tableLabel(p)),
			a.text("", planOf(p)),
			a.usageCell(p.Usage.Session, p.Usage.Known(), now),
			a.usageCell(p.Usage.Weekly, p.Usage.Known(), now),
		})
	}

	hidden := map[int]bool{colNumber: !numbered}
	for _, col := range []int{colEmail, colLabel, colPlan} {
		hidden[col] = true
		for _, row := range rows {
			hidden[col] = hidden[col] && row[col].plain == ""
		}
	}

	widths := make([]int, len(headers))
	for _, row := range append([][]cell{headers}, rows...) {
		for i, c := range row {
			widths[i] = max(widths[i], runes(c.plain))
		}
	}
	line := func(row []cell) {
		var b strings.Builder
		for i, c := range row {
			if hidden[i] {
				continue
			}
			pad := strings.Repeat(" ", widths[i]-runes(c.plain))
			if rightAligned[i] {
				b.WriteString(pad + c.styled)
			} else {
				b.WriteString(c.styled + pad)
			}
			b.WriteString("  ")
		}
		a.writeln(strings.TrimRight(b.String(), " "))
	}

	line(headers)
	for _, row := range rows {
		line(row)
	}
	a.printNotes(list, active, now)
}

// tableLabel is the user's label, else a Team or Enterprise organization; an
// individual plan without a label shows nothing rather than "Individual plan".
func (a *App) tableLabel(p *profile.Profile) string {
	if p.Label != "" || p.Account.Personal() {
		return p.Label
	}
	return p.Account.OrgName
}

func (a *App) usageCell(l *claude.Limit, known bool, now time.Time) cell {
	if !known {
		return a.text(styleDim, "-")
	}
	pct := math.Min(math.Max(l.At(now), 0), 100)
	code := styleGreen
	switch {
	case pct >= 80:
		code = styleRed
	case pct >= 50:
		code = styleYellow
	}
	return a.text(code, fmt.Sprintf("%.0f%%", pct))
}

// printNotes lists only what needs attention: logins to sign in to again,
// and logins that expire within a week or are past their date.
func (a *App) printNotes(list []profile.Profile, active string, now time.Time) {
	var notes []string
	for i := range list {
		p := &list[i]
		exp := p.Token.RefreshExpires
		switch {
		case p.Revoked:
			notes = append(notes, a.style(styleRed, "!")+" "+a.t(msgNoteRevoked, p.Name, p.Account.Email))
		case p.Account.UUID != active && !exp.IsZero() && exp.Sub(now) < loginWarnAhead:
			notes = append(notes, a.style(styleYellow, "!")+" "+p.Name+": "+a.expiryOf(exp, now))
		}
	}
	if len(notes) > 0 {
		a.writeln()
		for _, n := range notes {
			a.writeln(n)
		}
	}
}
