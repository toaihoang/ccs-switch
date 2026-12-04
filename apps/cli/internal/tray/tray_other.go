//go:build !windows

package tray

// Supported reports whether this system can show the tray icon.
const Supported = false

// Run reports [ErrUnsupported].
func Run(Options) error { return ErrUnsupported }

// Running is always false here.
func Running() bool { return false }

// Stop does nothing here.
func Stop() error { return nil }

// Start reports [ErrUnsupported].
func Start(string) error { return ErrUnsupported }

// OpenConsole reports [ErrUnsupported].
func OpenConsole(string, ...string) error { return ErrUnsupported }

// Autostart is always false here.
func Autostart() bool { return false }

// SetAutostart reports [ErrUnsupported].
func SetAutostart(string) error { return ErrUnsupported }

// RemoveAutostart does nothing here.
func RemoveAutostart() error { return nil }
