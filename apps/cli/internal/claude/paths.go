package claude

import (
	"os"
	"path/filepath"
	"runtime"
)

// Paths locates a Claude Code login: the token in Credentials (on macOS, in
// Keychain first) and the account in Config.
type Paths struct {
	Credentials string
	Config      string
	Keychain    Keychain
}

// DefaultPaths honors CLAUDE_CONFIG_DIR the same way Claude Code does.
func DefaultPaths() (Paths, error) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	p := Paths{
		Credentials: filepath.Join(dir, ".credentials.json"),
		Config:      filepath.Join(dir, ".claude.json"),
	}
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, err
		}
		p.Credentials = filepath.Join(home, ".claude", ".credentials.json")
		p.Config = filepath.Join(home, ".claude.json")
	}

	if runtime.GOOS == "darwin" {
		p.Keychain = keychainFor(dir, keychainAccount())
	}
	return p, nil
}
