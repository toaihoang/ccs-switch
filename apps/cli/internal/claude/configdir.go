package claude

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"toa/internal/atomicfile"
)

// SeedConfig starts the .claude.json of a new config directory from another
// one, so Claude Code does not walk through its first-run setup again. The
// account and the cached usage are left out: they belong to the other login.
// An existing file is left alone.
func SeedConfig(from, to string) error {
	if _, err := os.Stat(to); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	cfg, err := readConfig(from)
	if err != nil {
		return err
	}
	delete(cfg, oauthAccountKey)
	delete(cfg, usageKey)
	return writeConfig(to, cfg)
}

// CopyConfigKeys makes keys of one .claude.json, the destination, equal to
// those of another, the source: a key the source lacks is removed.
func CopyConfigKeys(from, to string, keys ...string) error {
	src, err := readConfig(from)
	if err != nil {
		return err
	}
	dst, err := readConfig(to)
	if err != nil {
		return err
	}
	changed := false
	for _, k := range keys {
		v, ok := src[k]
		old, had := dst[k]
		switch {
		case ok && (!had || string(old) != string(v)):
			dst[k] = v
			changed = true
		case !ok && had:
			delete(dst, k)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return writeConfig(to, dst)
}

func writeConfig(path string, cfg map[string]json.RawMessage) error {
	data, err := encodeJSON(cfg)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, data, filePerm)
}
