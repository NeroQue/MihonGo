# 94. Offline prefetch

**Time:** 60 min
**Builds on:** [Lesson 59 ,  Download and offline](../book-5-product/59-download-offline.md) and [Lesson 74 ,  Pages](../book-7-extend/74-pages.md). You need: a chapter ID and a page list.

A reader on a train has no network. Prefetch downloads the next chapters while online and stores them on disk, so reading keeps working offline. The cache must evict old chapters when space runs low, and it must detect a corrupted file instead of showing garbage.

## What you build

![offline-prefetch](../images/offline-prefetch.png)

You build a cache that stores bytes under a key on disk. It records size and a SHA-256 checksum. On read it verifies the checksum. When full, it evicts the least recently used entry.

The app file is `internal/prefetch/prefetch.go`. It defines `Cache` and `Entry`. Later lessons add a prefetch queue that calls `Cache.Add` for the next chapters.

Three decisions matter. First, store on disk, not in memory: a restart keeps the cache. Second, evict by last access time, not by insertion order: a chapter the user keeps re-reading stays. Third, a checksum mismatch removes the entry: a bad file is treated as missing.

## Type this

Start with the entry and the cache.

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
	"sync"
	"time"
)

type Entry struct {
	Key        string    `json:"key"`
	Size       int64     `json:"size"`
	Checksum   string    `json:"checksum"`
	LastAccess time.Time `json:"lastAccess"`
}

type Cache struct {
	dir      string
	maxBytes int64
	mu       sync.Mutex
	now      func() time.Time
	entries  map[string]Entry
}
```

Creating the cache loads the index. A missing index means an empty cache.

```go
func New(dir string, maxBytes int64) (*Cache, error) {
	if dir == "" {
		return nil, errors.New("prefetch: empty dir")
	}
	if maxBytes <= 0 {
		maxBytes = 1 << 30
	}
	os.MkdirAll(dir, 0755)
	c := &Cache{dir: dir, maxBytes: maxBytes, now: time.Now, entries: map[string]Entry{}}
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	var idx struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	for _, e := range idx.Entries {
		c.entries[e.Key] = e
	}
	return c, nil
}
```

Adding evicts until there is room. The eviction picks the entry with the oldest last access.

```go
func (c *Cache) Add(key string, data []byte) error {
	if key == "" {
		return errors.New("prefetch: empty key")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	sum := checksum(data)
	if _, ok := c.entries[key]; ok {
		os.Remove(c.dataPath(key))
		delete(c.entries, key)
	}
	for c.usedBytes()+int64(len(data)) > c.maxBytes && len(c.entries) > 0 {
		if err := c.evictOne(); err != nil {
			return err
		}
	}
	if err := os.WriteFile(c.dataPath(key), data, 0644); err != nil {
		return err
	}
	c.entries[key] = Entry{Key: key, Size: int64(len(data)), Checksum: sum, LastAccess: c.now().UTC()}
	return c.save()
}
```

Reading verifies the checksum. A mismatch removes the entry and returns an error.

```go
func (c *Cache) Get(key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(c.dataPath(key))
	if err != nil {
		return nil, err
	}
	if checksum(data) != e.Checksum {
		os.Remove(c.dataPath(key))
		delete(c.entries, key)
		c.save()
		return nil, fmt.Errorf("prefetch: checksum mismatch")
	}
	e.LastAccess = c.now().UTC()
	c.entries[key] = e
	c.save()
	return data, nil
}
```

## See this

```
a evicted
b: 12345
```

## What you learned

- Store bytes on disk, not in memory.
- A checksum catches a corrupted file.
- Evict the least recently used entry when full.
- Touch the entry on read to keep it alive.
- A bad file is treated as missing.

## Your task

Create `internal/prefetch/prefetch.go` with `Cache` and `Entry`. Implement `New`, `Add`, `Get`, `Has`, `Remove`, `Clear`, `Size` and `Count`. Write tests for: add and get, missing key, checksum mismatch, LRU eviction, remove and clear, empty key rejected, round trip, missing dir created, empty path rejected, corrupt index. Run `go test ./internal/prefetch/`.
EOF
echo done