package term

import (
	"reflect"
	"testing"
)

func TestParseKeys(t *testing.T) {
	r := func(c rune) Key { return Key{Code: KeyRune, Rune: c} }
	k := func(c KeyCode) Key { return Key{Code: c} }
	tests := []struct {
		in   string
		want []Key
	}{
		{"\x1b[A\x1b[B\x1bOA\x1bOB", []Key{k(KeyUp), k(KeyDown), k(KeyUp), k(KeyDown)}},
		{"\x1b[H\x1b[F\x1b[1~\x1b[4~", []Key{k(KeyHome), k(KeyEnd), k(KeyHome), k(KeyEnd)}},
		{"\x1b", []Key{k(KeyEscape)}},
		{"\x1bx", []Key{k(KeyEscape), r('x')}},
		{"r1\r", []Key{r('r'), r('1'), k(KeyEnter)}},
		{"\n\x7f\x08", []Key{k(KeyEnter), k(KeyBackspace), k(KeyBackspace)}},
		{"\x03\x04\x1a\x15", []Key{k(KeyInterrupt), k(KeyEOF), k(KeyEOF), k(KeyClear)}},
		{"\x10\x0e", []Key{k(KeyUp), k(KeyDown)}},
		{"Đô", []Key{r('Đ'), r('ô')}},
		{"\x1b[1;5C\x1b[200~a", []Key{r('a')}}, // Unknown sequences are dropped.
		{"\x1b[", nil},                         // Cut off.
		{"\x01\t", nil},                        // Other control keys.
	}
	for _, tt := range tests {
		if got := ParseKeys([]byte(tt.in)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ParseKeys(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
