package cloudbackup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const Version = 1

// Transport is the cloud side.
type Transport interface {
	Upload(key string, data []byte) error
	Download(key string) ([]byte, error)
	Delete(key string) error
	List() ([]string, error)
}

// InMemoryTransport is a test transport.
type InMemoryTransport struct {
	mu   sync.Mutex
	data map[string][]byte
}

func NewInMemoryTransport() *InMemoryTransport {
	return &InMemoryTransport{data: map[string][]byte{}}
}

func (t *InMemoryTransport) Upload(key string, data []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	cp := make([]byte, len(data))
	copy(cp, data)
	t.data[key] = cp
	return nil
}

func (t *InMemoryTransport) Download(key string) ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	d, ok := t.data[key]
	if !ok {
		return nil, os.ErrNotExist
	}
	cp := make([]byte, len(d))
	copy(cp, d)
	return cp, nil
}

func (t *InMemoryTransport) Delete(key string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.data, key)
	return nil
}

func (t *InMemoryTransport) List() ([]string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, 0, len(t.data))
	for k := range t.data {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// Backup is one stored backup entry.
type Backup struct {
	Key      string    `json:"key"`
	Size     int64     `json:"size"`
	Checksum string    `json:"checksum"`
	Created  time.Time `json:"created"`
}

type manifestFile struct {
	Version int      `json:"version"`
	Backups []Backup `json:"backups"`
}

// Store manages cloud backups with a local manifest.
type Store struct {
	path      string
	transport Transport
	mu        sync.Mutex
	backups   map[string]Backup
}

func New(path string, transport Transport) (*Store, error) {
	if path == "" {
		return nil, errors.New("cloudbackup: empty path")
	}
	if transport == nil {
		return nil, errors.New("cloudbackup: nil transport")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("cloudbackup: mkdir: %w", err)
	}
	s := &Store{path: path, transport: transport, backups: map[string]Backup{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cloudbackup: read: %w", err)
	}
	var f manifestFile
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("cloudbackup: decode: %w", err)
	}
	for _, b := range f.Backups {
		s.backups[b.Key] = b
	}
	return nil
}

func (s *Store) save() error {
	f := manifestFile{Version: Version}
	for _, b := range s.backups {
		f.Backups = append(f.Backups, b)
	}
	sort.Slice(f.Backups, func(i, j int) bool { return f.Backups[i].Key < f.Backups[j].Key })
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("cloudbackup: encode: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("cloudbackup: write: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("cloudbackup: rename: %w", err)
	}
	return nil
}

func checksum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Backup uploads data under key and records it.
func (s *Store) Backup(key string, data []byte) (Backup, error) {
	if key == "" {
		return Backup{}, errors.New("cloudbackup: empty key")
	}
	if err := s.transport.Upload(key, data); err != nil {
		return Backup{}, fmt.Errorf("cloudbackup: upload: %w", err)
	}
	b := Backup{Key: key, Size: int64(len(data)), Checksum: checksum(data), Created: time.Now().UTC()}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backups[key] = b
	if err := s.save(); err != nil {
		return Backup{}, err
	}
	return b, nil
}

// Restore downloads and verifies data under key.
func (s *Store) Restore(key string) ([]byte, error) {
	data, err := s.transport.Download(key)
	if err != nil {
		return nil, fmt.Errorf("cloudbackup: download: %w", err)
	}
	s.mu.Lock()
	b, ok := s.backups[key]
	s.mu.Unlock()
	if ok && checksum(data) != b.Checksum {
		return nil, errors.New("cloudbackup: checksum mismatch")
	}
	return data, nil
}

// Delete removes a backup from cloud and manifest.
func (s *Store) Delete(key string) error {
	if err := s.transport.Delete(key); err != nil {
		return fmt.Errorf("cloudbackup: delete: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.backups, key)
	return s.save()
}

// List returns recorded backups sorted by key.
func (s *Store) List() []Backup {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Backup, 0, len(s.backups))
	for _, b := range s.backups {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Has reports whether a backup is recorded.
func (s *Store) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.backups[key]
	return ok
}

// Count returns number of recorded backups.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.backups)
}