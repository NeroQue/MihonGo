package engine

import (
	"context"
	"time"
)

// Status is what the app knows about the engine at one moment. It is a value,
// so the settings screen and the health screen can hold it without a request
// on every draw.
type Status struct {
	URL       string
	Reachable bool
	Err       string
	CheckedAt time.Time
	Sources   []Source
}

// Word is the short form used in a row or a log line.
func (s Status) Word() string {
	if s.Reachable {
		return "ok"
	}
	return "unreachable"
}

// Probe asks the engine for its sources. The call is small, so it is safe on
// the settings screen and on startup.
type Probe struct {
	Client *Client
	Now    func() time.Time
}

// Check returns a status even when the engine is down; the error goes in Err.
func (p Probe) Check(ctx context.Context) Status {
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	checked := now().UTC()
	if p.Client == nil {
		return Status{Err: "no engine client", CheckedAt: checked}
	}
	st := Status{URL: p.Client.Base.String(), CheckedAt: checked}
	list, err := p.Client.Sources(ctx)
	if err != nil {
		st.Err = err.Error()
		return st
	}
	st.Reachable = true
	st.Sources = list
	return st
}
