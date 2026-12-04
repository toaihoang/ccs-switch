package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Claude Code's own OAuth client; a saved token can only be refreshed by the
// client that issued it. Variables so tests can point them at a fake server.
var (
	tokenURL      = "https://platform.claude.com/v1/oauth/token" //nolint:gosec // G101: a public endpoint, not a credential.
	oauthClientID = "9d1c250a-e61b-44d9-88ed-5944d1962f5e"
)

const (
	oauthKey       = "claudeAiOauth"
	refreshTimeout = 15 * time.Second
	maxBody        = 1 << 20
)

// ErrRefreshRevoked means the server rejected the refresh token: the account
// has to sign in again.
var ErrRefreshRevoked = errors.New("refresh token rejected; sign in again")

// ErrNoRefreshToken means the credentials hold no refresh token to use.
var ErrNoRefreshToken = errors.New("no refresh token saved")

// Refresh trades the refresh token in creds for new tokens, the way Claude
// Code does, and returns creds with only the token fields replaced so unknown
// fields survive. The old refresh token stops working once this succeeds.
func Refresh(ctx context.Context, client *http.Client, creds []byte) ([]byte, error) {
	outer := map[string]json.RawMessage{}
	if err := json.Unmarshal(creds, &outer); err != nil {
		return nil, fmt.Errorf("credentials: invalid JSON: %w", err)
	}
	oauth := map[string]json.RawMessage{}
	if raw, ok := outer[oauthKey]; ok {
		if err := json.Unmarshal(raw, &oauth); err != nil {
			return nil, fmt.Errorf("credentials: invalid %s: %w", oauthKey, err)
		}
	}

	var refreshToken string
	_ = json.Unmarshal(oauth["refreshToken"], &refreshToken)
	if refreshToken == "" {
		return nil, ErrNoRefreshToken
	}
	var scopes []string
	_ = json.Unmarshal(oauth["scopes"], &scopes)

	resp, err := postRefresh(ctx, client, refreshToken, scopes)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	set := func(key string, v any) {
		oauth[key], _ = json.Marshal(v)
	}
	set("accessToken", resp.AccessToken)
	if resp.RefreshToken != "" {
		set("refreshToken", resp.RefreshToken)
	}
	set("expiresAt", now.Add(time.Duration(resp.ExpiresIn)*time.Second).UnixMilli())
	// Without a new lifetime the old date is kept, as Claude Code does.
	if resp.RefreshExpiresIn > 0 {
		set("refreshTokenExpiresAt", now.Add(time.Duration(resp.RefreshExpiresIn)*time.Second).UnixMilli())
	}
	if granted := strings.Fields(resp.Scope); len(granted) > 0 {
		set("scopes", granted)
	}

	if outer[oauthKey], err = json.Marshal(oauth); err != nil {
		return nil, err
	}
	return json.Marshal(outer)
}

type refreshResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int64  `json:"expires_in"`
	RefreshExpiresIn int64  `json:"refresh_token_expires_in"`
	Scope            string `json:"scope"`
	Error            string `json:"error"`
}

func postRefresh(ctx context.Context, client *http.Client, refreshToken string, scopes []string) (refreshResponse, error) {
	body := map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": refreshToken,
		"client_id":     oauthClientID,
	}
	if len(scopes) > 0 {
		// Asking for scopes the token never had is refused; ask for the same ones.
		body["scope"] = strings.Join(scopes, " ")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return refreshResponse{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewReader(payload))
	if err != nil {
		return refreshResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return refreshResponse{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return refreshResponse{}, err
	}
	var r refreshResponse
	_ = json.Unmarshal(data, &r)

	switch {
	case r.Error == "invalid_grant":
		return refreshResponse{}, ErrRefreshRevoked
	case res.StatusCode != http.StatusOK:
		reason := r.Error
		if reason == "" {
			reason = res.Status
		}
		return refreshResponse{}, fmt.Errorf("token refresh failed: %s", reason)
	case r.AccessToken == "" || r.ExpiresIn <= 0:
		return refreshResponse{}, errors.New("token refresh failed: malformed response")
	}
	return r, nil
}
