package ui

import (
	"fmt"
	"time"

	"example.com/yomu/internal/engine"
)

type SourceHealth struct {
	ID        string
	Name      string
	Version   string
	Installed bool
	OK        bool
	CheckedAt time.Time
	Err       string
}

func (s SourceHealth) State() string {
	if !s.Installed {
		return "not installed"
	}
	if s.CheckedAt.IsZero() {
		return "not checked"
	}
	if s.OK {
		return "ok"
	}
	return "failed"
}

// CheckedLabel keeps the moment in UTC. A reader can compare it with the
// clock without guessing which time zone the app used.
func (s SourceHealth) CheckedLabel() string {
	if s.CheckedAt.IsZero() {
		return "not checked"
	}
	return "checked " + s.CheckedAt.UTC().Format("2006-01-02 15:04 UTC")
}

func (s SourceHealth) Row() string {
	row := fmt.Sprintf("%s · %s · %s", s.Name, s.Version, s.State())
	if s.State() == "failed" && s.Err != "" {
		row += ": " + s.Err
	}
	checked := s.CheckedLabel()
	if checked == s.State() {
		return row
	}
	return row + " · " + checked
}

type HealthScreen struct {
	Engine  engine.Status
	Sources []SourceHealth
	Theme   Theme
}

func (h *HealthScreen) SetTheme(name string) {
	h.Theme = ThemeByName(name)
}

// EngineRow is the first row: reachability, address and the moment of the
// check. A down engine keeps its error text, so the user can act on it.
func (h *HealthScreen) EngineRow() string {
	row := fmt.Sprintf("engine · %s · %s", h.Engine.URL, h.Engine.Word())
	if h.Engine.Reachable {
		row += fmt.Sprintf(" · %d source", len(h.Engine.Sources))
	} else if h.Engine.Err != "" {
		row += ": " + h.Engine.Err
	}
	if h.Engine.CheckedAt.IsZero() {
		return row
	}
	return row + " · checked " + h.Engine.CheckedAt.UTC().Format("2006-01-02 15:04 UTC")
}

func (h *HealthScreen) Rows() []string {
	out := make([]string, 0, len(h.Sources)+1)
	out = append(out, h.EngineRow())
	for _, source := range h.Sources {
		out = append(out, source.Row())
	}
	return out
}
