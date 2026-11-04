//go:build windows

package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	exeName = "ccs.exe"

	hwndBroadcast    = 0xFFFF
	wmSettingChange  = 0x001A
	smtoAbortIfHung  = 0x0002
	broadcastTimeout = 5000 // Milliseconds.
	createNoWindow   = 0x08000000
)

var (
	procRegSetValueExW      = syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetValueExW")
	procSendMessageTimeoutW = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")
)

func defaultDir() (string, error) {
	local, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows.
	if err != nil {
		return "", err
	}
	return filepath.Join(local, "Programs", "ccs"), nil
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func addToUserPath(dir string) (bool, error) {
	list, kind, err := readUserPath()
	if err != nil {
		return false, err
	}
	updated, changed := addPathEntry(list, dir)
	if !changed {
		return false, nil
	}
	return true, writeUserPath(updated, kind)
}

func removeFromUserPath(dir string) error {
	list, kind, err := readUserPath()
	if err != nil {
		return err
	}
	updated, changed := removePathEntry(list, dir)
	if !changed {
		return nil
	}
	return writeUserPath(updated, kind)
}

func onPath(dir string) bool {
	list, _, err := readUserPath()
	if err != nil {
		return false
	}
	_, changed := addPathEntry(list, dir)
	return !changed
}

// removeInstalled deletes the install directory. A running executable cannot
// delete itself on Windows, so in that case a hidden cmd.exe removes the
// directory after this process has exited.
func removeInstalled(dir, _ string, running bool) error {
	if !running {
		return os.RemoveAll(dir)
	}

	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// Raw command line: cmd.exe does not follow the quoting rules exec uses.
		// dir comes from %LOCALAPPDATA%, and Windows paths cannot contain quotes.
		CmdLine:       `cmd.exe /c ping -n 3 127.0.0.1 >nul & rd /s /q "` + dir + `"`,
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd.Start()
}

// addPathEntry and removePathEntry follow Windows rules: entries compare
// case-insensitively and ignore a trailing backslash.
func addPathEntry(list, dir string) (string, bool) {
	entries := splitPath(list)
	for _, e := range entries {
		if samePathEntry(e, dir) {
			return list, false
		}
	}
	return strings.Join(append(entries, dir), ";"), true
}

func removePathEntry(list, dir string) (string, bool) {
	entries := splitPath(list)
	kept := make([]string, 0, len(entries))
	for _, e := range entries {
		if !samePathEntry(e, dir) {
			kept = append(kept, e)
		}
	}
	if len(kept) == len(entries) {
		return list, false
	}
	return strings.Join(kept, ";"), true
}

func splitPath(list string) []string {
	var entries []string
	for _, e := range strings.Split(list, ";") {
		if e != "" {
			entries = append(entries, e)
		}
	}
	return entries
}

func samePathEntry(a, b string) bool {
	return strings.EqualFold(strings.TrimRight(a, `\/`), strings.TrimRight(b, `\/`))
}

// readUserPath returns HKCU\Environment\Path unexpanded, with its registry type,
// so entries like %USERPROFILE%\bin keep working after a rewrite.
func readUserPath() (string, uint32, error) {
	key, err := openEnvironmentKey(syscall.KEY_QUERY_VALUE)
	if err != nil {
		return "", 0, err
	}
	defer syscall.RegCloseKey(key) //nolint:errcheck // Closing a read-only key cannot lose data.

	name, err := syscall.UTF16PtrFromString("Path")
	if err != nil {
		return "", 0, err
	}

	var kind, size uint32
	err = syscall.RegQueryValueEx(key, name, nil, &kind, nil, &size)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return "", syscall.REG_EXPAND_SZ, nil
	}
	if err != nil {
		return "", 0, err
	}

	buf := make([]uint16, size/2+1)
	//nolint:gosec // G103: the registry API needs a raw pointer to buf.
	if err := syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", 0, err
	}
	if kind != syscall.REG_SZ && kind != syscall.REG_EXPAND_SZ {
		kind = syscall.REG_EXPAND_SZ
	}
	return syscall.UTF16ToString(buf), kind, nil
}

func writeUserPath(list string, kind uint32) error {
	key, err := openEnvironmentKey(syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key) //nolint:errcheck // RegSetValueEx below reports write errors.

	name, err := syscall.UTF16PtrFromString("Path")
	if err != nil {
		return err
	}
	data, err := syscall.UTF16FromString(list)
	if err != nil {
		return err
	}

	//nolint:gosec // G103: the registry API needs raw pointers to name and data.
	ret, _, _ := procRegSetValueExW.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(kind),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)*2),
	)
	if ret != 0 {
		return syscall.Errno(ret)
	}

	broadcastEnvironmentChange()
	return nil
}

func openEnvironmentKey(access uint32) (syscall.Handle, error) {
	subkey, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	err = syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, subkey, 0, access, &key)
	return key, err
}

// broadcastEnvironmentChange tells Explorer to reload the environment, so
// terminals opened afterwards see the new PATH without signing out.
func broadcastEnvironmentChange() {
	param, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	var result uintptr
	//nolint:gosec // G103: SendMessageTimeoutW needs raw pointers.
	_, _, _ = procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(param)),
		smtoAbortIfHung,
		broadcastTimeout,
		uintptr(unsafe.Pointer(&result)),
	)
}
