//go:build windows

package tray

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// Supported reports whether this system can show the tray icon.
const Supported = true

const (
	className = "ToaTrayWindow"

	wmDestroy  = 0x0002
	wmClose    = 0x0010
	wmNull     = 0x0000
	wmTimer    = 0x0113
	wmLButton  = 0x0202 // WM_LBUTTONUP.
	wmRButton  = 0x0205 // WM_RBUTTONUP.
	wmApp      = 0x8000
	wmTrayIcon = wmApp + 1 // The icon's mouse messages.
	wmClicked  = wmApp + 2 // A menu action finished; update the tooltip.

	nimAdd     = 0
	nimModify  = 1
	nimDelete  = 2
	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4

	mfString    = 0x0
	mfGrayed    = 0x1
	mfChecked   = 0x8
	mfSeparator = 0x800

	tpmRightButton = 0x2
	tpmBottomAlign = 0x20
	tpmNoNotify    = 0x80
	tpmReturnCmd   = 0x100

	smCxSmIcon = 49
	timerID    = 1

	createNoWindow   = 0x08000000
	createNewConsole = 0x00000010
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procSetTimer               = user32.NewProc("SetTimer")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	procCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = gdi32.NewProc("CreateBitmap")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procRegSetValueExW         = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW        = advapi32.NewProc("RegDeleteValueW")
)

type point struct{ x, y int32 }

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSm     uintptr
}

type guid struct {
	data1        uint32
	data2, data3 uint16
	data4        [8]byte
}

// notifyIconData mirrors NOTIFYICONDATAW.
type notifyIconData struct {
	size            uint32
	wnd             uintptr
	id              uint32
	flags           uint32
	callbackMessage uint32
	icon            uintptr
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	version         uint32
	infoTitle       [64]uint16
	infoFlags       uint32
	guidItem        guid
	balloonIcon     uintptr
}

type bitmapInfoHeader struct {
	size          uint32
	width         int32
	height        int32
	planes        uint16
	bitCount      uint16
	compression   uint32
	sizeImage     uint32
	xPelsPerMeter int32
	yPelsPerMeter int32
	clrUsed       uint32
	clrImportant  uint32
}

type iconInfo struct {
	isIcon   int32
	xHotspot uint32
	yHotspot uint32
	mask     uintptr
	color    uintptr
}

// icon is the running tray icon; there is one per process.
type icon struct {
	opts           Options
	hwnd           uintptr
	hicon          uintptr
	taskbarCreated uint32
}

