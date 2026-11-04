package claude

import (
	"encoding/json"
	"time"
)

// Account is the human-readable part of an "oauthAccount" value.
type Account struct {
	UUID  string
	Email string
	Plan  string
}

// Token is the human-readable part of a .credentials.json file.
type Token struct {
	Subscription string
	// RefreshExpires is when the refresh token stops working; zero when unknown.
	RefreshExpires time.Time
}

// ParseAccount extracts the fields ccs shows from a raw "oauthAccount" value.
// Unknown or malformed input yields the zero Account.
func ParseAccount(raw json.RawMessage) Account {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	return Account{
		UUID:  stringField(m, "accountUuid"),
		Email: stringField(m, "emailAddress"),
		Plan:  stringField(m, "planDisplayName"),
	}
}

// ParseToken extracts the fields ccs shows from a raw .credentials.json file.
// Unknown or malformed input yields the zero Token.
func ParseToken(raw []byte) Token {
	var c struct {
		ClaudeAiOauth struct {
			SubscriptionType      string  `json:"subscriptionType"`
			RefreshTokenExpiresAt float64 `json:"refreshTokenExpiresAt"`
		} `json:"claudeAiOauth"`
	}
	_ = json.Unmarshal(raw, &c)

	t := Token{Subscription: c.ClaudeAiOauth.SubscriptionType}
	if ms := int64(c.ClaudeAiOauth.RefreshTokenExpiresAt); ms > 0 {
		t.RefreshExpires = time.UnixMilli(ms)
	}
	return t
}

// stringField returns m[key] when it is a string, and "" otherwise.
func stringField(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}
