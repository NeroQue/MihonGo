# Offline prefetch cache

**Time:** 30 min

This is an extra lesson. It shows how to cache downloaded pages on disk and evict old ones when space runs low.

## What you build

A small cache that stores bytes under a key, checks a checksum on read, and evicts the least recently used entry when full.

## Type this

```go
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

type Entry struct {
	Key        string
	Size       int64
	Checksum   string
	LastAccess int64
}

type Cache struct {
	dir      string
	maxBytes int64
	entries  map[string]Entry
	used     int64
	clock    int64
}

func New(dir string, max int64) *Cache {
	os.MkdirAll(dir, 0755)
	return &Cache{dir: dir, maxBytes: max, entries: map[string]Entry{}}
}

func (c *Cache) path(key string) string { return filepath.Join(c.dir, key+".bin") }

func checksum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func (c *Cache) Add(key string, data []byte) {
	for c.used+int64(len(data)) > c.maxBytes && len(c.entries) > 0 {
		// evict oldest
		var oldest string
		var oldestTime int64
		first := true
		for k, e := range c.entries {
			if first || e.LastAccess < oldestTime {
				oldest = k
				oldestTime = e.LastAccess
				first = false
			}
		}
		delete(c.entries, oldest)
		c.used -= c.entries[oldest].Size
		os.Remove(c.path(oldest))
	}
	c.clock++
	c.entries[key] = Entry{Key: key, Size: int64(len(data)), Checksum: checksum(data), LastAccess: c.clock}
	c.used += int64(len(data))
	os.WriteFile(c.path(key), data, 0644)
}

func (c *Cache) Get(key string) ([]byte, error) {
	e, ok := c.entries[key]
	if !ok {
		return nil, fmt.Errorf("missing %s", key)
	}
	data, err := os.ReadFile(c.path(key))
	if err != nil {
		return nil, err
	}
	if checksum(data) != e.Checksum {
		delete(c.entries, key)
		c.used -= e.Size
		os.Remove(c.path(key))
		return nil, fmt.Errorf("checksum mismatch")
	}
	c.clock++
	e.LastAccess = c.clock
	c.entries[key] = e
	return data, nil
}

func main() {
	dir, _ := os.MkdirTemp("", "cache")
	c := New(dir, 10)
	c.Add("a", []byte("12345"))
	c.Add("b", []byte("12345"))
	c.Add("c", []byte("12345")) // evicts a
	if _, err := c.Get("a"); err == nil {
		fmt.Println("a still there (unexpected)")
	} else {
		fmt.Println("a evicted")
	}
	d, _ := c.Get("b")
	fmt.Printf("b: %s\n", string(d))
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
EOF
echo done