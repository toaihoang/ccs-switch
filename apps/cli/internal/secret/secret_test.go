package secret

import (
	"bytes"
	"errors"
	"testing"
)

const login = `{"claudeAiOauth":{"accessToken":"sk-ant-oat01-x","refreshToken":"sk-ant-ort01-y","expiresAt":1}}`

func TestSealAndOpen(t *testing.T) {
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
	if _, err := Open([]byte(`{"sealed":"keychain","data":"AAAA"}`)); !errors.Is(err, ErrUnsupported) {
		t.Errorf("unknown method: err = %v", err)
	}
	if Supported {
		if _, err := Open([]byte(`{"sealed":"dpapi","data":"AAAA"}`)); err == nil {
			t.Error("garbage sealed data opened")
		}
	}
}
