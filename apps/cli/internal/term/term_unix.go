//go:build linux || darwin

package term

import (
	"os"
	"syscall"
	"unsafe"
)

func ioctl(f *os.File, req uint, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(req), uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

func getTermios(f *os.File) (*syscall.Termios, error) {
	var t syscall.Termios
	//nolint:gosec // G103: the ioctl fills t through a raw pointer.
	if err := ioctl(f, ioctlGetTermios, unsafe.Pointer(&t)); err != nil {
		return nil, err
	}
	return &t, nil
}

func setTermios(f *os.File, t *syscall.Termios) error {
	//nolint:gosec // G103: the ioctl reads t through a raw pointer.
	return ioctl(f, ioctlSetTermios, unsafe.Pointer(t))
}

func isTerminal(f *os.File) bool {
	_, err := getTermios(f)
	return err == nil
}

// makeRaw turns off line editing, echo and signal keys, and makes each read
// return as soon as one byte is there. Output processing stays on, so "\n"
// still starts a new line at the left edge.
func makeRaw(f *os.File) (func() error, error) {
	old, err := getTermios(f)
	if err != nil {
		return nil, err
	}
	raw := *old
	raw.Iflag &^= syscall.ICRNL | syscall.IXON
	raw.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG | syscall.IEXTEN
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := setTermios(f, &raw); err != nil {
		return nil, err
	}
	return func() error { return setTermios(f, old) }, nil
}

type winsize struct {
	rows, cols, xpixel, ypixel uint16
}

func width(f *os.File) int {
	var ws winsize
	//nolint:gosec // G103: the ioctl fills ws through a raw pointer.
	if err := ioctl(f, syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil {
		return 0
	}
	return int(ws.cols)
}
