package syncer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const Version = 1

// Record is one syncable item.
type Record struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Version time.Time `json:"version"`
	Payload []byte    `json:"payload,omitempty"`
	Deleted bool      `json:"deleted,omitempty"`
}

// Store is local persistence.
type Store interface {
	All() ([]Record, error)
	Get(id string) (Record, error)
	Put(Record) error
	Delete(id string) error
}

// Remote is the cloud side.
type Remote interface {
	Pull(since time.Time) ([]Record, error)
	Push(records []Record) error
}

// JSONStore persists records to a JSON file.
type JSONStore struct {
	path string
	mu   sync.Mutex
}

type storeFile struct {
	Version int      `json:"version"`
	Records []Record `json:"records"`
}

func NewStore(path string) (*JSONStore, error) {
	if path == "" {
		return nil, errors.New("syncer: empty path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("syncer: mkdir: %w", err)
	}
	s := &JSONStore{path: path}
	if err := s.ensure(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *JSONStore) ensure() error {
	if _, err := os.Stat(s.path); errors.Is(err, os.ErrNotExist) {
		return s.write(storeFile{Version: Version, Records: []Record{}})
	}
	return nil
}

func (s *JSONStore) read() (storeFile, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return storeFile{Version: Version, Records: []Record{}}, nil
	}
	if err != nil {
		return storeFile{}, fmt.Errorf("syncer: read: %w", err)
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return storeFile{}, fmt.Errorf("syncer: decode: %w", err)
	}
	if f.Records == nil {
		f.Records = []Record{}
	}
	return f, nil
}

func (s *JSONStore) write(f storeFile) error {
	f.Version = Version
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("syncer: encode: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("syncer: write: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("syncer: rename: %w", err)
	}
	return nil
}

func (s *JSONStore) All() ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.read()
	if err != nil {
		return nil, err
	}
	out := make([]Record, len(f.Records))
	copy(out, f.Records)
	return out, nil
}

func (s *JSONStore) Get(id string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.read()
	if err != nil {
		return Record{}, err
	}
	for _, r := range f.Records {
		if r.ID == id {
			return r, nil
		}
	}
	return Record{}, fmt.Errorf("syncer: not found: %s", id)
}

func (s *JSONStore) Put(r Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.read()
	if err != nil {
		return err
	}
	for i, existing := range f.Records {
		if existing.ID == r.ID {
			f.Records[i] = r
			return s.write(f)
		}
	}
	f.Records = append(f.Records, r)
	return s.write(f)
}

func (s *JSONStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.read()
	if err != nil {
		return err
	}
	for i, r := range f.Records {
		if r.ID == id {
			f.Records[i].Deleted = true
			f.Records[i].Version = time.Now().UTC()
			return s.write(f)
		}
	}
	return nil
}

// InMemoryRemote is a test remote.
type InMemoryRemote struct {
	mu      sync.Mutex
	records map[string]Record
}

func NewInMemoryRemote() *InMemoryRemote {
	return &InMemoryRemote{records: map[string]Record{}}
}

func (r *InMemoryRemote) Pull(since time.Time) ([]Record, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Record
	for _, rec := range r.records {
		if rec.Version.After(since) {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (r *InMemoryRemote) Push(records []Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rec := range records {
		existing, ok := r.records[rec.ID]
		if !ok || rec.Version.After(existing.Version) {
			r.records[rec.ID] = rec
		}
	}
	return nil
}

func (r *InMemoryRemote) All() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Record, 0, len(r.records))
	for _, rec := range r.records {
		out = append(out, rec)
	}
	return out
}

// Report summarizes a sync run.
type Report struct {
	Pulled    int
	Pushed    int
	Conflicts int
	Deleted   int
}

// Engine runs sync between local and remote.
type Engine struct {
	local     Store
	remote    Remote
	now       func() time.Time
	lastSync  time.Time
	hasSynced bool
}

func NewEngine(local Store, remote Remote) *Engine {
	return &Engine{local: local, remote: remote, now: time.Now}
}

// Sync performs one full sync cycle and returns a report.
func (e *Engine) Sync() (Report, error) {
	now := e.now().UTC()
	var rep Report

	// pull remote changes
	since := time.Time{}
	if e.hasSynced {
		since = e.lastSync
	}
	remoteChanges, err := e.remote.Pull(since)
	if err != nil {
		return rep, fmt.Errorf("syncer: pull: %w", err)
	}
	localRecords, err := e.local.All()
	if err != nil {
		return rep, fmt.Errorf("syncer: local all: %w", err)
	}
	localByID := map[string]Record{}
	for _, r := range localRecords {
		localByID[r.ID] = r
	}

	// merge remote into local
	for _, r := range remoteChanges {
		rep.Pulled++
		local, ok := localByID[r.ID]
		if !ok {
			if r.Deleted {
				continue
			}
			if err := e.local.Put(r); err != nil {
				return rep, err
			}
			localByID[r.ID] = r
			continue
		}
		// conflict resolution: newer version wins
		if r.Version.After(local.Version) {
			if r.Deleted {
				e.local.Delete(r.ID)
				rep.Deleted++
			} else {
				e.local.Put(r)
			}
			rep.Conflicts++
		} else if local.Version.After(r.Version) {
			// local wins; will push
		} else {
			// equal versions: keep local
		}
	}

	// push local changes
	var toPush []Record
	for _, r := range localRecords {
		if !e.hasSynced || r.Version.After(e.lastSync) {
			toPush = append(toPush, r)
		}
	}
	// also push records added during merge? skip for simplicity
	if len(toPush) > 0 {
		if err := e.remote.Push(toPush); err != nil {
			return rep, fmt.Errorf("syncer: push: %w", err)
		}
		rep.Pushed = len(toPush)
	}

	e.lastSync = now
	e.hasSynced = true
	return rep, nil
}

// LastSync returns the last successful sync time.
func (e *Engine) LastSync() time.Time { return e.lastSync }
func (e *Engine) HasSynced() bool     { return e.hasSynced }
