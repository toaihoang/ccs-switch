package claude

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

const (
	keychainService = "Claude Code-credentials"
	// errSecItemNotFound, the exit status of security(1) when no item matches.
	securityNotFound = 44
)

// errNoKeychainItem means the Keychain holds no Claude Code login.
var errNoKeychainItem = errors.New("no Claude Code login in the macOS Keychain")

// Keychain names the macOS Keychain item that holds the Claude Code login.
// The zero value means the login is kept only in the credentials file.
type Keychain struct {
	Service string
	Account string
}

// keychainFor names the item the way Claude Code does: with CLAUDE_CONFIG_DIR
// set, the service ends with the first 8 hex digits of the SHA-256 of that
// directory, so each config directory has its own login.
func keychainFor(configDir, account string) Keychain {
	service := keychainService
	if configDir != "" {
		sum := sha256.Sum256([]byte(configDir))
		service += "-" + hex.EncodeToString(sum[:])[:8]
	}
	return Keychain{Service: service, Account: account}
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

func (k Keychain) enabled() bool {
	return k.Service != ""
}

func (k Keychain) read() ([]byte, error) {
	out, err := security(nil, "find-generic-password", "-a", k.Account, "-s", k.Service, "-w")
	var se *securityError
	if errors.As(err, &se) && se.code == securityNotFound {
		return nil, errNoKeychainItem
	}
	if err != nil {
		return nil, err
	}
	return decodeSecret(bytes.TrimRight(out, "\r\n")), nil
}

// write stores data and reads it back, since security -i reports a failed
// command only on stderr. The secret goes in as hex on stdin so it never shows
// in the process list; if that does not take (security -i may cut off a long
// line), it is passed on the command line instead.
func (k Keychain) write(data []byte) error {
	if strings.ContainsAny(k.Service+k.Account, "\"\\\r\n") {
		return fmt.Errorf("unsupported Keychain item name %q / %q", k.Service, k.Account)
	}

	secret := hex.EncodeToString(data)
	line := fmt.Sprintf("add-generic-password -U -a %q -s %q -X %s\n", k.Account, k.Service, secret)
	if _, err := security([]byte(line), "-i"); err == nil && k.holds(data) {
		return nil
	}

	if _, err := security(nil, "add-generic-password", "-U", "-a", k.Account, "-s", k.Service, "-X", secret); err != nil {
		return err
	}
	if !k.holds(data) {
		return errors.New("the macOS Keychain did not keep the new login")
	}
	return nil
}

func (k Keychain) holds(data []byte) bool {
	got, err := k.read()
	return err == nil && bytes.Equal(got, data)
}

// decodeSecret undoes security -w, which prints a secret as hex when it is
// not plain text. JSON always starts with "{", so anything else is decoded.
func decodeSecret(out []byte) []byte {
	if len(out) == 0 || out[0] == '{' {
		return out
	}
	if data, err := hex.DecodeString(string(out)); err == nil {
		return data
	}
	return out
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
	cmd := exec.Command("/usr/bin/security", args...) //nolint:gosec // G204: fixed binary; args are Keychain item names and hex.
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
