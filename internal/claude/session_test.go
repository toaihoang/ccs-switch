package claude

import (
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
	if string(got.Credentials) != string(want.Credentials) {
		t.Errorf("credentials = %s, want %s", got.Credentials, want.Credentials)
	}
	if got.AccountInfo().UUID != "new" {
		t.Errorf("oauthAccount not replaced: %s", got.Account)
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
		t.Errorf("case-different project keys merged: %v", projects)
	}

	var html string
	if err := json.Unmarshal(cfg["html"], &html); err != nil || html != "<b>&</b>" {
		t.Errorf("html = %q, err %v", html, err)
	}
	if string(cfg["numStartups"]) != "42" {
		t.Errorf("numStartups = %s", cfg["numStartups"])
	}
}

func TestReadSessionNotLoggedIn(t *testing.T) {
	if _, err := ReadSession(tempPaths(t)); !errors.Is(err, ErrNotLoggedIn) {
		t.Errorf("err = %v, want ErrNotLoggedIn", err)
	}
}

func TestParseToken(t *testing.T) {
	tok := ParseToken([]byte(`{"claudeAiOauth":{"subscriptionType":"max","refreshTokenExpiresAt":1800000000000}}`))
	if tok.Subscription != "max" {
		t.Errorf("subscription = %q", tok.Subscription)
	}
	if !tok.RefreshExpires.Equal(time.UnixMilli(1800000000000)) {
		t.Errorf("refresh expires = %v", tok.RefreshExpires)
	}

	if empty := ParseToken([]byte(`not json`)); !empty.RefreshExpires.IsZero() {
		t.Errorf("malformed input should give zero time, got %v", empty.RefreshExpires)
	}
}

func TestIsValidEmail(t *testing.T) {
	cases := map[string]bool{
		"alice@example.com":      true,
		"a.b+tag@sub.example.io": true,
		"a&calc@example.com":     false,
		"alice@example":          false,
		`"alice"@example.com`:    false,
	}
	for in, want := range cases {
		if got := IsValidEmail(in); got != want {
			t.Errorf("IsValidEmail(%q) = %v, want %v", in, got, want)
		}
	}
}
