// Package secret seals the logins toa saves, so a copy of ~/.toa is useless
// elsewhere. On Windows it uses DPAPI: only the same Windows user on the same
// computer can open what it sealed. Elsewhere data is kept as it is, in files
// only the user can read.
package secret

import (
	"encoding/json"
	"errors"
)

// methodDPAPI names data sealed with Windows DPAPI.
const methodDPAPI = "dpapi"

// ErrUnsupported means data was sealed by a method this system lacks, such
// as a ~/.toa copied from Windows to another system.
var ErrUnsupported = errors.New("the saved login was sealed on Windows and cannot be opened here")

// envelope is what a sealed file holds; it stays JSON, like the plain file.
type envelope struct {
	Sealed string `json:"sealed"`
	Data   []byte `json:"data"` // Base64 in JSON.
}

// Seal protects plain for the current user. Where there is no protection it
// returns plain unchanged.
func Seal(plain []byte) ([]byte, error) {
	if !Supported {
		return plain, nil
	}
	data, err := protect(plain)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{Sealed: methodDPAPI, Data: data})
}

// Open returns the plain data of what [Seal] returned. Data that was never
// sealed, as saved by older versions of toa, is returned as it is.
func Open(data []byte) ([]byte, error) {
	env, ok := parse(data)
	if !ok {
		return data, nil
	}
	if env.Sealed != methodDPAPI || !Supported {
		return nil, ErrUnsupported
	}
	return unprotect(env.Data)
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
