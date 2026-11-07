package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"toa/internal/atomicfile"
)

const (
	oauthAccountKey = "oauthAccount"
	filePerm        = 0o600
)

// ErrNotLoggedIn means Claude Code has no login on this machine.
var ErrNotLoggedIn = errors.New("not logged in to Claude Code")

// Session is one Claude Code login, kept as raw JSON so unknown fields survive a rewrite.
type Session struct {
	Credentials []byte
	Account     json.RawMessage
	// Usage is the cached limit snapshot of this account, if any. It is never
	// written back to Claude Code, which refreshes it on its own.
	Usage json.RawMessage
}

// AccountInfo parses s.Account.
func (s Session) AccountInfo() Account {
	return ParseAccount(s.Account)
}

// TokenInfo parses s.Credentials.
func (s Session) TokenInfo() Token {
	return ParseToken(s.Credentials)
}

// UsageInfo parses s.Usage.
func (s Session) UsageInfo() Usage {
	return ParseUsage(s.Usage)
}

// ReadSession returns the current login or [ErrNotLoggedIn].
func ReadSession(p Paths) (Session, error) {
	creds, err := ReadCredentials(p)
	if err != nil {
		return Session{}, err
	}

	cfg, err := readConfig(p.Config)
	if err != nil {
		return Session{}, err
	}

	acct := cfg[oauthAccountKey]
	if isEmptyJSON(acct) {
		return Session{}, ErrNotLoggedIn
	}

	s := Session{Credentials: creds, Account: acct}
	// Right after a switch the cache still describes the previous account.
	if usage := cfg[usageKey]; !isEmptyJSON(usage) && ParseUsage(usage).AccountUUID == s.AccountInfo().UUID {
		s.Usage = usage
	}
	return s, nil
}

// WriteSession makes Claude Code use s; other keys in .claude.json are kept.
func WriteSession(p Paths, s Session) error {
	cfg, err := readConfig(p.Config)
	if err != nil {
		return err
	}
	cfg[oauthAccountKey] = s.Account

	data, err := encodeJSON(cfg)
	if err != nil {
		return err
	}

	if err := writeCredentials(p, s.Credentials); err != nil {
		return err
	}
	return atomicfile.Write(p.Config, data, filePerm)
}

// ReadCredentials returns the raw token of the current login or
// [ErrNotLoggedIn]. On macOS it reads the Keychain first and falls back to the
// file, which Claude Code uses when the Keychain is locked, as over SSH.
func ReadCredentials(p Paths) ([]byte, error) {
	var keychainErr error
	if p.Keychain.enabled() {
		creds, err := p.Keychain.read()
		if err == nil {
			return creds, nil
		}
		if !errors.Is(err, errNoKeychainItem) {
			keychainErr = err
		}
	}

	creds, err := os.ReadFile(p.Credentials)
	if errors.Is(err, fs.ErrNotExist) {
		if keychainErr != nil {
			return nil, fmt.Errorf("macOS Keychain: %w", keychainErr)
		}
		return nil, ErrNotLoggedIn
	}
	return creds, err
}

// writeCredentials writes to the Keychain when it works, like Claude Code, and
// to the file only when the Keychain cannot be used at all.
func writeCredentials(p Paths, creds []byte) error {
	if !p.Keychain.enabled() {
		return atomicfile.Write(p.Credentials, creds, filePerm)
	}

	err := p.Keychain.write(creds)
	if err == nil {
		return nil
	}
	if _, readErr := p.Keychain.read(); readErr == nil || errors.Is(readErr, errNoKeychainItem) {
		// The Keychain works but refused this write; a file would be ignored.
		return fmt.Errorf("macOS Keychain: %w", err)
	}
	return atomicfile.Write(p.Credentials, creds, filePerm)
}

// readConfig uses a map, not a struct, because real files contain keys that
// differ only in case and struct decoding would merge them.
func readConfig(path string) (map[string]json.RawMessage, error) {
	cfg := map[string]json.RawMessage{}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s: invalid JSON: %w", path, err)
	}
	return cfg, nil
}

// encodeJSON matches Claude Code's own formatting.
func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func isEmptyJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || string(trimmed) == "null"
}
