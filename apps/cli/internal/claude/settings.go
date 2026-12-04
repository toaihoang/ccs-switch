package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"toa/internal/atomicfile"
)

const (
	statusLineKey = "statusLine"
	dirPerm       = 0o700
)

// StatusLine is the "statusLine" setting of Claude Code.
type StatusLine struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// IsToa reports whether the status line runs 'toa statusline'.
func (s StatusLine) IsToa() bool {
	fields := strings.Fields(s.Command)
	if len(fields) < 2 || fields[len(fields)-1] != "statusline" {
		return false
	}
	exe := strings.Trim(strings.Join(fields[:len(fields)-1], " "), `"'`)
	name := strings.ToLower(filepath.Base(filepath.FromSlash(exe)))
	return name == "toa" || name == "toa.exe"
}

// ReadStatusLine returns the configured status line and whether there is one.
func ReadStatusLine(p Paths) (StatusLine, bool, error) {
	cfg, err := readConfig(p.Settings)
	if err != nil {
		return StatusLine{}, false, err
	}
	raw := cfg[statusLineKey]
	if isEmptyJSON(raw) {
		return StatusLine{}, false, nil
	}
	var s StatusLine
	_ = json.Unmarshal(raw, &s) // An unreadable value still counts as set.
	return s, true, nil
}

// SetStatusLine makes Claude Code run command for its status line; other
// settings are kept.
func SetStatusLine(p Paths, command string) error {
	return updateSettings(p, func(cfg map[string]json.RawMessage) error {
		raw, err := json.Marshal(map[string]any{"type": "command", "command": command, "padding": 0})
		if err != nil {
			return err
		}
		cfg[statusLineKey] = raw
		return nil
	})
}

// RemoveStatusLine removes the status line setting.
func RemoveStatusLine(p Paths) error {
	return updateSettings(p, func(cfg map[string]json.RawMessage) error {
		delete(cfg, statusLineKey)
		return nil
	})
}

func updateSettings(p Paths, change func(map[string]json.RawMessage) error) error {
	cfg, err := readConfig(p.Settings)
	if err != nil {
		return err
	}
	if err := change(cfg); err != nil {
		return err
	}
	data, err := encodeJSON(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p.Settings), dirPerm); err != nil {
		return err
	}
	return atomicfile.Write(p.Settings, data, filePerm)
}
