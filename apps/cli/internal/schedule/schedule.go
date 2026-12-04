// Package schedule runs 'toa refresh --background' on its own, so saved
// logins stay renewed even when toa is not opened for weeks: with Task
// Scheduler on Windows and with cron elsewhere. Nothing needs administrator
// rights; the job runs as the current user.
package schedule

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"toa/internal/atomicfile"
)

// BackgroundFlag is the argument of the scheduled 'toa refresh'.
const BackgroundFlag = "--background"

// ErrUnsupported means this system has no scheduler toa knows how to use.
var ErrUnsupported = errors.New("no supported scheduler on this system")

// ErrAccessDenied means the schedule belongs to an administrator: it was set
// up from an elevated terminal, which only an elevated terminal can change.
var ErrAccessDenied = errors.New("access denied")

// Enable schedules exe to run 'refresh --background', replacing an earlier
// schedule of toa.
func Enable(exe string) error {
	return enable(exe)
}

// Disable removes the schedule; it is not an error if there is none.
func Disable() error {
	return disable()
}

// Enabled reports whether the schedule exists.
func Enabled() (bool, error) {
	return enabled()
}

// Run is the outcome of the last background renewal.
type Run struct {
	At      time.Time `json:"at"`
	Renewed []string  `json:"renewed,omitempty"`
	Revoked []string  `json:"revoked,omitempty"`
	Failed  []string  `json:"failed,omitempty"`
}

// LoadRun returns the zero Run when there is no readable record.
func LoadRun(file string) Run {
	var r Run
	if data, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(data, &r)
	}
	return r
}

// SaveRun records r in file.
func SaveRun(file string, r Run) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return atomicfile.Write(file, append(data, '\n'), 0o600)
}
