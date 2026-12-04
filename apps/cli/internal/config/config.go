// Package config stores toa settings in a JSON file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"toa/internal/atomicfile"
)

// Config holds the user's toa settings.
type Config struct {
	Language string `json:"language,omitempty"`
	// Schedule is "on" or "off" once background renewal has been turned on
	// automatically or chosen with 'toa schedule'; empty means not yet.
	Schedule string `json:"schedule,omitempty"`
	// Tray is "on" or "off" once the tray icon has been turned on
	// automatically or chosen with 'toa tray'; empty means not yet.
	Tray string `json:"tray,omitempty"`
}

// Load returns the zero Config when the file does not exist yet.
func Load(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: invalid JSON: %w", path, err)
	}
	return c, nil
}

// Save writes c to path, creating the directory if needed.
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(data, '\n'), 0o600)
}
