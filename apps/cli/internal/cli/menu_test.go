package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"toa/internal/profile"
	"toa/internal/term"
)

// fakeKeys plays back what a terminal would give, one read at a time, then
// reports the end of input.
type fakeKeys struct {
	reads  []string
	closed bool
}

func (f *fakeKeys) ReadKeys() ([]term.Key, error) {
	if len(f.reads) == 0 {
		return nil, io.EOF
	}
	r := f.reads[0]
	f.reads = f.reads[1:]
	return term.ParseKeys([]byte(r)), nil
}

func (f *fakeKeys) Width() int   { return 0 }
func (f *fakeKeys) Close() error { f.closed = true; return nil }

// menuApp saves alice and bob, with bob signed in, and plays reads to the menu.
func menuApp(t *testing.T, reads ...string) (*App, *fakeKeys, *bytes.Buffer) {
	t.Helper()
	a, out := newTestApp(t, "")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")
	out.Reset()

	keys := &fakeKeys{reads: reads}
	a.openKeys = func() (keyReader, error) { return keys, nil }
	return a, keys, out
}

func TestArrowMenu(t *testing.T) {
	tests := []struct {
		name  string
		reads []string
		want  string // The account signed in afterwards.
	}{
		{"up from the account in use", []string{"\x1b[A", "\r"}, "alice@example.com"},
		{"down wraps past the add line", []string{"\x1b[B", "\x1b[B", "\r"}, "alice@example.com"},
		{"a digit picks the row", []string{"1", "\r"}, "alice@example.com"},
		{"filter", []string{"a", "l", "i", "\r"}, "alice@example.com"},
		{"filter by email in one read", []string{"alice@\r"}, "alice@example.com"},
		{"enter on the account in use", []string{"\r"}, "bob@example.com"},
		{"escape closes", []string{"\x1b[A", "\x1b"}, "bob@example.com"},
		{"ctrl+c closes", []string{"\x1b[A\x03"}, "bob@example.com"},
		{"end of input closes", []string{"\x1b[A"}, "bob@example.com"},
		{"no match, then clear and close", []string{"zzz", "\r", "\x1b", "\x1b"}, "bob@example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, keys, _ := menuApp(t, tt.reads...)
			mustRun(t, a)
			if got := liveEmail(t, a); got != tt.want {
				t.Errorf("signed in as %s, want %s", got, tt.want)
			}
			if !keys.closed {
				t.Error("the terminal was not put back in line mode")
			}
		})
	}
}

func TestArrowMenuScreen(t *testing.T) {
	a, _, out := menuApp(t, "z", "z", "z", "\x1b", "\x1b")
	mustRun(t, a)
	s := out.String()

	for _, want := range []string{
		hideCursor, showCursor, selectMark + " ",
		"+  Add an account", "↑↓ move · Enter switch", // The menu.
		"Filter: zzz", "No account matches", // While filtering.
		"\r\x1b[", "A\x1b[J", // Redrawn in place.
	} {
		if !strings.Contains(s, want) {
			t.Errorf("menu output lacks %q:\n%q", want, s)
		}
	}
	if strings.Contains(s, "Type a number") {
		t.Error("the numbered prompt was shown too")
	}
	// The last frame is the plain table: no selection and no keys.
	last := s[strings.LastIndex(s, "\x1b[J"):]
	if strings.Contains(last, selectMark) || strings.Contains(last, "Add an account") || !strings.Contains(last, "alice") {
		t.Errorf("final frame = %q", last)
	}
}

func TestArrowMenuFallsBackToNumbers(t *testing.T) {
	a, _ := newTestApp(t, "1\n")
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")
	login(t, a, "uuid-b", "bob@example.com", "refB")
	mustRun(t, a, "add")
	a.openKeys = func() (keyReader, error) { return nil, errors.New("not a terminal") }

	mustRun(t, a)
	if got := liveEmail(t, a); got != "alice@example.com" {
		t.Errorf("signed in as %s, want alice@example.com", got)
	}
}

func TestPicker(t *testing.T) {
	list := []profile.Profile{{Name: "dev"}, {Name: "me", Label: "Cá nhân"}, {Name: "r1"}}
	list[0].Account.Email = "dev@r1concepts.com"
	key := func(c term.KeyCode) term.Key { return term.Key{Code: c} }
	typeText := func(p *picker, s string) {
		for _, r := range s {
			if _, done := p.handle(term.Key{Code: term.KeyRune, Rune: r}); done {
				t.Fatalf("typing %q ended the menu", s)
			}
		}
	}

	p := newPicker(list, 2)
	if got := p.selected(); got != 2 {
		t.Fatalf("starts on %d, want the account in use", got)
	}
	p.handle(key(term.KeyDown))
	if got := p.selected(); got != pickAdd {
		t.Errorf("after the last account: %d, want the add line", got)
	}
	p.handle(key(term.KeyDown))
	if got := p.selected(); got != 0 {
		t.Errorf("down from the add line: %d, want to wrap to the top", got)
	}
	p.handle(key(term.KeyEnd))
	if item, done := p.handle(key(term.KeyEnter)); !done || item != pickAdd {
		t.Errorf("enter on the add line = %d, %v", item, done)
	}

	// "r1" filters both dev (by its email) and r1; the digit is text here.
	typeText(p, "r1")
	if got := p.visible(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Errorf("filter r1 shows %v", got)
	}
	p.handle(key(term.KeyDown))
	if got := p.selected(); got != 2 {
		t.Errorf("selected %d, want r1", got)
	}
	typeText(p, " ")
	if got := p.selected(); got != 2 {
		t.Errorf("a trailing space changed the selection to %d", got)
	}
	p.handle(key(term.KeyClear))
	if got := p.selected(); got != 2 || len(p.filter) != 0 {
		t.Errorf("after clearing: selected %d, filter %q", got, string(p.filter))
	}

	typeText(p, "CÁ")
	if got := p.visible(); len(got) != 1 || got[0] != 1 {
		t.Errorf("filter by label shows %v", got)
	}
	p.handle(key(term.KeyBackspace))
	p.handle(key(term.KeyBackspace))
	if len(p.filter) != 0 || len(p.visible()) != 4 {
		t.Errorf("after backspace: filter %q, %d lines", string(p.filter), len(p.visible()))
	}

	if item, done := p.handle(term.Key{Code: term.KeyRune, Rune: '+'}); !done || item != pickAdd {
		t.Errorf("+ = %d, %v; want the add line", item, done)
	}
	typeText(p, "9") // There is no row 9, so it filters.
	if string(p.filter) != "9" || p.selected() != pickNone {
		t.Errorf("9: filter %q, selected %d", string(p.filter), p.selected())
	}
}

func TestScreenLinesAndStripStyles(t *testing.T) {
	for _, tt := range []struct{ n, width, want int }{{10, 0, 1}, {0, 80, 1}, {80, 80, 1}, {81, 80, 2}, {200, 80, 3}} {
		if got := screenLines(tt.n, tt.width); got != tt.want {
			t.Errorf("screenLines(%d, %d) = %d, want %d", tt.n, tt.width, got, tt.want)
		}
	}
	if got := stripStyles("\x1b[33m!\x1b[0m dev: \x1b[1;36mx\x1b[0m"); got != "! dev: x" {
		t.Errorf("stripStyles = %q", got)
	}
}
