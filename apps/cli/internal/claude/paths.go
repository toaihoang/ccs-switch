package claude

import (
	"os"
	"path/filepath"
	"runtime"
)

// Paths locates a Claude Code login: the token in Credentials (on macOS, in
// Keychain first) and the account in Config. Settings is Claude Code's user
// settings file, which holds the status line command.
type Paths struct {
	Credentials string
	Config      string
	Settings    string
	Keychain    Keychain
}

// DefaultPaths honors CLAUDE_CONFIG_DIR the same way Claude Code does.
func DefaultPaths() (Paths, error) {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return PathsIn(dir), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	p := Paths{
		Credentials: filepath.Join(home, ".claude", ".credentials.json"),
		Config:      filepath.Join(home, ".claude.json"),
		Settings:    filepath.Join(home, ".claude", "settings.json"),
	}
	if runtime.GOOS == "darwin" {
		p.Keychain = keychainFor("", keychainAccount())
	}
	return p, nil
}

// PathsIn locates the login Claude Code uses when CLAUDE_CONFIG_DIR is dir.
func PathsIn(dir string) Paths {
	p := Paths{
		Credentials: filepath.Join(dir, ".credentials.json"),
		Config:      filepath.Join(dir, ".claude.json"),
		Settings:    filepath.Join(dir, "settings.json"),
	}
	if runtime.GOOS == "darwin" {
		p.Keychain = keychainFor(dir, keychainAccount())
	}
	return p
}
