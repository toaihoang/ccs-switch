package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tempPaths(t *testing.T) Paths {
	t.Helper()
	dir := t.TempDir()
	return Paths{
		Credentials: filepath.Join(dir, ".credentials.json"),
		Config:      filepath.Join(dir, ".claude.json"),
		Settings:    filepath.Join(dir, "settings", "settings.json"),
	}
}

func TestWriteSessionKeepsOtherKeys(t *testing.T) {
	p := tempPaths(t)

	original := `{
  "projects": {"d:/WORK/x": {"a": 1}, "D:/WORK/x": {"a": 2}},
  "html": "<b>&</b>",
  "oauthAccount": {"accountUuid": "old", "emailAddress": "old@example.com"},
  "numStartups": 42
}`
	if err := os.WriteFile(p.Config, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	want := Session{
		Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"new"}}`),
		Account:     json.RawMessage(`{"accountUuid":"new","emailAddress":"new@example.com"}`),
	}
	if err := WriteSession(p, want); err != nil {
		t.Fatal(err)
	}

	got, err := ReadSession(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Credentials, want.Credentials) {
		t.Errorf("Credentials = %s, want %s", got.Credentials, want.Credentials)
	}
	if uuid := got.AccountInfo().UUID; uuid != "new" {
		t.Errorf("AccountInfo().UUID = %q, want %q", uuid, "new")
	}

	cfg, err := readConfig(p.Config)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg) != 4 {
		t.Errorf("top-level keys = %d, want 4", len(cfg))
	}

	var projects map[string]json.RawMessage
	if err := json.Unmarshal(cfg["projects"], &projects); err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Errorf("project keys differing only in case were merged: %v", projects)
	}

	var html string
	if err := json.Unmarshal(cfg["html"], &html); err != nil || html != "<b>&</b>" {
		t.Errorf("html = %q (err %v), want %q", html, err, "<b>&</b>")
	}
	if got := string(cfg["numStartups"]); got != "42" {
		t.Errorf("numStartups = %s, want 42", got)
	}
}

func TestReadSessionNotLoggedIn(t *testing.T) {
	if _, err := ReadSession(tempPaths(t)); !errors.Is(err, ErrNotLoggedIn) {
		t.Errorf("ReadSession() error = %v, want %v", err, ErrNotLoggedIn)
	}
}

func TestParseToken(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantSub string
		wantExp time.Time
	}{
		{
			name:    "full",
			raw:     `{"claudeAiOauth":{"subscriptionType":"max","refreshTokenExpiresAt":1800000000000}}`,
			wantSub: "max",
			wantExp: time.UnixMilli(1800000000000),
		},
		{name: "no expiry", raw: `{"claudeAiOauth":{"subscriptionType":"pro"}}`, wantSub: "pro"},
		{name: "malformed", raw: `not json`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseToken([]byte(tt.raw))
			if got.Subscription != tt.wantSub {
				t.Errorf("Subscription = %q, want %q", got.Subscription, tt.wantSub)
			}
			if !got.RefreshExpires.Equal(tt.wantExp) {
				t.Errorf("RefreshExpires = %v, want %v", got.RefreshExpires, tt.wantExp)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"alice@example.com", true},
		{"a.b+tag@sub.example.io", true},
		{"a&calc@example.com", false},
		{"alice@example", false},
		{`"alice"@example.com`, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := IsValidEmail(tt.in); got != tt.want {
				t.Errorf("IsValidEmail(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
