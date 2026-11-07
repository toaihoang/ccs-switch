// Package profile stores saved Claude Code logins under ~/.toa.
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

	"toa/internal/atomicfile"
	"toa/internal/claude"
)

const (
	credentialsFile = "credentials.json"
	accountFile     = "account.json"
	usageFile       = "usage.json"
	dirPerm         = 0o700
	filePerm        = 0o600
)

// NotFoundError reports that no profile matches Name.
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("no such profile %q", e.Name)
}

// InvalidNameError reports a name that cannot be used as a profile name.
type InvalidNameError struct {
	Name string
}

func (e *InvalidNameError) Error() string {
	return fmt.Sprintf("invalid name %q: use up to 64 letters, digits or . _ - @ +, not starting with -", e.Name)
}

// AmbiguousNameError reports a prefix that matches more than one profile.
type AmbiguousNameError struct {
	Input   string
	Matches []string
}

func (e *AmbiguousNameError) Error() string {
	return fmt.Sprintf("%q matches several profiles (%s); type more characters", e.Input, strings.Join(e.Matches, ", "))
}

var validName = regexp.MustCompile(`^[A-Za-z0-9._@+-]{1,64}$`)

// Profile is a saved login as shown to the user.
type Profile struct {
	Name    string
	Account claude.Account
	Token   claude.Token
	Usage   claude.Usage
}

// Store reads and writes profiles; create it with [NewStore] or [DefaultStore].
type Store struct {
	root string
}

// NewStore returns a Store rooted at root.
func NewStore(root string) *Store {
	return &Store{root: root}
}

// Root returns the directory that holds the profiles.
func (s *Store) Root() string {
	return s.root
}

// DefaultStore returns the Store at ~/.toa, first moving profiles saved by the
// tool's previous name (~/.claude-switch) there.
func DefaultStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(home, ".toa")
	if err := migrateLegacyRoot(filepath.Join(home, ".claude-switch"), root); err != nil {
		return nil, err
	}
	return NewStore(root), nil
}

// migrateLegacyRoot renames legacy to root when only legacy exists. It never
// merges: if both exist, both are left untouched so no profile is overwritten.
func migrateLegacyRoot(legacy, root string) error {
	if _, err := os.Stat(root); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if _, err := os.Stat(legacy); err != nil {
		return nil
	}
	return os.Rename(legacy, root)
}

// ValidateName returns an error unless name is safe to use as a directory name.
func ValidateName(name string) error {
	// "." and ".." would point at the store itself; a leading "-" looks like an option.
	if !validName.MatchString(name) || strings.HasPrefix(name, "-") || strings.Trim(name, ".") == "" {
		return &InvalidNameError{Name: name}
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
			Usage:   sess.UsageInfo(),
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// Load returns the saved login or a [*NotFoundError].
func (s *Store) Load(name string) (claude.Session, error) {
	dir := s.profileDir(name)

	creds, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return claude.Session{}, &NotFoundError{Name: name}
	}
	if err != nil {
		return claude.Session{}, err
	}

	acct, err := os.ReadFile(filepath.Join(dir, accountFile))
	if err != nil {
		return claude.Session{}, err
	}

	// Missing until Claude Code has cached limits while this account was active.
	usage, err := os.ReadFile(filepath.Join(dir, usageFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return claude.Session{}, err
	}
	return claude.Session{Credentials: creds, Account: json.RawMessage(acct), Usage: usage}, nil
}

// Save creates or replaces profile name.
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
	if err := atomicfile.Write(filepath.Join(dir, accountFile), sess.Account, filePerm); err != nil {
		return err
	}
	// Without a new snapshot the last known one is kept.
	if len(sess.Usage) == 0 {
		return nil
	}
	return atomicfile.Write(filepath.Join(dir, usageFile), sess.Usage, filePerm)
}

// Remove deletes profile name.
func (s *Store) Remove(name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	return os.RemoveAll(s.profileDir(name))
}

// FindByUUID returns the name of the profile that stores account uuid.
func (s *Store) FindByUUID(uuid string) (string, bool) {
	if uuid == "" {
		return "", false
	}

	list, err := s.List()
	if err != nil {
		return "", false
	}
	for i := range list {
		if list[i].Account.UUID == uuid {
			return list[i].Name, true
		}
	}
	return "", false
}

// Resolve also accepts a unique, case-insensitive prefix: "alice" finds "alice@example.com".
func (s *Store) Resolve(input string) (string, error) {
	list, err := s.List()
	if err != nil {
		return "", err
	}

	prefix := strings.ToLower(input)
	var matches []string
	for i := range list {
		name := list[i].Name
		if name == input {
			return input, nil
		}
		if strings.HasPrefix(strings.ToLower(name), prefix) {
			matches = append(matches, name)
		}
	}

	switch len(matches) {
	case 0:
		return "", &NotFoundError{Name: input}
	case 1:
		return matches[0], nil
	}
	return "", &AmbiguousNameError{Input: input, Matches: matches}
}

// BackupOnce copies the live login the first time it runs, so the original can be restored by hand.
func (s *Store) BackupOnce(p claude.Paths) error {
	dir := filepath.Join(s.root, "backup")
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}

	// The token may live in the macOS Keychain rather than a file.
	creds, err := claude.ReadCredentials(p)
	if err != nil && !errors.Is(err, claude.ErrNotLoggedIn) {
		return err
	}
	if err := writeBackup(dir, ".credentials.json", creds); err != nil {
		return err
	}

	cfg, err := os.ReadFile(p.Config)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return writeBackup(dir, ".claude.json", cfg)
}

func writeBackup(dir, name string, data []byte) error {
	if data == nil {
		return nil
	}
	return atomicfile.Write(filepath.Join(dir, name), data, filePerm)
}

func (s *Store) profilesDir() string {
	return filepath.Join(s.root, "profiles")
}

func (s *Store) profileDir(name string) string {
	return filepath.Join(s.profilesDir(), name)
}
