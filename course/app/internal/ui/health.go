package ui

import (
	"fmt"
	"time"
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
	Sources []SourceHealth
	Theme   Theme
}

func (h *HealthScreen) SetTheme(name string) {
	h.Theme = ThemeByName(name)
}

func (h *HealthScreen) Rows() []string {
	out := make([]string, 0, len(h.Sources))
	for _, source := range h.Sources {
		out = append(out, source.Row())
	}
	return out
}
