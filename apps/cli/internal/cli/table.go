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
	t := a.accountTable(list, numbered)
	a.writeln(t.line(t.header).styled)
	for _, row := range t.rows {
		a.writeln(t.line(row).styled)
	}
	a.printNotes(t.notes)
}

// table is the account list laid out in columns, ready to print line by
// line; the interactive menu prints it with one row highlighted.
type table struct {
	header       []cell
	rows         [][]cell
	widths       []int
	hidden       map[int]bool
	rightAligned map[int]bool
	notes        []string
	active       int // Row of the account in use, or -1.
}

const colName = 2

func (a *App) accountTable(list []profile.Profile, numbered bool) *table {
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

	rows := make([][]cell, 0, len(list))
	activeRow := -1
	for i := range list {
		p := &list[i]
		mark := cell{" ", " "}
		if p.Account.UUID != "" && p.Account.UUID == active {
			mark = a.text(styleGreen, "●")
			activeRow = i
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

	t := &table{
		header:       headers,
		rows:         rows,
		widths:       make([]int, len(headers)),
		hidden:       map[int]bool{colNumber: !numbered},
		rightAligned: map[int]bool{6: true, 7: true},
		notes:        a.notes(list, active, now),
		active:       activeRow,
	}
	for _, col := range []int{colEmail, colLabel, colPlan} {
		t.hidden[col] = true
		for _, row := range rows {
			t.hidden[col] = t.hidden[col] && row[col].plain == ""
		}
	}
	for _, row := range append([][]cell{headers}, rows...) {
		for i, c := range row {
			t.widths[i] = max(t.widths[i], runes(c.plain))
		}
	}
	return t
}

// line lays out one row; plain is the same text without colors, to measure it.
func (t *table) line(row []cell) cell {
	var plain, styled strings.Builder
	for i, c := range row {
		if t.hidden[i] {
			continue
		}
		pad := strings.Repeat(" ", t.widths[i]-runes(c.plain))
		if t.rightAligned[i] {
			plain.WriteString(pad + c.plain)
			styled.WriteString(pad + c.styled)
		} else {
			plain.WriteString(c.plain + pad)
			styled.WriteString(c.styled + pad)
		}
		plain.WriteString("  ")
		styled.WriteString("  ")
	}
	return cell{plain: strings.TrimRight(plain.String(), " "), styled: strings.TrimRight(styled.String(), " ")}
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

// notes lists only what needs attention: logins to sign in to again, and
// logins that expire within a week or are past their date.
func (a *App) notes(list []profile.Profile, active string, now time.Time) []string {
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
	return notes
}

func (a *App) printNotes(notes []string) {
	if len(notes) > 0 {
		a.writeln()
		for _, n := range notes {
			a.writeln(n)
		}
	}
}
