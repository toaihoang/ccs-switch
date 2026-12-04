// Package secret seals the logins toa saves, so a copy of ~/.toa is useless
// elsewhere. On Windows it uses DPAPI: only the same Windows user on the same
// computer can open what it sealed. On macOS it uses AES-256-GCM with a key
// kept in the user's login Keychain. Elsewhere data is kept as it is, in files
// only the user can read.
package secret

import (
	"encoding/json"
	"errors"
)

// methodDPAPI names data sealed with Windows DPAPI.
const methodDPAPI = "dpapi"

// ErrUnsupported means data was sealed in a way this computer cannot open,
// such as a ~/.toa copied from another computer or system.
var ErrUnsupported = errors.New("the saved login was encrypted on another computer or system and cannot be opened here")

// errNoProtection means there is no way to seal right now, such as a locked
// Keychain; [Seal] then keeps the data as older versions of toa did.
var errNoProtection = errors.New("saved logins cannot be encrypted right now")

// entropy ties sealed data to toa: another program of the same user must know
// it too to open it.
var entropy = []byte("toa saved login v1")

// envelope is what a sealed file holds; it stays JSON, like the plain file.
type envelope struct {
	Sealed string `json:"sealed"`
	Data   []byte `json:"data"` // Base64 in JSON.
}

// Seal protects plain for the current user. Where there is no protection, or
// none to be had right now, it returns plain unchanged.
func Seal(plain []byte) ([]byte, error) {
	if !Supported {
		return plain, nil
	}
	data, err := protect(plain)
	if errors.Is(err, errNoProtection) {
		return plain, nil
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{Sealed: method, Data: data})
}

// Open returns the plain data of what [Seal] returned. Data that was never
// sealed, as saved by older versions of toa, is returned as it is.
func Open(data []byte) ([]byte, error) {
	env, ok := parse(data)
	if !ok {
		return data, nil
	}
	if env.Sealed != method || !Supported {
		return nil, ErrUnsupported
	}
	return unprotect(env.Data)
}

// Check reports [ErrKeychainLocked] when sealed logins cannot be opened for
// now; it is nil where that cannot happen.
func Check() error {
	if !Supported {
		return nil
	}
	return check()
}

// IsSealed reports whether data is sealed.
func IsSealed(data []byte) bool {
	_, ok := parse(data)
	return ok
}

func parse(data []byte) (envelope, bool) {
	var env envelope
	if json.Unmarshal(data, &env) != nil || env.Sealed == "" {
		return envelope{}, false
	}
	return env, true
}
