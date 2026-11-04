package claude

import (
	"os"
	"path/filepath"
)

// Paths locates the two files that together hold a Claude Code login.
type Paths struct {
	// Credentials is the OAuth token file (.credentials.json).
	Credentials string
	// Config is the global config file whose "oauthAccount" key names the
	// account (.claude.json).
	Config string
}

// DefaultPaths returns the files Claude Code uses on this machine. When
// CLAUDE_CONFIG_DIR is set, Claude Code keeps both files in that directory.
func DefaultPaths() (Paths, error) {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return Paths{
			Credentials: filepath.Join(dir, ".credentials.json"),
			Config:      filepath.Join(dir, ".claude.json"),
		}, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	return Paths{
		Credentials: filepath.Join(home, ".claude", ".credentials.json"),
		Config:      filepath.Join(home, ".claude.json"),
	}, nil
}
