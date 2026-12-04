package profile

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"toa/internal/secret"
)

const alice = "alice@example.com"

// savedFile is alice's credentials file as it is on disk.
func savedFile(t *testing.T, s *Store) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(s.profileDir(alice), credentialsFile))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// loadCreds is alice's login as Load returns it.
func loadCreds(t *testing.T, s *Store) []byte {
	t.Helper()
	sess, err := s.Load(alice)
	if err != nil {
		t.Fatal(err)
	}
	return sess.Credentials
}

func TestSavedLoginsAreSealed(t *testing.T) {
	s := newTestStore(t, "alice@example.com")
	want := testSession("A", "alice@example.com").Credentials

	if got := secret.IsSealed(savedFile(t, s)); got != secret.Supported {
		t.Errorf("Save: sealed = %v, want %v", got, secret.Supported)
	}
	if got := loadCreds(t, s); !bytes.Equal(got, want) {
		t.Errorf("Load = %s, want the plain login", got)
	}

	renewed := []byte(`{"claudeAiOauth":{"refreshToken":"renewed"}}`)
	if err := s.SaveCredentials("alice@example.com", renewed); err != nil {
		t.Fatal(err)
	}
	if got := secret.IsSealed(savedFile(t, s)); got != secret.Supported {
		t.Errorf("SaveCredentials: sealed = %v, want %v", got, secret.Supported)
	}
	if got := loadCreds(t, s); !bytes.Equal(got, renewed) {
		t.Errorf("Load after SaveCredentials = %s", got)
	}
}

// writePlain saves a login in the clear, as toa did before sealing.
func writePlain(t *testing.T, s *Store, name string, creds []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.profileDir(name), credentialsFile), creds, filePerm); err != nil {
		t.Fatal(err)
	}
}

func TestPlainLoginsAreSealedWhenRead(t *testing.T) {
	s := newTestStore(t, "alice@example.com")
	old := []byte(`{"claudeAiOauth":{"refreshToken":"old"}}`)
	writePlain(t, s, "alice@example.com", old)

	// While a refresh holds the profile, the file is left alone.
	unlock, err := s.Lock("alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got := loadCreds(t, s); !bytes.Equal(got, old) {
		t.Errorf("Load of a plain login = %s", got)
	}
	if !bytes.Equal(savedFile(t, s), old) {
		t.Error("a locked profile was rewritten")
	}
	unlock()

	if got := loadCreds(t, s); !bytes.Equal(got, old) {
		t.Errorf("Load = %s", got)
	}
	if got := secret.IsSealed(savedFile(t, s)); got != secret.Supported {
		t.Errorf("after Load: sealed = %v, want %v", got, secret.Supported)
	}
	if got := loadCreds(t, s); !bytes.Equal(got, old) {
		t.Errorf("Load of the sealed file = %s", got)
	}
	if _, err := os.Stat(filepath.Join(s.profileDir("alice@example.com"), lockFile)); !os.IsNotExist(err) {
		t.Errorf("the lock was left behind: %v", err)
	}
}

func TestUnreadableSealIsAnError(t *testing.T) {
	s := newTestStore(t, "alice@example.com")
	writePlain(t, s, "alice@example.com", []byte(`{"sealed":"keychain","data":"AAAA"}`))
	if _, err := s.Load("alice@example.com"); err == nil {
		t.Error("a login sealed by an unknown method loaded")
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Errorf("List shows an unreadable profile: %+v", list)
	}
	if got := s.Unreadable(); len(got) != 1 || got[0] != "alice@example.com" {
		t.Errorf("Unreadable = %q", got)
	}
}
