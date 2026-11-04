// Package profile stores snapshots of Claude Code logins ("profiles") on disk.
//
// Layout under the store root (default ~/.claude-switch):
//
//	profiles/<name>/credentials.json   copy of .credentials.json
//	profiles/<name>/account.json       copy of the "oauthAccount" value
//	backup/                            the original login, copied once
package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"claude-switch/internal/atomicfile"
	"claude-switch/internal/claude"
)

const (
	credentialsFile = "credentials.json"
	accountFile     = "account.json"
	dirPerm         = 0o700
	filePerm        = 0o600
)

// ErrNotFound is returned when no profile matches a name.
var ErrNotFound = errors.New("không có profile")

// validName allows plain names and email addresses (e.g. alice@example.com).
var validName = regexp.MustCompile(`^[A-Za-z0-9._@+-]{1,64}$`)

// Profile is a saved login as shown to the user.
type Profile struct {
	// Name is the directory name of the profile, often the account's email.
	Name    string
	Account claude.Account
	Token   claude.Token
}

// Store reads and writes profiles under one root directory.
// The zero value is not usable; create one with [NewStore] or [DefaultStore].
type Store struct {
	root string
}

// NewStore returns a Store rooted at root. The directory is created on the
// first save.
func NewStore(root string) *Store {
	return &Store{root: root}
}

// DefaultStore returns the Store at ~/.claude-switch.
func DefaultStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return NewStore(filepath.Join(home, ".claude-switch")), nil
}

// ValidateName returns an error unless name can be used as a profile name,
// which is also a directory name inside the store.
func ValidateName(name string) error {
	// "." and ".." would point at the store itself; a leading "-" looks like an option.
	if !validName.MatchString(name) || strings.HasPrefix(name, "-") || strings.Trim(name, ".") == "" {
		return fmt.Errorf("tên %q không hợp lệ — chỉ dùng chữ, số, . _ - @ + (tối đa 64 ký tự, không bắt đầu bằng -)", name)
	}
	return nil
}

// List returns all readable profiles sorted by name.
func (s *Store) List() ([]Profile, error) {
	entries, err := os.ReadDir(s.profilesDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var list []Profile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sess, err := s.Load(e.Name())
		if err != nil {
			continue // Skip half-written or foreign directories.
		}
		list = append(list, Profile{
			Name:    e.Name(),
			Account: sess.AccountInfo(),
			Token:   sess.TokenInfo(),
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// Load returns the saved login of profile name.
func (s *Store) Load(name string) (claude.Session, error) {
	dir := s.profileDir(name)

	creds, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return claude.Session{}, fmt.Errorf("%w %q", ErrNotFound, name)
	}
	if err != nil {
		return claude.Session{}, err
	}

	acct, err := os.ReadFile(filepath.Join(dir, accountFile))
	if err != nil {
		return claude.Session{}, err
	}
	return claude.Session{Credentials: creds, Account: json.RawMessage(acct)}, nil
}

// Save stores sess as profile name, replacing any previous content.
func (s *Store) Save(name string, sess claude.Session) error {
	if err := ValidateName(name); err != nil {
		return err
	}

	dir := s.profileDir(name)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}
	if err := atomicfile.Write(filepath.Join(dir, credentialsFile), sess.Credentials, filePerm); err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(dir, accountFile), sess.Account, filePerm)
}

// Remove deletes profile name.
func (s *Store) Remove(name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	return os.RemoveAll(s.profileDir(name))
}

// FindByUUID returns the name of the profile that stores the given account.
func (s *Store) FindByUUID(uuid string) (string, bool) {
	if uuid == "" {
		return "", false
	}

	list, err := s.List()
	if err != nil {
		return "", false
	}
	for _, p := range list {
		if p.Account.UUID == uuid {
			return p.Name, true
		}
	}
	return "", false
}

// Resolve returns the profile named input, or the only profile whose name starts
// with input (case-insensitive), so "alice" finds "alice@example.com".
func (s *Store) Resolve(input string) (string, error) {
	list, err := s.List()
	if err != nil {
		return "", err
	}

	prefix := strings.ToLower(input)
	var matches []string
	for _, p := range list {
		if p.Name == input {
			return input, nil
		}
		if strings.HasPrefix(strings.ToLower(p.Name), prefix) {
			matches = append(matches, p.Name)
		}
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%w %q", ErrNotFound, input)
	case 1:
		return matches[0], nil
	}
	return "", fmt.Errorf("%q khớp nhiều profile (%s) — gõ dài hơn", input, strings.Join(matches, ", "))
}

// BackupOnce copies the live Claude Code login files the first time it is called,
// so the original state can always be restored by hand.
func (s *Store) BackupOnce(p claude.Paths) error {
	dir := filepath.Join(s.root, "backup")
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}

	sources := map[string]string{
		p.Credentials: ".credentials.json",
		p.Config:      ".claude.json",
	}
	for src, dst := range sources {
		data, err := os.ReadFile(src)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := atomicfile.Write(filepath.Join(dir, dst), data, filePerm); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) profilesDir() string {
	return filepath.Join(s.root, "profiles")
}

func (s *Store) profileDir(name string) string {
	return filepath.Join(s.profilesDir(), name)
}
