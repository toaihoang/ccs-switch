package claude

import (
	"encoding/json"
	"time"
)

// usageKey is where Claude Code caches the plan limits of the signed-in account in .claude.json.
const usageKey = "cachedUsageUtilization"

// Limit is one usage window: Percent of the allowance used until ResetsAt.
type Limit struct {
	Percent  float64
	ResetsAt time.Time
}

// Usage is the readable part of a cached usage snapshot.
type Usage struct {
	AccountUUID string
	FetchedAt   time.Time
	// Session is the five-hour window; nil when none has started.
	Session *Limit
	Weekly  *Limit
}

type limitJSON struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
}

// ParseUsage returns the zero Usage for malformed input.
func ParseUsage(raw []byte) Usage {
	var c struct {
		FetchedAtMs float64 `json:"fetchedAtMs"`
		AccountUUID string  `json:"accountUuid"`
		Utilization struct {
			FiveHour *limitJSON `json:"five_hour"`
			SevenDay *limitJSON `json:"seven_day"`
		} `json:"utilization"`
	}
	_ = json.Unmarshal(raw, &c)

	u := Usage{
		AccountUUID: c.AccountUUID,
		Session:     c.Utilization.FiveHour.limit(),
		Weekly:      c.Utilization.SevenDay.limit(),
	}
	if ms := int64(c.FetchedAtMs); ms > 0 {
		u.FetchedAt = time.UnixMilli(ms)
	}
	return u
}

func (l *limitJSON) limit() *Limit {
	if l == nil {
		return nil
	}
	resets, _ := time.Parse(time.RFC3339Nano, l.ResetsAt)
	return &Limit{Percent: l.Utilization, ResetsAt: resets}
}

// Known reports whether u holds a snapshot at all.
func (u Usage) Known() bool {
	return !u.FetchedAt.IsZero()
}

// At returns the share used at now: a window whose reset time has passed is empty again.
func (l *Limit) At(now time.Time) float64 {
	if l == nil || (!l.ResetsAt.IsZero() && now.After(l.ResetsAt)) {
		return 0
	}
	return l.Percent
}
