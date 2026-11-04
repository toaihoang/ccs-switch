// Package atomicfile writes files so that readers never see partial content.
package atomicfile

import "os"

// Write writes data to a temporary file next to path and renames it over path,
// so a crash or a full disk never leaves a half-written file behind.
func Write(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".ccs.tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp) // best effort; the rename error is the one to report
		return err
	}
	return nil
}
