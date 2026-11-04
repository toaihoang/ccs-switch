package claude

import (
	"os"
	"path/filepath"
)

// Paths locates the two files that hold a Claude Code login.
type Paths struct {
	Credentials string
	Config      string
}

// DefaultPaths honours CLAUDE_CONFIG_DIR the same way Claude Code does.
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
