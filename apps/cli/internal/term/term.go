// Package term reads single key presses from a terminal: it switches the
// terminal out of line mode, so keys arrive as they are pressed and are not
// echoed, and tells how wide the terminal is.
package term

import (
	"errors"
	"os"
)

// ErrUnsupported means this system has no raw terminal support in toa.
var ErrUnsupported = errors.New("raw terminal input is not supported on this system")

// IsTerminal reports whether f is an interactive terminal.
func IsTerminal(f *os.File) bool {
	return isTerminal(f)
}

// MakeRaw switches the terminal f to read key by key without echo, with
// Ctrl+C delivered as a key rather than a signal. The returned function puts
// the terminal back as it was; call it before reading lines again.
func MakeRaw(f *os.File) (restore func() error, err error) {
	return makeRaw(f)
}

// Width returns the number of columns of the terminal f, or 0 if unknown.
func Width(f *os.File) int {
	return width(f)
}