var current *icon

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// Run shows the icon and handles it until it is closed, from its menu or by
// [Stop]. It returns [ErrRunning] if another toa icon is shown.
func Run(opts Options) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if Running() {
		return ErrRunning
	}
	_, _, _ = procSetProcessDPIAware.Call() // Crisp icon and menu on scaled screens.

	inst, _, _ := procGetModuleHandleW.Call(0)
	wc := wndClassEx{
		wndProc:   syscall.NewCallback(wndProc),
		instance:  inst,
		className: utf16Ptr(className),
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	//nolint:gosec // G103: Win32 takes the class through a raw pointer.
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return err
	}
	hwnd, _, err := procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(utf16Ptr(className))), //nolint:gosec // G103: Win32 string.
		uintptr(unsafe.Pointer(utf16Ptr("Toa"))),     //nolint:gosec // G103: Win32 string.
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return err
	}

	size, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	hicon, err := makeIcon(max(int(size), 16))
	if err != nil {
		return err
	}
	defer procDestroyIcon.Call(hicon) //nolint:errcheck // Nothing to do about a failed cleanup.

	taskbar, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated")))) //nolint:gosec // G103: Win32 string.
	current = &icon{opts: opts, hwnd: hwnd, hicon: hicon, taskbarCreated: uint32(taskbar)}                //nolint:gosec // G115: message ids are 16-bit.
	// At sign-in the taskbar may not be there yet; TaskbarCreated adds it then.
	current.notify(nimAdd)

	every := opts.Every
	if every <= 0 {
		every = time.Minute
	}
	_, _, _ = procSetTimer.Call(hwnd, timerID, uintptr(every.Milliseconds())) //nolint:gosec // G115: a positive number of milliseconds.

	var m msg
	for {
		//nolint:gosec // G103: Win32 fills m through a raw pointer.
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { //nolint:gosec // G115: GetMessage returns -1, 0 or 1.
			return nil
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m))) //nolint:gosec // G103: Win32 message.
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m))) //nolint:gosec // G103: Win32 message.
	}
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	t := current
	if t == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return r
	}
	switch uint32(message) { //nolint:gosec // G115: message ids are 32-bit.
	case wmTrayIcon:
		if l := lParam & 0xffff; l == wmLButton || l == wmRButton {
			t.showMenu()
		}
		return 0
	case wmTimer, wmClicked:
		t.notify(nimModify)
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		t.notify(nimDelete)
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case t.taskbarCreated:
		t.notify(nimAdd)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

// notify adds, updates or removes the icon, with a fresh tooltip.
func (t *icon) notify(action uintptr) {
	nid := notifyIconData{wnd: t.hwnd, id: 1}
	nid.size = uint32(unsafe.Sizeof(nid))
	if action != nimDelete {
		nid.flags = nifMessage | nifIcon | nifTip
		nid.callbackMessage = wmTrayIcon
		nid.icon = t.hicon
		tip := "Toa"
		if t.opts.Tooltip != nil {
			tip = t.opts.Tooltip()
		}
		copy(nid.tip[:len(nid.tip)-1], utf16.Encode([]rune(tip)))
	}
	_, _, _ = procShellNotifyIconW.Call(action, uintptr(unsafe.Pointer(&nid))) //nolint:gosec // G103: Win32 struct.
}

func (t *icon) showMenu() {
	if t.opts.Menu == nil {
		return
	}
	items := t.opts.Menu()
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu) //nolint:errcheck // Nothing to do about a failed cleanup.

	for i := range items {
		it := &items[i]
		if it.Separator {
			_, _, _ = procAppendMenuW.Call(menu, mfSeparator, 0, 0)
			continue
		}
		flags := uintptr(mfString)
		if it.Checked {
			flags |= mfChecked
		}
		if it.Disabled {
			flags |= mfGrayed
		}
		// "&" marks a keyboard shortcut in a menu; "&&" is a plain one.
		title := strings.ReplaceAll(it.Title, "&", "&&")
		_, _, _ = procAppendMenuW.Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(utf16Ptr(title)))) //nolint:gosec // G103: Win32 string.
	}

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))) //nolint:gosec // G103: Win32 fills pt.
	// Without this the menu stays open when the user clicks elsewhere.
	_, _, _ = procSetForegroundWindow.Call(t.hwnd)
	//nolint:gosec // G115: Win32 takes screen coordinates, which may be negative, as int.
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmNoNotify|tpmRightButton|tpmBottomAlign,
		uintptr(pt.x), uintptr(pt.y), 0, t.hwnd, 0)
	_, _, _ = procPostMessageW.Call(t.hwnd, wmNull, 0, 0)

	if cmd == 0 || int(cmd) > len(items) {
		return
	}
	it := items[cmd-1]
	switch {
	case it.Quit:
		_, _, _ = procPostMessageW.Call(t.hwnd, wmClose, 0, 0)
	case it.OnClick != nil:
		go func() {
			it.OnClick()
			_, _, _ = procPostMessageW.Call(t.hwnd, wmClicked, 0, 0)
		}()
	}
}

// makeIcon turns the logo into an icon handle.
func makeIcon(size int) (uintptr, error) {
	img := Icon(size)
	bi := bitmapInfoHeader{width: int32(size), height: -int32(size), planes: 1, bitCount: 32} //nolint:gosec // G115: a small icon size.
	bi.size = uint32(unsafe.Sizeof(bi))

	dc, _, _ := procGetDC.Call(0)
	var bits unsafe.Pointer
	//nolint:gosec // G103: Win32 returns the pixels through a raw pointer.
	color, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	_, _, _ = procReleaseDC.Call(0, dc)
	if color == 0 {
		return 0, err
	}
	defer procDeleteObject.Call(color) //nolint:errcheck // Nothing to do about a failed cleanup.

	px := unsafe.Slice((*byte)(bits), size*size*4) //nolint:gosec // G103: the pixels Windows allocated for the bitmap.
	// RGBA to the BGRA Windows wants.
	for i := 0; i < len(img.Pix); i += 4 {
		px[i], px[i+1], px[i+2], px[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}

	mask, _, err := procCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, 0)
	if mask == 0 {
		return 0, err
	}
	defer procDeleteObject.Call(mask) //nolint:errcheck // Nothing to do about a failed cleanup.

	ii := iconInfo{isIcon: 1, mask: mask, color: color}
	h, _, err := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii))) //nolint:gosec // G103: Win32 struct.
	if h == 0 {
		return 0, err
	}
	return h, nil
}

