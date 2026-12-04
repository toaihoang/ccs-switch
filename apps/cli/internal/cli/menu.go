package cli

import (
	"context"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"toa/internal/profile"
	"toa/internal/term"
)

// keyReader gives the key presses of a terminal in raw mode.
type keyReader interface {
	ReadKeys() ([]term.Key, error)
	// Width is the number of columns, or 0 if unknown.
	Width() int
	// Close puts the terminal back in line mode.
	Close() error
}

type terminalKeys struct {
	restore func() error
	buf     [256]byte
}

// openTerminalKeys switches the console toa runs in to key-by-key input.
func openTerminalKeys() (keyReader, error) {
	restore, err := term.MakeRaw(os.Stdin)
	if err != nil {
		return nil, err
	}
	return &terminalKeys{restore: restore}, nil
}

func (t *terminalKeys) ReadKeys() ([]term.Key, error) {
	n, err := os.Stdin.Read(t.buf[:])
	if n == 0 {
		if err == nil {
			err = io.EOF // Windows reads Ctrl+Z as nothing.
		}
		return nil, err
	}
	return term.ParseKeys(t.buf[:n]), nil
}

func (t *terminalKeys) Width() int   { return term.Width(os.Stdout) }
func (t *terminalKeys) Close() error { return t.restore() }

// Items of the picker besides the accounts, which are their index in the list.
const (
	pickAdd  = -1
	pickNone = -2
)

// picker is the state of the interactive menu: which accounts the typed
// filter leaves, and which line is selected.
type picker struct {
	search []string // Lower-case text each account is found by.
	filter []rune
	cursor int // Position in visible().
}

func newPicker(list []profile.Profile, selected int) *picker {
	p := &picker{search: make([]string, len(list))}
	for i := range list {
		acc := &list[i].Account
		p.search[i] = strings.ToLower(strings.Join([]string{list[i].Name, acc.Email, list[i].Label, acc.OrgName}, " "))
	}
	p.selectItem(selected)
	return p
}

// visible lists the accounts the filter matches, and the "add" line when
// nothing is typed.
func (p *picker) visible() []int {
	f := strings.ToLower(strings.TrimSpace(string(p.filter)))
	var items []int
	for i, s := range p.search {
		if strings.Contains(s, f) {
			items = append(items, i)
		}
	}
	if len(p.filter) == 0 {
		items = append(items, pickAdd)
	}
	return items
}

func (p *picker) selected() int {
	if items := p.visible(); p.cursor < len(items) {
		return items[p.cursor]
	}
	return pickNone
}

// selectItem puts the cursor on item if it is shown, else on the first line.
func (p *picker) selectItem(item int) {
	p.cursor = 0
	for i, it := range p.visible() {
		if it == item {
			p.cursor = i
		}
	}
}

func (p *picker) setFilter(f []rune) {
	keep := p.selected()
	p.filter = f
	p.selectItem(keep)
}

// handle applies one key; done means the menu is over, with the item chosen
// or pickNone to close it.
func (p *picker) handle(k term.Key) (item int, done bool) {
	n := len(p.visible())
	switch k.Code {
	case term.KeyUp:
		if n > 0 {
			p.cursor = (p.cursor + n - 1) % n
		}
	case term.KeyDown:
		if n > 0 {
			p.cursor = (p.cursor + 1) % n
		}
	case term.KeyHome:
		p.cursor = 0
	case term.KeyEnd:
		p.cursor = max(n-1, 0)
	case term.KeyEnter:
		if item := p.selected(); item != pickNone {
			return item, true
		}
	case term.KeyEscape:
		if len(p.filter) == 0 {
			return pickNone, true
		}
		p.setFilter(nil)
	case term.KeyInterrupt, term.KeyEOF:
		return pickNone, true
	case term.KeyBackspace:
		if len(p.filter) > 0 {
			p.setFilter(p.filter[:len(p.filter)-1])
		}
	case term.KeyClear:
		p.setFilter(nil)
	case term.KeyRune:
		return p.typed(k.Rune)
	}
	return pickNone, false
}

// typed handles a character: "+" adds an account and a digit picks that row,
// as in the numbered menu, unless a filter is being typed; anything else
// filters.
func (p *picker) typed(r rune) (item int, done bool) {
	if len(p.filter) == 0 {
		if r == '+' {
			return pickAdd, true
		}
		if n, err := strconv.Atoi(string(r)); err == nil && n >= 1 && n <= len(p.search) {
			p.selectItem(n - 1)
			return pickNone, false
		}
		if unicode.IsSpace(r) {
			return pickNone, false
		}
	}
	if unicode.IsPrint(r) {
		p.setFilter(append(p.filter, r))
	}
	return pickNone, false
}

