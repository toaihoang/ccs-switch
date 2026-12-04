package term

import "unicode/utf8"

// KeyCode names a key that is not a character.
type KeyCode int

// The keys toa reacts to; KeyRune is a character, in Key.Rune.
const (
	KeyRune KeyCode = iota
	KeyUp
	KeyDown
	KeyHome
	KeyEnd
	KeyEnter
	KeyBackspace
	KeyEscape
	KeyInterrupt // Ctrl+C.
	KeyEOF       // Ctrl+D, or Ctrl+Z on Windows.
	KeyClear     // Ctrl+U: clear what was typed.
)

// Key is one key press.
type Key struct {
	Code KeyCode
	Rune rune
}

// ParseKeys decodes what one read from a raw terminal returned. Arrow keys
// arrive as escape sequences ("\x1b[A"); a lone escape byte is the Esc key.
// Unknown sequences and control bytes are dropped.
func ParseKeys(b []byte) []Key {
	var keys []Key
	for len(b) > 0 {
		k, n := nextKey(b)
		if k != nil {
			keys = append(keys, *k)
		}
		b = b[n:]
	}
	return keys
}

func nextKey(b []byte) (*Key, int) {
	code := func(c KeyCode) *Key { return &Key{Code: c} }
	switch b[0] {
	case '\r', '\n':
		return code(KeyEnter), 1
	case 0x7f, 0x08:
		return code(KeyBackspace), 1
	case 0x03:
		return code(KeyInterrupt), 1
	case 0x04, 0x1a:
		return code(KeyEOF), 1
	case 0x15:
		return code(KeyClear), 1
	case 0x10: // Ctrl+P.
		return code(KeyUp), 1
	case 0x0e: // Ctrl+N.
		return code(KeyDown), 1
	case 0x1b:
		return escape(b)
	}
	if b[0] < 0x20 {
		return nil, 1
	}
	r, n := utf8.DecodeRune(b)
	if r == utf8.RuneError {
		return nil, n
	}
	return &Key{Code: KeyRune, Rune: r}, n
}

// escapeCodes are the sequences after "ESC [" or "ESC O" that toa knows.
var escapeCodes = map[string]KeyCode{
	"A": KeyUp, "B": KeyDown, "H": KeyHome, "F": KeyEnd,
	"1~": KeyHome, "7~": KeyHome, "4~": KeyEnd, "8~": KeyEnd,
}

// escape decodes "ESC [ params final" and "ESC O final".
func escape(b []byte) (*Key, int) {
	if len(b) == 1 || (b[1] != '[' && b[1] != 'O') {
		return &Key{Code: KeyEscape}, 1
	}
	end := 2
	for end < len(b) && (b[end] < 0x40 || b[end] > 0x7e) {
		end++
	}
	if end == len(b) {
		return nil, len(b) // Cut off; drop it.
	}
	if c, ok := escapeCodes[string(b[2:end+1])]; ok {
		return &Key{Code: c}, end + 1
	}
	return nil, end + 1
}
