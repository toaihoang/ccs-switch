package cli

import (
	"encoding/json"
	"time"

	"toa/internal/claude"
	"toa/internal/profile"
)

// jsonFlag makes 'toa ls' print JSON for scripts.
const jsonFlag = "--json"

// jsonAccounts is the output of 'toa ls --json'. It never holds a token.
type jsonAccounts struct {
	Accounts []jsonAccount `json:"accounts"`
}

type jsonAccount struct {
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	Label        string     `json:"label,omitempty"`
	Organization string     `json:"organization,omitempty"`
	Plan         string     `json:"plan,omitempty"`
	Active       bool       `json:"active"`
	NeedsSignIn  bool       `json:"needsSignIn"`
	LoginExpires *time.Time `json:"loginExpires,omitempty"`
	Usage        *jsonUsage `json:"usage,omitempty"`
}

type jsonUsage struct {
	Session *jsonLimit `json:"session,omitempty"`
	Weekly  *jsonLimit `json:"weekly,omitempty"`
}

type jsonLimit struct {
	Percent  float64    `json:"percent"`
	ResetsAt *time.Time `json:"resetsAt,omitempty"`
}

func (a *App) printJSON(list []profile.Profile) error {
	active := a.activeUUID()
	now := time.Now()
	out := jsonAccounts{Accounts: make([]jsonAccount, 0, len(list))}
	for i := range list {
		p := &list[i]
		acc := jsonAccount{
			Name:         p.Name,
			Email:        p.Account.Email,
			Label:        p.Label,
			Organization: p.Account.OrgName,
			Plan:         planOf(p),
			Active:       p.Account.UUID != "" && p.Account.UUID == active,
			NeedsSignIn:  p.Revoked,
			LoginExpires: timeOrNil(p.Token.RefreshExpires),
		}
		if p.Usage.Known() {
			acc.Usage = &jsonUsage{Session: jsonLimitOf(p.Usage.Session, now), Weekly: jsonLimitOf(p.Usage.Weekly, now)}
		}
		out.Accounts = append(out.Accounts, acc)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	a.writeln(string(data))
	return nil
}

func jsonLimitOf(l *claude.Limit, now time.Time) *jsonLimit {
	if l == nil {
		return nil
	}
	return &jsonLimit{Percent: l.At(now), ResetsAt: timeOrNil(l.ResetsAt)}
}

func timeOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}
