package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"claude-switch/internal/claude"
)

// testSession returns a minimal login for the given account.
func testSession(uuid, email string) claude.Session {
	return claude.Session{
		Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"` + uuid + `"}}`),
		Account:     json.RawMessage(`{"accountUuid":"` + uuid + `","emailAddress":"` + email + `"}`),
	}
}

// newTestStore returns a Store in a temp dir holding one profile per email,
// named after the email, with account UUIDs "A", "B", ... in order.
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

	if _, err := s.Load("nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Load(nobody) error = %v, want %v", err, ErrNotFound)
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
		{"có-dấu", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateName(tt.name); (err != nil) != tt.wantErr {
				t.Errorf("ValidateName(%q) error = %v, wantErr %v", tt.name, err, tt.wantErr)
			}
		})
	}
}
