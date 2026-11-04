//go:build !windows

package cli

import "os"

// enableANSI reports whether f is a terminal; Unix terminals understand escape codes already.
func enableANSI(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
