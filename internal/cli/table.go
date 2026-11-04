package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"claude-switch/internal/profile"
)

func (a *App) printProfiles(list []profile.Profile, numbered bool) {
	active := a.activeUUID()

	headers := []string{"", "Profile", "Email", "Plan", "Login expires"}
	if numbered {
		headers = append([]string{"#"}, headers...)
	}

	rows := make([][]string, 0, len(list))
	for i, p := range list {
		mark := ""
		if p.Account.UUID != "" && p.Account.UUID == active {
			mark = "*"
		}

		row := []string{mark, p.Name, p.Account.Email, planOf(p), expiryOf(p.Token.RefreshExpires, time.Now())}
		if numbered {
			row = append([]string{strconv.Itoa(i + 1)}, row...)
		}
		rows = append(rows, row)
	}

	renderTable(a.out, headers, rows)
	a.writeln("(*) Active")
}

// renderTable counts runes: exact for ASCII and precomposed accented text, not for wide CJK characters.
func renderTable(w io.Writer, headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}

	fmt.Fprintln(w, border(widths, "┌", "┬", "┐"))
	fmt.Fprintln(w, tableRow(widths, headers))
	fmt.Fprintln(w, border(widths, "├", "┼", "┤"))
	for _, row := range rows {
		fmt.Fprintln(w, tableRow(widths, row))
	}
	fmt.Fprintln(w, border(widths, "└", "┴", "┘"))
}

func border(widths []int, left, mid, right string) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		parts[i] = strings.Repeat("─", width+2)
	}
	return left + strings.Join(parts, mid) + right
}

func tableRow(widths []int, cells []string) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		cell := cells[i]
		parts[i] = " " + cell + strings.Repeat(" ", width-utf8.RuneCountInString(cell)) + " "
	}
	return "│" + strings.Join(parts, "│") + "│"
}

// planOf falls back to the subscription type: some accounts have no planDisplayName.
func planOf(p profile.Profile) string {
	if p.Account.Plan != "" {
		return capitalize(p.Account.Plan)
	}
	return capitalize(p.Token.Subscription)
}

func expiryOf(expires, now time.Time) string {
	if expires.IsZero() {
		return "-"
	}

	date := expires.Format(time.DateOnly)
	days := int(expires.Sub(now).Hours() / 24)
	switch {
	case now.After(expires):
		return date + " (expired)"
	case days == 0:
		return date + " (today)"
	}
	return fmt.Sprintf("%s (in %s)", date, countNoun(days, "day"))
}

// countNoun returns, for example, "1 day" or "3 days".
func countNoun(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
