// Package install puts toa on the current user's PATH without administrator rights.
package install

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"toa/internal/atomicfile"
)

const (
	dirPerm = 0o750
	exePerm = 0o755
)

// Result describes a finished installation.
type Result struct {
	Dir         string
	Exe         string
	PathChanged bool
	OnPath      bool
	StartMenu   bool // A Start menu shortcut was created (Windows).
	AppsList    bool // toa is listed in Settings > Apps (Windows).
}

// Dir returns the per-user install directory.
func Dir() (string, error) {
	return defaultDir()
}

// Exe returns the path of the installed executable, whether or not it exists.
func Exe() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, exeName), nil
}

// IsInstalled reports whether the running executable is the installed copy.
func IsInstalled() bool {
	src, err := currentExe()
	if err != nil {
		return false
	}
	dir, err := Dir()
	if err != nil {
		return false
	}
	return samePath(src, filepath.Join(dir, exeName))
}

// Install copies the running executable into [Dir], adds [Dir] to the user
// PATH and, on Windows, adds a Start menu shortcut and a Settings > Apps entry
// showing version. Running it again updates the installed copy.
func Install(version string) (Result, error) {
	src, err := currentExe()
	if err != nil {
		return Result{}, err
	}
	return From(src, version)
}

// From is [Install] with the executable at src, such as a downloaded
// update, instead of the running one.
func From(src, version string) (Result, error) {
	dir, err := Dir()
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return Result{}, err
	}

	dst := filepath.Join(dir, exeName)
	if !samePath(src, dst) {
		if err := copyExe(src, dst); err != nil {
			return Result{}, err
		}
	}

	changed, err := addToUserPath(dir)
	if err != nil {
		return Result{}, err
	}

	res := Result{Dir: dir, Exe: dst, PathChanged: changed, OnPath: changed || onPath(dir)}
	res.StartMenu, res.AppsList = integrateWithDesktop(dir, dst, version)
	return res, nil
}

// Uninstall undoes [Install]: shortcut, Settings > Apps entry, PATH entry and
// the installed executable.
func Uninstall() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := removeDesktopIntegration(); err != nil {
		return err
	}
	if err := removeFromUserPath(dir); err != nil {
		return err
	}
	return removeInstalled(dir, filepath.Join(dir, exeName), IsInstalled())
}

func currentExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// copyExe moves an existing dst aside first: Windows can rename a running
// executable but cannot overwrite it.
func copyExe(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	old := dst + ".old"
	_ = os.Remove(old)
	if err := os.Rename(dst, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := atomicfile.Write(dst, data, exePerm); err != nil {
		return err
	}
	_ = os.Remove(old) // Fails while the old copy is still running; the next install retries.
	return nil
}
