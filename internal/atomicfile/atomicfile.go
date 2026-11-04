// Package atomicfile writes files so that readers never see partial content.
package atomicfile

import "os"

// tempSuffix marks the temporary file written next to the target.
const tempSuffix = ".ccs.tmp"

// Write writes data to a temporary file next to path and renames it over
// path, so a crash or a full disk never leaves a half-written file behind.
func Write(path string, data []byte, perm os.FileMode) error {
	tmp := path + tempSuffix
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp) // Best effort: the rename error is the one to report.
		return err
	}
	return nil
}
