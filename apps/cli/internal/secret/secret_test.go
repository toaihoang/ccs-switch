package secret

import (
	"bytes"
	"errors"
	"testing"
)

const login = `{"claudeAiOauth":{"accessToken":"sk-ant-oat01-x","refreshToken":"sk-ant-ort01-y","expiresAt":1}}`

// fakeIfKeychain keeps tests on macOS away from the real Keychain.
func fakeIfKeychain(t *testing.T) {
	t.Helper()
	if method == methodKeychain {
		useFakeKeychain(t)
	}
}

func TestSealAndOpen(t *testing.T) {
	fakeIfKeychain(t)
	sealed, err := Seal([]byte(login))
	if err != nil {
		t.Fatal(err)
	}
	if Supported {
		if !IsSealed(sealed) || bytes.Contains(sealed, []byte("sk-ant")) {
			t.Errorf("sealed data shows the token: %s", sealed)
		}
	} else if string(sealed) != login {
		t.Errorf("without protection Seal changed the data: %s", sealed)
	}

	plain, err := Open(sealed)
	if err != nil || string(plain) != login {
		t.Errorf("Open = %s, %v", plain, err)
	}
}

func TestOpenKeepsPlainLogins(t *testing.T) {
	for _, data := range []string{login, "", "not json"} {
		plain, err := Open([]byte(data))
		if err != nil || string(plain) != data {
			t.Errorf("Open(%q) = %q, %v", data, plain, err)
		}
		if IsSealed([]byte(data)) {
			t.Errorf("IsSealed(%q) = true", data)
		}
	}
}

func TestOpenRejectsUnknownSeals(t *testing.T) {
	fakeIfKeychain(t)
	if _, err := Open([]byte(`{"sealed":"rot13","data":"AAAA"}`)); !errors.Is(err, ErrUnsupported) {
		t.Errorf("unknown method: err = %v", err)
	}
	// What one system seals another cannot open.
	for _, m := range []string{methodDPAPI, methodKeychain} {
		_, err := Open([]byte(`{"sealed":"` + m + `","data":"AAAA"}`))
		if m != method && !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s data: err = %v", m, err)
		}
		if m == method && err == nil {
			t.Errorf("garbage %s data opened", m)
		}
	}
}

func TestSealKeepsDataWhenLocked(t *testing.T) {
	if method != methodKeychain {
		t.Skip("only the Keychain can be locked")
	}
	useFakeKeychain(t).locked = true
	sealed, err := Seal([]byte(login))
	if err != nil || string(sealed) != login {
		t.Errorf("Seal while locked = %q, %v; want the data unchanged", sealed, err)
	}
	if err := Check(); !errors.Is(err, ErrKeychainLocked) {
		t.Errorf("Check while locked = %v", err)
	}
}
