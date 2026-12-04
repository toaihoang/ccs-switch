// Package profile stores saved Claude Code logins under ~/.toa.
package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"toa/internal/atomicfile"
	"toa/internal/claude"
	"toa/internal/secret"
)

const (
	credentialsFile = "credentials.json"
	accountFile     = "account.json"
	usageFile       = "usage.json"
	revokedFile     = "revoked"
	labelFile       = "label.txt"
	lockFile        = ".lock"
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

// ExistsError reports that a profile named Name already exists.
type ExistsError struct {
	Name string
}

func (e *ExistsError) Error() string {
	return fmt.Sprintf("profile %q already exists", e.Name)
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
	// Revoked is set when the server last refused the saved refresh token.
	Revoked bool
	// Label is the user's own description, e.g. "Work"; empty when none is set.
	Label string
}

// ErrLocked means another toa process is updating the profile right now.
var ErrLocked = errors.New("profile is being updated by another toa process")

// staleLock is how old a lock file must be before it is taken over, so a
// crashed toa cannot block a profile for good.
const staleLock = time.Minute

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
		if errors.Is(err, secret.ErrKeychainLocked) {
			return nil, err // Every profile would be missing; say why instead.
		}
		if err != nil {
			continue // Skip half-written or foreign directories.
		}
		list = append(list, Profile{
			Name:    e.Name(),
			Account: sess.AccountInfo(),
			Token:   sess.TokenInfo(),
			Usage:   sess.UsageInfo(),
			Revoked: s.IsRevoked(e.Name()),
			Label:   s.Label(e.Name()),
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// Unreadable lists the profiles whose saved login cannot be opened, such as
// one sealed on another computer; [Store.List] leaves them out. A locked
// Keychain is not counted: those logins open once it is unlocked.
func (s *Store) Unreadable() []string {
	entries, err := os.ReadDir(s.profilesDir())
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(s.profileDir(e.Name()), credentialsFile))
		if !e.IsDir() || err != nil {
			continue // Not a profile, or half written.
		}
		if _, err := secret.Open(raw); err != nil && !errors.Is(err, secret.ErrKeychainLocked) {
			names = append(names, e.Name())
		}
	}
	return names
}

// Load returns the saved login or a [*NotFoundError].
func (s *Store) Load(name string) (claude.Session, error) {
	dir := s.profileDir(name)

	raw, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return claude.Session{}, &NotFoundError{Name: name}
	}
	if err != nil {
		return claude.Session{}, err
	}
	creds, err := secret.Open(raw)
	if err != nil {
		return claude.Session{}, err
	}
	if !secret.IsSealed(raw) {
		s.sealSaved(name, raw)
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
	if err := writeCredentials(filepath.Join(dir, credentialsFile), sess.Credentials); err != nil {
		return err
	}
	if err := atomicfile.Write(filepath.Join(dir, accountFile), sess.Account, filePerm); err != nil {
		return err
	}
	if err := s.clearRevoked(name); err != nil {
		return err
	}
	// Without a new snapshot the last known one is kept.
	if len(sess.Usage) == 0 {
		return nil
	}
	return atomicfile.Write(filepath.Join(dir, usageFile), sess.Usage, filePerm)
}

// SaveCredentials replaces only the token of an existing profile.
func (s *Store) SaveCredentials(name string, creds []byte) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	path := filepath.Join(s.profileDir(name), credentialsFile)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return &NotFoundError{Name: name}
	}
	if err := writeCredentials(path, creds); err != nil {
		return err
	}
	return s.clearRevoked(name)
}

// writeCredentials saves a login sealed with [secret.Seal].
func writeCredentials(path string, creds []byte) error {
	sealed, err := secret.Seal(creds)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, sealed, filePerm)
}