// pickInteractive shows the account table as a menu moved with the arrow
// keys, and returns the account chosen, pickAdd or pickNone.
func (a *App) pickInteractive(list []profile.Profile, keys keyReader) (int, error) {
	t := a.accountTable(list, true)
	p := newPicker(list, t.active)

	a.writef("%s", hideCursor)
	defer a.writef("%s", showCursor)

	drawn := a.drawMenu(a.menuLines(t, p, false), 0, keys.Width(), false)
	for {
		ks, err := keys.ReadKeys()
		if err != nil {
			a.drawMenu(a.menuLines(t, p, true), drawn, keys.Width(), true)
			return pickNone, nil
		}
		for _, k := range ks {
			if item, done := p.handle(k); done {
				a.drawMenu(a.menuLines(t, p, true), drawn, keys.Width(), true)
				return item, nil
			}
		}
		drawn = a.drawMenu(a.menuLines(t, p, false), drawn, keys.Width(), false)
	}
}

const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	selectMark = "›"
)

// menuLines is the menu as printed: the table, then notes and the keys to
// use. The final version, printed once a choice is made, is the plain table
// with every account, as 'toa' prints it without the menu.
func (a *App) menuLines(t *table, p *picker, final bool) []cell {
	selected := p.selected()
	indent := func(c cell, on bool) cell {
		if on {
			return cell{plain: selectMark + " " + c.plain, styled: a.style(styleBold+";"+styleCyan, selectMark) + " " + c.styled}
		}
		return cell{plain: "  " + c.plain, styled: "  " + c.styled}
	}

	lines := []cell{indent(t.line(t.header), false)}
	items := p.visible()
	if final {
		items = make([]int, len(t.rows))
		for i := range items {
			items[i] = i
		}
	}
	for _, it := range items {
		on := !final && it == selected
		if it == pickAdd {
			lines = append(lines, indent(cell{
				plain:  "+  " + a.t(msgMenuAdd),
				styled: a.style(styleGreen, "+") + "  " + a.style(styleBold, a.t(msgMenuAdd)),
			}, on))
			continue
		}
		row := t.rows[it]
		if on {
			row = append([]cell(nil), row...)
			row[colName] = a.text(styleBold+";"+styleCyan, row[colName].plain)
		}
		lines = append(lines, indent(t.line(row), on))
	}
	if len(items) == 0 {
		lines = append(lines, indent(a.text(styleDim, a.t(msgMenuNoMatch)), false))
	}

	if len(t.notes) > 0 {
		lines = append(lines, cell{})
		for _, n := range t.notes {
			lines = append(lines, cell{plain: stripStyles(n), styled: n})
		}
	}
	if !final {
		lines = append(lines, cell{})
		if len(p.filter) == 0 {
			lines = append(lines, a.text(styleDim, a.t(msgMenuKeys)))
		} else {
			f := string(p.filter)
			lines = append(lines, cell{
				plain:  a.t(msgMenuFilter, f) + "  " + a.t(msgMenuFilterKeys),
				styled: a.t(msgMenuFilter, a.style(styleBold, f)) + "  " + a.style(styleDim, a.t(msgMenuFilterKeys)),
			})
		}
	}
	return lines
}

// drawMenu prints lines over the prev screen lines printed before, and
// returns how many screen lines they take, counting the lines that wrap.
// The final menu ends with a new line, so what follows starts below it.
// Without one the cursor stays at the end of the last line, the place a
// redraw starts from.
func (a *App) drawMenu(lines []cell, prev, width int, final bool) int {
	var b strings.Builder
	if prev > 0 {
		b.WriteString("\r")
		if prev > 1 {
			b.WriteString("\x1b[" + strconv.Itoa(prev-1) + "A")
		}
		b.WriteString("\x1b[J")
	}
	n := 0
	for i, l := range lines {
		b.WriteString(l.styled)
		if i < len(lines)-1 {
			b.WriteString("\n")
		}
		n += screenLines(runes(l.plain), width)
	}
	if final {
		b.WriteString("\n")
	}
	a.writef("%s", b.String())
	return n
}

// screenLines is how many lines of a terminal width columns wide a text of
// n columns takes.
func screenLines(n, width int) int {
	if width <= 0 || n <= width {
		return 1
	}
	return (n + width - 1) / width
}

// stripStyles removes the color codes a.style adds.
func stripStyles(s string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, "\x1b[")
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		j := strings.IndexByte(s[i:], 'm')
		if j < 0 {
			return b.String()
		}
		s = s[i+j+1:]
	}
}

// menuInteractive runs the arrow-key menu on keys, then acts on the choice.
func (a *App) menuInteractive(ctx context.Context, list []profile.Profile, keys keyReader) error {
	item, err := a.pickInteractive(list, keys)
	// Back to line mode before anything asks a question or runs claude.
	if cerr := keys.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	switch item {
	case pickNone:
		return nil
	case pickAdd:
		return a.addAccountInteractive(ctx)
	}
	return a.cmdUse(ctx, list[item].Name)
}
