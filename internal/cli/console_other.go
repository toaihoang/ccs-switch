//go:build !windows

package cli

import "os"

func enableANSI(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func startedByDoubleClick() bool {
	return false
}
