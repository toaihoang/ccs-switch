// Package tray shows toa in the Windows notification area: an icon with a
// tooltip, and a menu built afresh each time it opens. It also starts and
// stops that icon process and registers it to start when the user signs in.
package tray

import (
	"errors"
	"time"
)

// ErrUnsupported means this system has no tray icon in toa.
var ErrUnsupported = errors.New("the tray icon is only available on Windows")

// ErrRunning means another toa tray icon is already shown.
var ErrRunning = errors.New("the tray icon is already running")

// RunFlag is the argument of 'toa tray' for the process that shows the icon.
const RunFlag = "--run"

// Item is one line of the menu.
type Item struct {
	Title     string
	Checked   bool
	Disabled  bool
	Separator bool
	// Quit closes the icon instead of calling OnClick.
	Quit bool
	// OnClick runs on its own goroutine, so it may take time; the tooltip is
	// updated when it returns.
	OnClick func()
}

// Options describe the icon.
type Options struct {
	// Tooltip is the text shown on hover, at most 127 characters.
	Tooltip func() string
	// Menu builds the menu each time the icon is clicked.
	Menu func() []Item
	// Every is how often the tooltip is updated.
	Every time.Duration
}
