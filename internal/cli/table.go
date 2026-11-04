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

// printProfiles shows the profiles as a table. When numbered is true, a "#"
// column is added for the menu.
func (a *App) printProfiles(list []profile.Profile, numbered bool) {
	active := a.activeUUID()

	headers := []string{"", "Tên profile", "Email", "Gói", "Đăng nhập hết hạn"}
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
	a.writeln("(*) Đang dùng")
}

// renderTable writes a header row and data rows as a box-drawn table. Widths
// are counted in runes, which is right for precomposed Vietnamese text and
// ASCII emails.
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

// border returns a horizontal table line using the given corner pieces.
func border(widths []int, left, mid, right string) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		parts[i] = strings.Repeat("─", width+2)
	}
	return left + strings.Join(parts, mid) + right
}

// tableRow returns one table row with each cell padded to its column width.
func tableRow(widths []int, cells []string) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		cell := cells[i]
		parts[i] = " " + cell + strings.Repeat(" ", width-utf8.RuneCountInString(cell)) + " "
	}
	return "│" + strings.Join(parts, "│") + "│"
}

// planOf returns the plan name, falling back to the token's subscription type.
func planOf(p profile.Profile) string {
	if p.Account.Plan != "" {
		return capitalize(p.Account.Plan)
	}
	return capitalize(p.Token.Subscription)
}

// expiryOf describes when a saved refresh token runs out relative to now, for
// example "2026-12-04 (còn 30 ngày)".
func expiryOf(expires, now time.Time) string {
	if expires.IsZero() {
		return "-"
	}

	date := expires.Format(time.DateOnly)
	days := int(expires.Sub(now).Hours() / 24)
	switch {
	case now.After(expires):
		return date + " (đã hết hạn)"
	case days == 0:
		return date + " (hôm nay)"
	}
	return fmt.Sprintf("%s (còn %d ngày)", date, days)
}

// capitalize upper-cases the first letter so that text reads alike, for
// example "max" becomes "Max".
func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
