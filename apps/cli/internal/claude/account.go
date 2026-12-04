package claude

import (
	"encoding/json"
	"strings"
	"time"
)

// Account is the readable part of an "oauthAccount" value.
type Account struct {
	UUID        string
	Email       string
	Plan        string
	DisplayName string
	OrgName     string
	OrgRole     string
	OrgType     string
}

// Personal reports whether the account belongs to a one-person organization
// (Free, Pro or Max) rather than a Team or Enterprise one.
func (a Account) Personal() bool {
	switch a.OrgType {
	case "claude_free", "claude_pro", "claude_max":
		return true
	}
	return strings.HasSuffix(a.OrgName, "'s Organization")
}

// Token is the readable part of a .credentials.json file.
type Token struct {
	Subscription   string
	RateLimitTier  string
	AccessExpires  time.Time
	RefreshExpires time.Time
}

// ParseAccount returns the zero Account for malformed input.
func ParseAccount(raw json.RawMessage) Account {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	return Account{
		UUID:        stringField(m, "accountUuid"),
		Email:       stringField(m, "emailAddress"),
		Plan:        stringField(m, "planDisplayName"),
		DisplayName: stringField(m, "displayName"),
		OrgName:     stringField(m, "organizationName"),
		OrgRole:     stringField(m, "organizationRole"),
		OrgType:     stringField(m, "organizationType"),
	}
}

// ParseToken returns the zero Token for malformed input.
func ParseToken(raw []byte) Token {
	var c struct {
		ClaudeAiOauth struct {
			SubscriptionType      string  `json:"subscriptionType"`
			RateLimitTier         string  `json:"rateLimitTier"`
			ExpiresAt             float64 `json:"expiresAt"`
			RefreshTokenExpiresAt float64 `json:"refreshTokenExpiresAt"`
		} `json:"claudeAiOauth"`
	}
	_ = json.Unmarshal(raw, &c)

	t := Token{
		Subscription:  c.ClaudeAiOauth.SubscriptionType,
		RateLimitTier: c.ClaudeAiOauth.RateLimitTier,
	}
	if ms := int64(c.ClaudeAiOauth.ExpiresAt); ms > 0 {
		t.AccessExpires = time.UnixMilli(ms)
	}
	if ms := int64(c.ClaudeAiOauth.RefreshTokenExpiresAt); ms > 0 {
		t.RefreshExpires = time.UnixMilli(ms)
	}
	return t
}

func stringField(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}
