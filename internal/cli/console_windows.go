//go:build windows

package cli

import (
	"os"
	"syscall"
	"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode        = kernel32.NewProc("SetConsoleMode")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

// enableANSI returns false when f is not a console, e.g. when output is redirected.
func enableANSI(f *os.File) bool {
	handle := syscall.Handle(f.Fd())

	var mode uint32
	if err := syscall.GetConsoleMode(handle, &mode); err != nil {
		return false
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}

	ok, _, _ := procSetConsoleMode.Call(uintptr(handle), uintptr(mode|enableVirtualTerminalProcessing))
	return ok != 0
}

// startedByDoubleClick reports whether ccs is the only process in its console,
// which is the case when Explorer opens a new console window for it. A shell
// started from a terminal shares the console with that terminal.
func startedByDoubleClick() bool {
	pids := make([]uint32, 2)
	//nolint:gosec // G103: GetConsoleProcessList needs a raw pointer to pids.
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}
