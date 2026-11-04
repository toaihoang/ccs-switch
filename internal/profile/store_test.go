package profile

import (
	"encoding/json"
	"errors"
	"testing"

	"claude-switch/internal/claude"
)

func session(uuid, email string) claude.Session {
	return claude.Session{
		Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"` + uuid + `"}}`),
		Account:     json.RawMessage(`{"accountUuid":"` + uuid + `","emailAddress":"` + email + `"}`),
	}
}

func newTestStore(t *testing.T, emails ...string) *Store {
	t.Helper()
	s := NewStore(t.TempDir())
	for i, email := range emails {
		if err := s.Save(email, session(string(rune('A'+i)), email)); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := newTestStore(t)
	want := session("uuid-1", "alice@example.com")

	if err := s.Save("alice@example.com", want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Credentials) != string(want.Credentials) || string(got.Account) != string(want.Account) {
		t.Errorf("round trip changed data: %+v", got)
	}

	if _, err := s.Load("nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Load(nobody) err = %v, want ErrNotFound", err)
	}
}

func TestResolve(t *testing.T) {
	s := newTestStore(t, "alice@example.com", "work1@example.com", "work2@example.com")

	cases := []struct {
		input, want string
		wantErr     bool
	}{
		{"alice@example.com", "alice@example.com", false},
		{"alice", "alice@example.com", false},
		{"WORK1", "work1@example.com", false},
		{"work", "", true},
		{"nobody", "", true},
	}
	for _, c := range cases {
		got, err := s.Resolve(c.input)
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("Resolve(%q) = %q, %v; want %q, err=%v", c.input, got, err, c.want, c.wantErr)
		}
	}
}

func TestFindByUUIDAndRemove(t *testing.T) {
	s := newTestStore(t, "alice@example.com", "bob@example.com")

	if name, ok := s.FindByUUID("B"); !ok || name != "bob@example.com" {
		t.Errorf("FindByUUID(B) = %q, %v", name, ok)
	}
	if err := s.Remove("bob@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.FindByUUID("B"); ok {
		t.Error("profile still found after Remove")
	}
}

func TestValidateName(t *testing.T) {
	valid := []string{"alice@example.com", "work", "a.b_c-d+e"}
	invalid := []string{"", ".", "..", "...", "-x", "../evil", `a\b`, "a b", "có-dấu"}

	for _, name := range valid {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range invalid {
		if err := ValidateName(name); err == nil {
			t.Errorf("ValidateName(%q) = nil, want error", name)
		}
	}
}
