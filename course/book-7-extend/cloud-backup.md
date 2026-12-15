# 102. Cloud backup and restore

**Time:** 60 min
**Builds on:** [Lesson 62 ,  Product checkpoint](../book-5-product/62-product-checkpoint.md) and [Lesson 95 ,  Cloud sync](cloud-sync.md). You need: a backup file and a remote store.

A backup that lives only on the device is not a backup. Cloud backup uploads the backup file to a remote store and downloads it again on a new device. The store must verify the download, because a corrupted backup is worse than no backup.

## What you build

![cloud-backup](../images/cloud-backup.png)

You build a store that manages named backups in cloud storage. It uploads bytes under a key, records size and checksum in a local manifest, downloads and verifies, and deletes. The transport is an [[interface](../reference/glossary.md#interface)](../reference/glossary.md#interface), so tests use an in-memory transport.

The app file is `internal/cloudbackup/cloudbackup.go`. It defines `Backup`, `Transport`, `InMemoryTransport` and `Store`. The app file `cmd/yomu/main.go` calls `Backup` and `Restore` during startup.

Three decisions matter. First, the transport is an interface: the store never touches HTTP. Second, a manifest on disk remembers what was uploaded, so restore does not need to list the remote. Third, a checksum mismatch on restore returns an error instead of bad data.

## Type this

Start with the transport interface.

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

type Transport interface {
	Upload(key string, data []byte) error
	Download(key string) ([]byte, error)
	Delete(key string) error
	List() ([]string, error)
}
```

An in-memory transport implements it for tests.

```go
type InMemoryTransport struct {
	data map[string][]byte
}

func (t *InMemoryTransport) Upload(key string, d []byte) error {
	cp := make([]byte, len(d))
	copy(cp, d)
	t.data[key] = cp
	return nil
}

func (t *InMemoryTransport) Download(key string) ([]byte, error) {
	d, ok := t.data[key]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := make([]byte, len(d))
	copy(cp, d)
	return cp, nil
}
```

A backup records key, size, checksum and creation time.

```go
type Backup struct {
	Key      string    `json:"key"`
	Size     int64     `json:"size"`
	Checksum string    `json:"checksum"`
	Created  time.Time `json:"created"`
}
```

The store holds a manifest in memory and on disk.

```go
type Store struct {
	path      string
	transport Transport
	backups   map[string]Backup
}

func New(path string, transport Transport) (*Store, error) {
	if path == "" {
		return nil, errors.New("cloudbackup: empty path")
	}
	if transport == nil {
		return nil, errors.New("cloudbackup: nil transport")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, transport: transport, backups: map[string]Backup{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Backups []Backup `json:"backups"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	for _, b := range f.Backups {
		s.backups[b.Key] = b
	}
	return s, nil
}
```

Backing up uploads first, then records.

```go
func (s *Store) Backup(key string, data []byte) (Backup, error) {
	if key == "" {
		return Backup{}, errors.New("cloudbackup: empty key")
	}
	if err := s.transport.Upload(key, data); err != nil {
		return Backup{}, err
	}
	b := Backup{Key: key, Size: int64(len(data)), Checksum: checksum(data)}
	s.backups[key] = b
	s.save()
	return b, nil
}
```

Restoring downloads and verifies.

```go
func (s *Store) Restore(key string) ([]byte, error) {
	data, err := s.transport.Download(key)
	if err != nil {
		return nil, err
	}
	if b, ok := s.backups[key]; ok && checksum(data) != b.Checksum {
		return nil, errors.New("cloudbackup: checksum mismatch")
	}
	return data, nil
}
```

Deleting removes from both cloud and manifest.

```go
func (s *Store) Delete(key string) error {
	if err := s.transport.Delete(key); err != nil {
		return err
	}
	delete(s.backups, key)
	return s.save()
}
```

## See this

```
restored: hello
```

## What you learned

- A transport is an interface; the store does not care how bytes move.
- Record the checksum at backup time and check it at restore time.
- A local manifest remembers what you stored.
- Upload before recording, so a failed upload leaves no stale record.
- Delete from both sides to stay consistent.

## Your task

Create `internal/cloudbackup/cloudbackup.go` with `Backup`, `Transport`, `InMemoryTransport` and `Store`. Implement `New`, `Backup`, `Restore`, `Delete`, `List`, `Has` and `Count`. Wire it into `cmd/yomu/main.go` for a round trip. Write tests for: empty path rejected, nil transport rejected, backup and restore, missing key, checksum mismatch, delete, list, manifest round trip, missing file, corrupt manifest, empty key. Run `go test ./internal/cloudbackup/`.
EOF
echo done