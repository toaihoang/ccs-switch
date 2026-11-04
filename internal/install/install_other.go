//go:build !windows

package install

import (
	"os"
	"path/filepath"
	"slices"
)

const exeName = "ccs"

func defaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}

// addToUserPath leaves PATH alone: shells configure it, and ~/.local/bin is
// already on PATH in most distributions.
func addToUserPath(string) (bool, error) {
	return false, nil
}

func removeFromUserPath(string) error {
	return nil
}

func onPath(dir string) bool {
	return slices.ContainsFunc(filepath.SplitList(os.Getenv("PATH")), func(e string) bool {
		return samePath(e, dir)
	})
}

// removeInstalled deletes only the executable: ~/.local/bin is shared with other programs.
func removeInstalled(_, exe string, _ bool) error {
	return os.Remove(exe)
}
