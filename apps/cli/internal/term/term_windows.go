//go:build windows

package term

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	enableProcessedInput       = 0x0001
	enableLineInput            = 0x0002
	enableEchoInput            = 0x0004
	enableVirtualTerminalInput = 0x0200
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

func isTerminal(f *os.File) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(f.Fd()), &mode) == nil
}

func setMode(h syscall.Handle, mode uint32) error {
	if ok, _, err := procSetConsoleMode.Call(uintptr(h), uintptr(mode)); ok == 0 {
		return err
	}
	return nil
}

// makeRaw turns off line input, echo and Ctrl+C handling, and asks the
// console for arrow keys as the same escape sequences other terminals send.
func makeRaw(f *os.File) (func() error, error) {
	h := syscall.Handle(f.Fd())
	var old uint32
	if err := syscall.GetConsoleMode(h, &old); err != nil {
		return nil, err
	}
	raw := old&^(enableProcessedInput|enableLineInput|enableEchoInput) | enableVirtualTerminalInput
	if err := setMode(h, raw); err != nil {
		return nil, err
	}
	return func() error { return setMode(h, old) }, nil
}

// consoleScreenBufferInfo mirrors CONSOLE_SCREEN_BUFFER_INFO.
type consoleScreenBufferInfo struct {
	size, cursor                    [2]int16
	attributes                      uint16
	left, top, right, bottom        int16
	maxWindowWidth, maxWindowHeight int16
}

func width(f *os.File) int {
	var info consoleScreenBufferInfo
	//nolint:gosec // G103: GetConsoleScreenBufferInfo fills info through a raw pointer.
	ok, _, _ := procGetConsoleScreenBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0
	}
	return int(info.right-info.left) + 1
}
