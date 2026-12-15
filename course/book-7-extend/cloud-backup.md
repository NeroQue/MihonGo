# Cloud backup and restore

**Time:** 30 min

This is an extra lesson. It shows how to back up data to a remote store and restore it later, with a checksum to catch corruption.

## What you build

A small store that uploads bytes under a key, records the size and checksum, and downloads them again with verification.

## Type this

```go
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Backup struct {
	Key      string `json:"key"`
	Size     int64  `json:"size"`
	Checksum string `json:"checksum"`
}

type manifestFile struct {
	Backups []Backup `json:"backups"`
}

type Transport struct {
	data map[string][]byte
}

func NewTransport() *Transport { return &Transport{data: map[string][]byte{}} }

func (t *Transport) Upload(key string, d []byte) error {
	cp := make([]byte, len(d))
	copy(cp, d)
	t.data[key] = cp
	return nil
}

func (t *Transport) Download(key string) ([]byte, error) {
	d, ok := t.data[key]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := make([]byte, len(d))
	copy(cp, d)
	return cp, nil
}

type Store struct {
	path      string
	transport *Transport
	backups   map[string]Backup
}

func New(path string, tr *Transport) (*Store, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, transport: tr, backups: map[string]Backup{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f manifestFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	for _, b := range f.Backups {
		s.backups[b.Key] = b
	}
	return s, nil
}

func (s *Store) save() error {
	f := manifestFile{}
	for _, b := range s.backups {
		f.Backups = append(f.Backups, b)
	}
	sort.Slice(f.Backups, func(i, j int) bool { return f.Backups[i].Key < f.Backups[j].Key })
	data, _ := json.MarshalIndent(f, "", "  ")
	tmp := s.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	return os.Rename(tmp, s.path)
}

func checksum(d []byte) string {
	h := sha256.Sum256(d)
	return hex.EncodeToString(h[:])
}

func (s *Store) Backup(key string, data []byte) error {
	if err := s.transport.Upload(key, data); err != nil {
		return err
	}
	s.backups[key] = Backup{Key: key, Size: int64(len(data)), Checksum: checksum(data)}
	return s.save()
}

func (s *Store) Restore(key string) ([]byte, error) {
	data, err := s.transport.Download(key)
	if err != nil {
		return nil, err
	}
	if b, ok := s.backups[key]; ok && checksum(data) != b.Checksum {
		return nil, errors.New("checksum mismatch")
	}
	return data, nil
}

func main() {
	dir, _ := os.MkdirTemp("", "cb")
	path := filepath.Join(dir, "cb.json")
	tr := NewTransport()
	s, _ := New(path, tr)
	s.Backup("backup.json", []byte("hello"))
	data, _ := s.Restore("backup.json")
	fmt.Println("restored:", string(data))
}
```

## See this

```
restored: hello
```

## What you learned

- A transport is an interface; the store does not care how bytes move.
- Record the checksum at backup time and check it at restore time.
- A local manifest remembers what you stored, even after restart.
EOF
echo done