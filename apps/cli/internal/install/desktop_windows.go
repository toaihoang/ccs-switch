//go:build windows

package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	appName      = "Toa"
	publisher    = "TH Technology"
	homepage     = "https://github.com/toaihoang/ccs-switch"
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\Toa`

	regDWORD = 4
)

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	procRegDeleteKeyW   = advapi32.NewProc("RegDeleteKeyW")
)

// integrateWithDesktop adds a Start menu shortcut and an entry in Settings >
// Apps. Both are conveniences, so failures are reported as false rather than
// failing an install that already works from the terminal.
func integrateWithDesktop(dir, exe, version string) (startMenu, appsList bool) {
	if lnk, err := startMenuShortcut(); err == nil && os.MkdirAll(filepath.Dir(lnk), dirPerm) == nil {
		startMenu = createShortcut(lnk, exe, dir) == nil
	}
	appsList = registerApp(dir, exe, strings.TrimPrefix(version, "v")) == nil
	return startMenu, appsList
}

func removeDesktopIntegration() error {
	if lnk, err := startMenuShortcut(); err == nil {
		if err := os.Remove(lnk); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return unregisterApp()
}

func startMenuShortcut() (string, error) {
	appData, err := os.UserConfigDir() // %APPDATA% on Windows.
	if err != nil {
		return "", err
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk"), nil
}

// createShortcut uses the WScript.Shell COM object through PowerShell, the
// only way to write a .lnk file without a cgo or third-party dependency.
// Paths travel in environment variables, so they are never parsed as script.
func createShortcut(lnk, target, dir string) error {
	const script = `$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:TOA_LNK); ` +
		`$s.TargetPath = $env:TOA_TARGET; $s.WorkingDirectory = $env:TOA_DIR; ` +
		`$s.Description = 'Switch Claude Code accounts'; $s.Save()`

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Env = append(os.Environ(), "TOA_LNK="+lnk, "TOA_TARGET="+target, "TOA_DIR="+dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create shortcut: %w: %s", err, out)
	}
	return nil
}

// registerApp lists toa in Settings > Apps for the current user, so it can be
// uninstalled like any other application.
func registerApp(dir, exe, version string) error {
	key, err := createKey(uninstallKey)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key) //nolint:errcheck // Writes below report their own errors.

	size := uint32(0)
	if info, err := os.Stat(exe); err == nil {
		size = uint32(info.Size() / 1024) //nolint:gosec // G115: a 3 MB file cannot overflow uint32 KB.
	}

	values := [][2]string{
		{"DisplayName", appName},
		{"DisplayVersion", version},
		{"Publisher", publisher},
		{"URLInfoAbout", homepage},
		{"InstallLocation", dir},
		{"DisplayIcon", exe},
		{"UninstallString", `"` + exe + `" uninstall`},
	}
	for _, s := range values {
		if err := setString(key, s[0], s[1]); err != nil {
			return err
		}
	}
	for name, value := range map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": size} {
		if err := setDWORD(key, name, value); err != nil {
			return err
		}
	}
	return nil
}

func unregisterApp() error {
	path, err := syscall.UTF16PtrFromString(uninstallKey)
	if err != nil {
		return err
	}
	//nolint:gosec // G103: RegDeleteKeyW needs a raw pointer to path.
	ret, _, _ := procRegDeleteKeyW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(path)))
	if ret == 0 || syscall.Errno(ret) == syscall.ERROR_FILE_NOT_FOUND {
		return nil
	}
	return syscall.Errno(ret)
}

func createKey(path string) (syscall.Handle, error) {
	subkey, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	//nolint:gosec // G103: RegCreateKeyExW needs raw pointers.
	ret, _, _ := procRegCreateKeyExW.Call(
		uintptr(syscall.HKEY_CURRENT_USER),
		uintptr(unsafe.Pointer(subkey)),
		0, 0, 0,
		uintptr(syscall.KEY_SET_VALUE|syscall.KEY_QUERY_VALUE),
		0,
		uintptr(unsafe.Pointer(&key)),
		0,
	)
	if ret != 0 {
		return 0, syscall.Errno(ret)
	}
	return key, nil
}

func setString(key syscall.Handle, name, value string) error {
	data, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	//nolint:gosec // G103: the registry API needs a raw pointer to data.
	return setValue(key, name, syscall.REG_SZ, unsafe.Pointer(&data[0]), len(data)*2)
}

func setDWORD(key syscall.Handle, name string, value uint32) error {
	//nolint:gosec // G103: the registry API needs a raw pointer to value.
	return setValue(key, name, regDWORD, unsafe.Pointer(&value), 4)
}

func setValue(key syscall.Handle, name string, kind uint32, data unsafe.Pointer, size int) error {
	n, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	//nolint:gosec // G103: the registry API needs raw pointers.
	ret, _, _ := procRegSetValueExW.Call(uintptr(key), uintptr(unsafe.Pointer(n)), 0, uintptr(kind), uintptr(data), uintptr(size))
	if ret != 0 {
		return syscall.Errno(ret)
	}
	return nil
}