// sealSaved seals a login saved in the clear by an older toa. It holds the
// profile's lock and checks the file did not change, so it cannot write back
// an old token over one a refresh has just saved; when the lock is taken it
// leaves the file for a later run.
func (s *Store) sealSaved(name string, raw []byte) {
	if !secret.Supported {
		return
	}
	unlock, err := s.Lock(name)
	if err != nil {
		return
	}
	defer unlock()
	path := filepath.Join(s.profileDir(name), credentialsFile)
	if now, err := os.ReadFile(path); err != nil || !bytes.Equal(now, raw) {
		return
	}
	sealed, err := secret.Seal(raw)
	if err != nil || !secret.IsSealed(sealed) {
		return // Nothing to seal with right now, such as a locked Keychain.
	}
	_ = atomicfile.Write(path, sealed, filePerm)
}

// MarkRevoked records that the server refused the profile's refresh token, so
// it is shown as needing a new sign-in and not retried on every listing.
func (s *Store) MarkRevoked(name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	stamp := time.Now().UTC().Format(time.RFC3339) + "\n"
	return atomicfile.Write(filepath.Join(s.profileDir(name), revokedFile), []byte(stamp), filePerm)
}

// IsRevoked reports whether [Store.MarkRevoked] was called since the profile's
// token was last saved.
func (s *Store) IsRevoked(name string) bool {
	_, err := os.Stat(filepath.Join(s.profileDir(name), revokedFile))
	return err == nil
}

func (s *Store) clearRevoked(name string) error {
	err := os.Remove(filepath.Join(s.profileDir(name), revokedFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Lock keeps other toa processes from refreshing the profile at the same
// time: refresh tokens rotate, so a second refresh with the same token would
// fail. It returns [ErrLocked] when another process holds the lock.
func (s *Store) Lock(name string) (unlock func(), err error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	path := filepath.Join(s.profileDir(name), lockFile)

	for range 2 {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		info, statErr := os.Stat(path)
		if statErr != nil || time.Since(info.ModTime()) < staleLock {
			return nil, ErrLocked
		}
		_ = os.Remove(path) // Left behind by a toa that crashed; take it over.
	}
	return nil, ErrLocked
}

// Label returns the label of profile name, or "" when it has none.
func (s *Store) Label(name string) string {
	data, err := os.ReadFile(filepath.Join(s.profileDir(name), labelFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// SetLabel sets the label of an existing profile; an empty label removes it.
// It is kept in its own file, so saving new tokens never touches it.
func (s *Store) SetLabel(name, label string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(s.profileDir(name), credentialsFile)); errors.Is(err, fs.ErrNotExist) {
		return &NotFoundError{Name: name}
	}

	path := filepath.Join(s.profileDir(name), labelFile)
	if label == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return atomicfile.Write(path, []byte(label+"\n"), filePerm)
}

// Rename gives profile oldName the name newName, with its tokens, limits and
// label. Only the letter case may change when the names are otherwise equal.
func (s *Store) Rename(oldName, newName string) error {
	if err := ValidateName(oldName); err != nil {
		return err
	}
	if err := ValidateName(newName); err != nil {
		return err
	}
	oldDir, newDir := s.profileDir(oldName), s.profileDir(newName)
	if _, err := os.Stat(filepath.Join(oldDir, credentialsFile)); errors.Is(err, fs.ErrNotExist) {
		return &NotFoundError{Name: oldName}
	}
	if !strings.EqualFold(oldName, newName) {
		if _, err := os.Stat(newDir); !errors.Is(err, fs.ErrNotExist) {
			return &ExistsError{Name: newName}
		}
	}

	// Wait for no renewal: taking the lock and letting it go proves none runs.
	unlock, err := s.Lock(oldName)
	if err != nil {
		return err
	}
	unlock()

	// A detour through a temporary name makes case-only renames work on
	// file systems that ignore case, such as Windows and macOS.
	tmp := oldDir + ".renaming"
	if err := os.Rename(oldDir, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, newDir); err != nil {
		_ = os.Rename(tmp, oldDir)
		return err
	}
	return nil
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
