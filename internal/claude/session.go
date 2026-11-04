package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"claude-switch/internal/atomicfile"
)

const (
	oauthAccountKey = "oauthAccount"
	filePerm        = 0o600
)

// ErrNotLoggedIn reports that Claude Code has no login on this machine.
var ErrNotLoggedIn = errors.New("chưa đăng nhập Claude Code")

// Session is one Claude Code login: the token file and the matching account
// record, both kept as raw JSON.
type Session struct {
	// Credentials is the raw content of .credentials.json.
	Credentials []byte
	// Account is the raw "oauthAccount" value from .claude.json.
	Account json.RawMessage
}

// AccountInfo returns the readable account fields of s.
func (s Session) AccountInfo() Account {
	return ParseAccount(s.Account)
}

// TokenInfo returns the readable token fields of s.
func (s Session) TokenInfo() Token {
	return ParseToken(s.Credentials)
}

// ReadSession returns the login Claude Code is using now.
// It returns [ErrNotLoggedIn] when either half of the login is missing.
func ReadSession(p Paths) (Session, error) {
	creds, err := os.ReadFile(p.Credentials)
	if errors.Is(err, fs.ErrNotExist) {
		return Session{}, ErrNotLoggedIn
	}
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
	return Session{Credentials: creds, Account: acct}, nil
}

// WriteSession makes Claude Code use s. Only the "oauthAccount" key of
// .claude.json is replaced; every other key is preserved.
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

	if err := atomicfile.Write(p.Credentials, s.Credentials, filePerm); err != nil {
		return err
	}
	return atomicfile.Write(p.Config, data, filePerm)
}

// readConfig parses .claude.json into raw values so unknown keys survive a
// rewrite. Keys that differ only in case, which occur in real files, stay
// separate. A missing file yields an empty map.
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
		return nil, fmt.Errorf("%s: JSON không hợp lệ: %w", path, err)
	}
	return cfg, nil
}

// encodeJSON indents like Claude Code does and keeps <, > and & unescaped.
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

// isEmptyJSON reports whether raw is absent or the JSON literal null.
func isEmptyJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || string(trimmed) == "null"
}
