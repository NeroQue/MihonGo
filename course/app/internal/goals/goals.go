package goals

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
)

const Version = 1

type Period string

const (
	PeriodDaily   Period = "daily"
	PeriodWeekly  Period = "weekly"
	PeriodMonthly Period = "monthly"
)

// Goal is a reading target.
type Goal struct {
	ID           string    `json:"id"`
	Period       Period    `json:"period"`
	TargetPages  int       `json:"targetPages"`
	TargetMinutes int      `json:"targetMinutes"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Progress is how much of a goal is done in its current window.
type Progress struct {
	Goal       Goal
	WindowStart time.Time
	WindowEnd   time.Time
	Pages       int
	Minutes     int
	Done        bool
}

// Store persists goals to a JSON file.
type Store struct {
	path string
	mu   sync.Mutex
	now  func() time.Time
}

type fileV1 struct {
	Version int    `json:"version"`
	Goals   []Goal `json:"goals"`
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("goals: empty path")
	}
	s := &Store{path: path, now: time.Now}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("goals: mkdir: %w", err)
	}
	return s, nil
}

func (s *Store) load() (fileV1, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return fileV1{Version: Version, Goals: []Goal{}}, nil
	}
	if err != nil {
		return fileV1{}, fmt.Errorf("goals: read: %w", err)
	}
	var f fileV1
	if err := json.Unmarshal(data, &f); err != nil {
		return fileV1{}, fmt.Errorf("goals: decode: %w", err)
	}
	if f.Goals == nil {
		f.Goals = []Goal{}
	}
	return f, nil
}

func (s *Store) save(f fileV1) error {
	f.Version = Version
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("goals: encode: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("goals: write: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("goals: rename: %w", err)
	}
	return nil
}

func (s *Store) Add(g Goal) (Goal, error) {
	if g.TargetPages < 0 || g.TargetMinutes < 0 {
		return Goal{}, errors.New("goals: negative target")
	}
	if g.TargetPages == 0 && g.TargetMinutes == 0 {
		return Goal{}, errors.New("goals: zero target")
	}
	if g.Period == "" {
		g.Period = PeriodDaily
	}
	if g.Period != PeriodDaily && g.Period != PeriodWeekly && g.Period != PeriodMonthly {
		return Goal{}, fmt.Errorf("goals: unknown period %q", g.Period)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.load()
	if err != nil {
		return Goal{}, err
	}
	if g.ID == "" {
		g.ID = fmt.Sprintf("g%d", len(f.Goals)+1)
	}
	if g.CreatedAt.IsZero() {
		g.CreatedAt = s.now().UTC()
	}
	f.Goals = append(f.Goals, g)
	if err := s.save(f); err != nil {
		return Goal{}, err
	}
	return g, nil
}

func (s *Store) List() ([]Goal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.load()
	if err != nil {
		return nil, err
	}
	out := append([]Goal(nil), f.Goals...)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.load()
	if err != nil {
		return err
	}
	idx := -1
	for i, g := range f.Goals {
		if g.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("goals: goal %q not found", id)
	}
	f.Goals = append(f.Goals[:idx], f.Goals[idx+1:]...)
	return s.save(f)
}

// Window returns the [start, end) window for a goal containing now.
func Window(g Goal, now time.Time) (time.Time, time.Time) {
	now = now.UTC()
	switch g.Period {
	case PeriodWeekly:
		// week starts Monday
		wd := now.Weekday()
		if wd == time.Sunday {
			wd = 7
		}
		start := now.AddDate(0, 0, -int(wd-time.Monday))
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 0, 7)
	case PeriodMonthly:
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 1, 0)
	default:
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 0, 1)
	}
}

// ProgressFor computes progress for a goal using reading events.
func ProgressFor(g Goal, events []domain.ReadingEvent, now time.Time) Progress {
	start, end := Window(g, now)
	p := Progress{Goal: g, WindowStart: start, WindowEnd: end}
	for _, e := range events {
		if e.At.Before(start) || !e.At.Before(end) {
			continue
		}
		p.Pages += e.Pages
		p.Minutes += e.Seconds / 60
	}
	p.Done = (g.TargetPages == 0 || p.Pages >= g.TargetPages) &&
		(g.TargetMinutes == 0 || p.Minutes >= g.TargetMinutes)
	return p
}

// Report builds progress for all goals.
func Report(store *Store, events []domain.ReadingEvent, now time.Time) ([]Progress, error) {
	goals, err := store.List()
	if err != nil {
		return nil, err
	}
	out := make([]Progress, 0, len(goals))
	for _, g := range goals {
		out = append(out, ProgressFor(g, events, now))
	}
	return out, nil
}