func findWindow() uintptr {
	h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(utf16Ptr(className))), 0) //nolint:gosec // G103: Win32 string.
	return h
}

// Running reports whether a toa tray icon is shown in this session.
func Running() bool {
	return findWindow() != 0
}

// Stop closes the running icon, if any, and waits until its process let go
// of it, so the executable can then be replaced or deleted.
func Stop() error {
	h := findWindow()
	if h == 0 {
		return nil
	}
	_, _, _ = procPostMessageW.Call(h, wmClose, 0, 0)
	for range 50 {
		if !Running() {
			// The window is gone just before the process exits.
			time.Sleep(200 * time.Millisecond)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("the tray icon did not close")
}

// Start runs exe in the background to show the icon, without a window.
func Start(exe string) error {
	cmd := exec.Command(exe, "tray", RunFlag)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// OpenConsole runs exe with args in a new console window, as the Start menu
// shortcut does, so toa pauses before the window closes.
//
// It calls CreateProcess itself: os/exec always hands the child standard
// handles, the null device when none are set, so toa would read no keys and
// print nothing in the new window, and close it at once. Without them the
// child uses the keyboard and screen of its new console.
func OpenConsole(exe string, args ...string) error {
	words := []string{syscall.EscapeArg(exe)}
	for _, a := range args {
		words = append(words, syscall.EscapeArg(a))
	}
	cmdLine, err := syscall.UTF16PtrFromString(strings.Join(words, " "))
	if err != nil {
		return err
	}
	si := syscall.StartupInfo{}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	if err := syscall.CreateProcess(nil, cmdLine, nil, nil, false,
		createNewConsole, nil, nil, &si, &pi); err != nil {
		return err
	}
	_ = syscall.CloseHandle(pi.Thread)
	return syscall.CloseHandle(pi.Process)
}

const (
	runKey     = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue   = "Toa"
	regSZ      = 1
	keySetVal  = 0x0002
	keyQuery   = 0x0001
	errNoValue = syscall.ERROR_FILE_NOT_FOUND
)

// autostartCommand starts the icon at sign-in through a console that never
// shows, since toa is a console program.
func autostartCommand(exe string) string {
	conhost := filepath.Join(os.Getenv("SystemRoot"), "System32", "conhost.exe")
	return `"` + conhost + `" --headless "` + exe + `" tray ` + RunFlag
}

func openRunKey(access uint32) (syscall.Handle, error) {
	var k syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, utf16Ptr(runKey), 0, access, &k)
	return k, err
}

// Autostart reports whether the icon starts when the user signs in.
func Autostart() bool {
	k, err := openRunKey(keyQuery)
	if err != nil {
		return false
	}
	defer syscall.RegCloseKey(k) //nolint:errcheck // Read only.
	var typ, n uint32
	return syscall.RegQueryValueEx(k, utf16Ptr(runValue), nil, &typ, nil, &n) == nil
}

// SetAutostart makes exe show the icon when the user signs in.
func SetAutostart(exe string) error {
	k, err := openRunKey(keySetVal)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(k) //nolint:errcheck // The value is written or not by then.
	data := utf16.Encode([]rune(autostartCommand(exe) + "\x00"))
	r, _, _ := procRegSetValueExW.Call(uintptr(k), uintptr(unsafe.Pointer(utf16Ptr(runValue))), 0, regSZ, //nolint:gosec // G103: Win32 string.
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2)) //nolint:gosec // G103: Win32 data.
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

// RemoveAutostart stops the icon from starting when the user signs in.
func RemoveAutostart() error {
	k, err := openRunKey(keySetVal)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(k)                                                                 //nolint:errcheck // The value is deleted or not by then.
	r, _, _ := procRegDeleteValueW.Call(uintptr(k), uintptr(unsafe.Pointer(utf16Ptr(runValue)))) //nolint:gosec // G103: Win32 string.
	if r != 0 && syscall.Errno(r) != errNoValue {
		return syscall.Errno(r)
	}
	return nil
}
