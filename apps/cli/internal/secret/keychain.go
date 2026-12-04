package secret

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"sync"
)

// The macOS method: AES-256-GCM with a random key that toa keeps in the
// login Keychain. Only this user on this Mac can read the key, so a copy of
// ~/.toa is useless elsewhere. The code builds everywhere so its tests run on
// every system; only macOS uses it.
const methodKeychain = "keychain"

const (
	keychainService = "Toa saved logins"
	keySize         = 32
	nonceSize       = 12
	// Exit statuses of security(1): errSecItemNotFound and errSecDuplicateItem.
	securityNotFound  = 44
	securityDuplicate = 45
)

// ErrKeychainLocked means the macOS Keychain could not be reached, as over SSH
// before it is unlocked, so saved logins cannot be opened for now.
var ErrKeychainLocked = errors.New("the macOS Keychain is locked or cannot be reached; unlock it with: security unlock-keychain")

// errNoKey means the Keychain holds no toa key yet.
var errNoKey = errors.New("no toa key in the macOS Keychain")

// keyCache keeps the key once read, so listing many profiles runs security(1) once.
type keyCache struct {
	mu  sync.Mutex
	key []byte
}

var keys keyCache

// get returns the key; with create set it makes one when there is none.
func (c *keyCache) get(create bool) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.key != nil {
		return c.key, nil
	}
	key, err := readKey()
	if errors.Is(err, errNoKey) && create {
		key, err = addKey()
	}
	if err != nil {
		return nil, err
	}
	c.key = key
	return key, nil
}

func (c *keyCache) reset() {
	c.mu.Lock()
	c.key = nil
	c.mu.Unlock()
}

func readKey() ([]byte, error) {
	out, err := security(nil, "find-generic-password", "-a", keychainAccount(), "-s", keychainService, "-w")
	var se *securityError
	if errors.As(err, &se) && se.code == securityNotFound {
		return nil, errNoKey
	}
	if err != nil {
		return nil, fmt.Errorf("%w (%w)", ErrKeychainLocked, err)
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(key) != keySize {
		return nil, errors.New("the toa key in the macOS Keychain is damaged")
	}
	return key, nil
}

// addKey stores a new key and reads back the one the Keychain keeps. It never
// replaces a key: when another toa process added one first, the add fails as
// a duplicate and both use the first, so nothing sealed with it is lost. The
// key goes in on stdin, so it never shows in the process list.
func addKey() ([]byte, error) {
	account := keychainAccount()
	if strings.ContainsAny(account, "\"\\\r\n") {
		return nil, fmt.Errorf("unsupported Keychain account name %q", account)
	}
	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	line := fmt.Sprintf("add-generic-password -a %q -s %q -w %s\n", account, keychainService, hex.EncodeToString(key))
	_, err := security([]byte(line), "-i") // security -i reports a failed command only on stderr.
	var se *securityError
	if err != nil && (!errors.As(err, &se) || se.code != securityDuplicate) {
		return nil, fmt.Errorf("%w (%w)", ErrKeychainLocked, err)
	}
	return readKey()
}

// keychainProtect seals plain with the key, which it creates on first use.
// It reports errNoProtection when there is no key to be had, so the caller
// keeps the login as it is rather than failing.
func keychainProtect(plain []byte) ([]byte, error) {
	key, err := keys.get(true)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoProtection, err)
	}
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceSize, nonceSize+len(plain)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plain, entropy), nil
}

// keychainUnprotect opens what keychainProtect sealed. Data sealed with a key
// this Mac does not hold, or changed since, reports ErrUnsupported.
func keychainUnprotect(data []byte) ([]byte, error) {
	key, err := keys.get(false)
	if errors.Is(err, errNoKey) {
		return nil, ErrUnsupported
	}
	if err != nil {
		return nil, err
	}
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	if len(data) < nonceSize+aead.Overhead() {
		return nil, ErrUnsupported
	}
	plain, err := aead.Open(nil, data[:nonceSize], data[nonceSize:], entropy)
	if err != nil {
		return nil, ErrUnsupported
	}
	return plain, nil
}

// keychainCheck reports ErrKeychainLocked when the key cannot be read; no key
// at all is fine, as nothing has been sealed yet.
func keychainCheck() error {
	if _, err := keys.get(false); err != nil && !errors.Is(err, errNoKey) {
		return err
	}
	return nil
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func keychainAccount() string {
	for _, name := range []string{"USER", "LOGNAME"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return ""
}

type securityError struct {
	code int
	msg  string
}

func (e *securityError) Error() string {
	if e.msg == "" {
		return fmt.Sprintf("security exited with status %d", e.code)
	}
	return fmt.Sprintf("security: %s (status %d)", e.msg, e.code)
}

// security runs /usr/bin/security; tests replace it.
var security = func(stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("/usr/bin/security", args...) //nolint:gosec // G204: fixed binary; args are a fixed item name and the user name.
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, &securityError{code: exit.ExitCode(), msg: strings.TrimSpace(stderr.String())}
	}
	return out, err
}
