package prefetch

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

type Entry struct {
	Key        string    `json:"key"`
	Size       int64     `json:"size"`
	Checksum   string    `json:"checksum"`
	LastAccess time.Time `json:"lastAccess"`
}

type indexFile struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// Cache stores downloaded payloads on disk with an LRU eviction policy.
type Cache struct {
	dir      string
	maxBytes int64
	mu       sync.Mutex
	now      func() time.Time
	entries  map[string]Entry
}

func New(dir string, maxBytes int64) (*Cache, error) {
	if dir == "" {
		return nil, errors.New("prefetch: empty dir")
	}
	if maxBytes <= 0 {
		maxBytes = 1 << 30 // 1 GiB default
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("prefetch: mkdir: %w", err)
	}
	c := &Cache{dir: dir, maxBytes: maxBytes, now: time.Now, entries: map[string]Entry{}}
	if err := c.load(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Cache) indexPath() string { return filepath.Join(c.dir, "index.json") }
func (c *Cache) dataPath(key string) string {
	safe := sanitize(key)
	return filepath.Join(c.dir, safe+".bin")
}

func sanitize(key string) string {
	var b []byte
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b = append(b, byte(r))
		} else {
			b = append(b, '_')
		}
	}
	if len(b) == 0 {
		return "item"
	}
	return string(b)
}

func (c *Cache) load() error {
	data, err := os.ReadFile(c.indexPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("prefetch: read index: %w", err)
	}
	var idx indexFile
	if err := json.Unmarshal(data, &idx); err != nil {
		return fmt.Errorf("prefetch: decode index: %w", err)
	}
	for _, e := range idx.Entries {
		c.entries[e.Key] = e
	}
	return nil
}

func (c *Cache) save() error {
	idx := indexFile{Version: Version}
	for _, e := range c.entries {
		idx.Entries = append(idx.Entries, e)
	}
	sort.Slice(idx.Entries, func(i, j int) bool { return idx.Entries[i].Key < idx.Entries[j].Key })
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("prefetch: encode: %w", err)
	}
	tmp := c.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("prefetch: write: %w", err)
	}
	return os.Rename(tmp, c.indexPath())
}

func checksum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Add stores data under key, evicting LRU entries if needed.
func (c *Cache) Add(key string, data []byte) error {
	if key == "" {
		return errors.New("prefetch: empty key")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	sum := checksum(data)
	// remove existing entry first
	if _, ok := c.entries[key]; ok {
		os.Remove(c.dataPath(key))
		delete(c.entries, key)
	}
	// evict until there is room
	for c.usedBytes()+int64(len(data)) > c.maxBytes && len(c.entries) > 0 {
		if err := c.evictOne(); err != nil {
			return err
		}
	}
	if err := os.WriteFile(c.dataPath(key), data, 0644); err != nil {
		return fmt.Errorf("prefetch: write data: %w", err)
	}
	c.entries[key] = Entry{Key: key, Size: int64(len(data)), Checksum: sum, LastAccess: c.now().UTC()}
	return c.save()
}

func (c *Cache) usedBytes() int64 {
	var n int64
	for _, e := range c.entries {
		n += e.Size
	}
	return n
}

func (c *Cache) evictOne() error {
	// find LRU
	var oldest string
	var oldestTime time.Time
	first := true
	for k, e := range c.entries {
		if first || e.LastAccess.Before(oldestTime) {
			oldest = k
			oldestTime = e.LastAccess
			first = false
		}
	}
	if oldest == "" {
		return errors.New("prefetch: nothing to evict")
	}
	os.Remove(c.dataPath(oldest))
	delete(c.entries, oldest)
	return nil
}

// Get returns cached data, verifying its checksum. Updates last access.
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
		// corrupt; remove
		os.Remove(c.dataPath(key))
		delete(c.entries, key)
		c.save()
		return nil, fmt.Errorf("prefetch: checksum mismatch for %s", key)
	}
	e.LastAccess = c.now().UTC()
	c.entries[key] = e
	c.save()
	return data, nil
}

// Has reports whether key is cached.
func (c *Cache) Has(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.entries[key]
	return ok
}

// Remove deletes a cached entry.
func (c *Cache) Remove(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; !ok {
		return nil
	}
	os.Remove(c.dataPath(key))
	delete(c.entries, key)
	return c.save()
}

// Clear removes all cached entries.
func (c *Cache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		os.Remove(c.dataPath(k))
	}
	c.entries = map[string]Entry{}
	return c.save()
}

// Size returns total cached bytes.
func (c *Cache) Size() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.usedBytes()
}

// Count returns number of cached entries.
func (c *Cache) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
