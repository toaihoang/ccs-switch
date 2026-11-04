// Package install puts ccs on the current user's PATH without administrator rights.
package install

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"claude-switch/internal/atomicfile"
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
}

// Dir returns the per-user install directory.
func Dir() (string, error) {
	return defaultDir()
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

// Install copies the running executable into [Dir] and adds [Dir] to the user PATH.
// Running it again updates the installed copy.
func Install() (Result, error) {
	src, err := currentExe()
	if err != nil {
		return Result{}, err
	}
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
	return Result{Dir: dir, Exe: dst, PathChanged: changed, OnPath: changed || onPath(dir)}, nil
}

// Uninstall removes [Dir] from the user PATH and deletes the installed executable.
func Uninstall() error {
	dir, err := Dir()
	if err != nil {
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
