// Package atomicfile writes files so that readers never see partial content.
package atomicfile

import "os"

const tempSuffix = ".ccs.tmp"

// Write replaces path through a temp file and rename, so a crash never leaves a partial file.
func Write(path string, data []byte, perm os.FileMode) error {
	tmp := path + tempSuffix
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
