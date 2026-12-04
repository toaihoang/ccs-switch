package claude

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const savedCreds = `{"claudeAiOauth":{"accessToken":"old-access","refreshToken":"old-refresh",` +
	`"expiresAt":1,"refreshTokenExpiresAt":2,"scopes":["user:inference","user:profile"],` +
	`"subscriptionType":"max","rateLimitTier":"default_claude_max_20x"},"organizationUuid":"org-1"}`

// fakeTokenServer points the token endpoint at a test server answering with
// status and body, and records the last request body.
func fakeTokenServer(t *testing.T, status int, body string) map[string]string {
	t.Helper()
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request = %s with Content-Type %q", r.Method, r.Header.Get("Content-Type"))
		}
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &got); err != nil {
			t.Errorf("request body is not JSON: %s", data)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	oldURL := tokenURL
	tokenURL = srv.URL
	t.Cleanup(func() { tokenURL = oldURL })
	return got
}

func oauthOf(t *testing.T, creds []byte) map[string]any {
	t.Helper()
	var c map[string]any
	if err := json.Unmarshal(creds, &c); err != nil {
		t.Fatal(err)
	}
	o, _ := c[oauthKey].(map[string]any)
	return o
}

func TestRefreshReplacesOnlyTokenFields(t *testing.T) {
	req := fakeTokenServer(t, http.StatusOK, `{"access_token":"new-access","refresh_token":"new-refresh",`+
		`"expires_in":28800,"refresh_token_expires_in":2592000,"scope":"user:inference user:profile"}`)

	// Expiry times are stored in whole milliseconds, so compare from a whole millisecond.
	before := time.Now().Truncate(time.Millisecond)
	creds, err := Refresh(t.Context(), http.DefaultClient, []byte(savedCreds))
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": "old-refresh",
		"client_id":     oauthClientID,
		"scope":         "user:inference user:profile",
	}
	for k, v := range want {
		if req[k] != v {
			t.Errorf("request %s = %q, want %q", k, req[k], v)
		}
	}

	o := oauthOf(t, creds)
	if o["accessToken"] != "new-access" || o["refreshToken"] != "new-refresh" {
		t.Errorf("tokens not replaced: %v", o)
	}
	if o["subscriptionType"] != "max" || o["rateLimitTier"] != "default_claude_max_20x" {
		t.Errorf("other fields lost: %v", o)
	}
	var outer map[string]any
	_ = json.Unmarshal(creds, &outer)
	if outer["organizationUuid"] != "org-1" {
		t.Errorf("top-level field lost: %s", creds)
	}

	tok := ParseToken(creds)
	if d := tok.AccessExpires.Sub(before); d < 8*time.Hour || d > 8*time.Hour+time.Minute {
		t.Errorf("access expires in %v, want 8h", d)
	}
	if d := tok.RefreshExpires.Sub(before); d < 30*24*time.Hour || d > 30*24*time.Hour+time.Minute {
		t.Errorf("login expires in %v, want 30 days", d)
	}
}

func TestRefreshKeepsOldValuesTheServerDoesNotSend(t *testing.T) {
	fakeTokenServer(t, http.StatusOK, `{"access_token":"new-access","expires_in":3600}`)

	creds, err := Refresh(t.Context(), http.DefaultClient, []byte(savedCreds))
	if err != nil {
		t.Fatal(err)
	}
	o := oauthOf(t, creds)
	if o["refreshToken"] != "old-refresh" {
		t.Errorf("refreshToken = %v, want the old one kept", o["refreshToken"])
	}
	if o["refreshTokenExpiresAt"] != float64(2) {
		t.Errorf("refreshTokenExpiresAt = %v, want the old value kept", o["refreshTokenExpiresAt"])
	}
}

func TestRefreshErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		revoked bool
	}{
		{"invalid grant", http.StatusBadRequest, `{"error":"invalid_grant"}`, true},
		{"invalid scope", http.StatusBadRequest, `{"error":"invalid_scope"}`, false},
		{"server error", http.StatusBadGateway, `oops`, false},
		{"malformed", http.StatusOK, `{"access_token":""}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeTokenServer(t, tt.status, tt.body)
			_, err := Refresh(t.Context(), http.DefaultClient, []byte(savedCreds))
			if err == nil {
				t.Fatal("Refresh succeeded, want an error")
			}
			if got := errors.Is(err, ErrRefreshRevoked); got != tt.revoked {
				t.Errorf("errors.Is(%v, ErrRefreshRevoked) = %v, want %v", err, got, tt.revoked)
			}
		})
	}
}

func TestRefreshWithoutRefreshToken(t *testing.T) {
	_, err := Refresh(t.Context(), http.DefaultClient, []byte(`{"claudeAiOauth":{}}`))
	if !errors.Is(err, ErrNoRefreshToken) {
		t.Errorf("err = %v, want ErrNoRefreshToken", err)
	}
}
