package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toa/internal/claude"
)

func testSession(uuid, email string) claude.Session {
	return claude.Session{
		Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"` + uuid + `"}}`),
		Account:     json.RawMessage(`{"accountUuid":"` + uuid + `","emailAddress":"` + email + `"}`),
	}
}

// newTestStore gives the profiles account UUIDs "A", "B", ... in argument order.
func newTestStore(t *testing.T, emails ...string) *Store {
	t.Helper()
	s := NewStore(t.TempDir())
	for i, email := range emails {
		if err := s.Save(email, testSession(string(rune('A'+i)), email)); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := newTestStore(t)
	want := testSession("uuid-1", "alice@example.com")

	if err := s.Save("alice@example.com", want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Credentials, want.Credentials) || !bytes.Equal(got.Account, want.Account) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}

	var notFound *NotFoundError
	if _, err := s.Load("nobody"); !errors.As(err, &notFound) || notFound.Name != "nobody" {
		t.Errorf("Load(nobody) error = %v, want *NotFoundError for nobody", err)
	}
}

func TestResolve(t *testing.T) {
	s := newTestStore(t, "alice@example.com", "work1@example.com", "work2@example.com")

	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{input: "alice@example.com", want: "alice@example.com"},
		{input: "alice", want: "alice@example.com"},
		{input: "WORK1", want: "work1@example.com"},
		{input: "work", wantErr: true},
		{input: "nobody", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := s.Resolve(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Resolve(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Resolve(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFindByUUIDAndRemove(t *testing.T) {
	s := newTestStore(t, "alice@example.com", "bob@example.com")

	if name, ok := s.FindByUUID("B"); !ok || name != "bob@example.com" {
		t.Errorf("FindByUUID(B) = %q, %v; want bob@example.com, true", name, ok)
	}
	if err := s.Remove("bob@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.FindByUUID("B"); ok {
		t.Error("FindByUUID(B) found a profile after Remove")
	}
}

func TestMigrateLegacyRoot(t *testing.T) {
	t.Run("moves the old store", func(t *testing.T) {
		dir := t.TempDir()
		legacy, root := filepath.Join(dir, ".claude-switch"), filepath.Join(dir, ".toa")
		if err := NewStore(legacy).Save("alice@example.com", testSession("A", "alice@example.com")); err != nil {
			t.Fatal(err)
		}

		if err := migrateLegacyRoot(legacy, root); err != nil {
			t.Fatal(err)
		}
		if _, err := NewStore(root).Load("alice@example.com"); err != nil {
			t.Errorf("profile missing after migration: %v", err)
		}
		if _, err := os.Stat(legacy); !os.IsNotExist(err) {
			t.Errorf("legacy store still exists (err = %v)", err)
		}
	})

	t.Run("leaves both stores when the new one exists", func(t *testing.T) {
		dir := t.TempDir()
		legacy, root := filepath.Join(dir, ".claude-switch"), filepath.Join(dir, ".toa")
		for _, s := range []*Store{NewStore(legacy), NewStore(root)} {
			if err := s.Save("alice@example.com", testSession("A", "alice@example.com")); err != nil {
				t.Fatal(err)
			}
		}

		if err := migrateLegacyRoot(legacy, root); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(legacy); err != nil {
			t.Errorf("legacy store was touched: %v", err)
		}
	})

	t.Run("nothing to migrate", func(t *testing.T) {
		dir := t.TempDir()
		if err := migrateLegacyRoot(filepath.Join(dir, ".claude-switch"), filepath.Join(dir, ".toa")); err != nil {
			t.Errorf("migrateLegacyRoot() error = %v, want nil", err)
		}
	})
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"alice@example.com", false},
		{"work", false},
		{"a.b_c-d+e", false},
		{"", true},
		{".", true},
		{"..", true},
		{"...", true},
		{"-x", true},
		{"../evil", true},
		{`a\b`, true},
		{"a b", true},
		{"café", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateName(tt.name); (err != nil) != tt.wantErr {
				t.Errorf("ValidateName(%q) error = %v, wantErr %v", tt.name, err, tt.wantErr)
			}
		})
	}
}

func TestLockKeepsOutASecondProcess(t *testing.T) {
	s := newTestStore(t, "alice")

	unlock, err := s.Lock("alice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lock("alice"); !errors.Is(err, ErrLocked) {
		t.Errorf("second Lock: err = %v, want ErrLocked", err)
	}
	unlock()

	unlock, err = s.Lock("alice")
	if err != nil {
		t.Fatalf("Lock after unlock: %v", err)
	}
	unlock()
}

func TestLockTakesOverAStaleLock(t *testing.T) {
	s := newTestStore(t, "alice")
	path := filepath.Join(s.profileDir("alice"), lockFile)
	if err := os.WriteFile(path, nil, filePerm); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * staleLock)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	unlock, err := s.Lock("alice")
	if err != nil {
		t.Fatalf("Lock over a stale lock: %v", err)
	}
	unlock()
}

func TestRevokedMarkClearedBySavingNewCredentials(t *testing.T) {
	s := newTestStore(t, "alice")
	if err := s.MarkRevoked("alice"); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List()
	if len(list) != 1 || !list[0].Revoked {
		t.Fatalf("List = %+v, want alice marked revoked", list)
	}

	if err := s.SaveCredentials("alice", []byte(`{"claudeAiOauth":{"refreshToken":"new"}}`)); err != nil {
		t.Fatal(err)
	}
	if s.IsRevoked("alice") {
		t.Error("mark kept after new credentials were saved")
	}
	sess, err := s.Load("alice")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(sess.Credentials, []byte(`"new"`)) || len(sess.Account) == 0 {
		t.Errorf("SaveCredentials changed more than the token: %+v", sess)
	}
}

func TestSaveCredentialsNeedsAnExistingProfile(t *testing.T) {
	s := newTestStore(t)
	var notFound *NotFoundError
	if err := s.SaveCredentials("ghost", []byte(`{}`)); !errors.As(err, &notFound) {
		t.Errorf("err = %v, want NotFoundError", err)
	}
}

func TestRenameAndLabel(t *testing.T) {
	s := newTestStore(t, "alice", "bob")

	var notFound *NotFoundError
	if err := s.SetLabel("ghost", "x"); !errors.As(err, &notFound) {
		t.Errorf("SetLabel on a missing profile: err = %v", err)
	}
	if err := s.SetLabel("alice", "Work"); err != nil {
		t.Fatal(err)
	}

	var exists *ExistsError
	if err := s.Rename("alice", "bob"); !errors.As(err, &exists) {
		t.Errorf("Rename onto bob: err = %v, want ExistsError", err)
	}
	if err := s.Rename("ghost", "carol"); !errors.As(err, &notFound) {
		t.Errorf("Rename of a missing profile: err = %v, want NotFoundError", err)
	}

	if err := s.Rename("alice", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load("alice"); !errors.As(err, &notFound) {
		t.Error("old name still loads")
	}
	if got := s.Label("work"); got != "Work" {
		t.Errorf("label after rename = %q", got)
	}
	if name, ok := s.FindByUUID("A"); !ok || name != "work" {
		t.Errorf("FindByUUID = %q, %v", name, ok)
	}
}
