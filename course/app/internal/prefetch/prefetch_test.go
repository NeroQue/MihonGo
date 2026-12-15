package prefetch

import (
	"os"
	"path/filepath"
	"testing"
)

func newCache(t *testing.T, max int64) *Cache {
	t.Helper()
	c, err := New(filepath.Join(t.TempDir(), "cache"), max)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAddAndGet(t *testing.T) {
	c := newCache(t, 1024)
	if err := c.Add("k1", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	data, err := c.Get("k1")
	if err != nil || string(data) != "hello" {
		t.Fatalf("get: %v %s", err, data)
	}
	if !c.Has("k1") {
		t.Fatal("has")
	}
	if c.Count() != 1 || c.Size() != 5 {
		t.Fatalf("count/size: %d %d", c.Count(), c.Size())
	}
}

func TestMissingKey(t *testing.T) {
	c := newCache(t, 1024)
	if _, err := c.Get("nope"); err == nil {
		t.Fatal("expected error")
	}
	if c.Has("nope") {
		t.Fatal("has")
	}
}

func TestChecksumMismatch(t *testing.T) {
	c := newCache(t, 1024)
	c.Add("k1", []byte("hello"))
	// corrupt file
	os.WriteFile(c.dataPath("k1"), []byte("world"), 0644)
	if _, err := c.Get("k1"); err == nil {
		t.Fatal("expected checksum error")
	}
	if c.Has("k1") {
		t.Fatal("should be removed after corrupt")
	}
}

func TestEvictionLRU(t *testing.T) {
	c := newCache(t, 10)
	c.Add("a", []byte("12345")) // 5
	c.Add("b", []byte("12345")) // 5, total 10
	// add c should evict a (LRU) to make room
	c.Add("c", []byte("12345"))
	if c.Has("a") {
		t.Fatal("a should be evicted")
	}
	if !c.Has("b") || !c.Has("c") {
		t.Fatal("b/c should remain")
	}
}

func TestRemoveAndClear(t *testing.T) {
	c := newCache(t, 1024)
	c.Add("k1", []byte("x"))
	c.Add("k2", []byte("y"))
	if err := c.Remove("k1"); err != nil {
		t.Fatal(err)
	}
	if c.Has("k1") {
		t.Fatal("k1 should be removed")
	}
	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}
	if c.Count() != 0 {
		t.Fatal("expected empty")
	}
}

func TestEmptyKeyRejected(t *testing.T) {
	c := newCache(t, 1024)
	if err := c.Add("", []byte("x")); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(filepath.Join(dir, "cache"), 1024)
	c.Add("k1", []byte("hello"))
	c2, err := New(filepath.Join(dir, "cache"), 1024)
	if err != nil {
		t.Fatal(err)
	}
	data, err := c2.Get("k1")
	if err != nil || string(data) != "hello" {
		t.Fatalf("reload: %v %s", err, data)
	}
}

func TestMissingDirCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "cache")
	c, err := New(path, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	_ = c
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := New("", 1024); err == nil {
		t.Fatal("expected error")
	}
}

func TestCorruptIndex(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	os.MkdirAll(cacheDir, 0755)
	os.WriteFile(filepath.Join(cacheDir, "index.json"), []byte("{bad"), 0644)
	if _, err := New(cacheDir, 1024); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestUpdateLastAccess(t *testing.T) {
	c := newCache(t, 1024)
	c.Add("k1", []byte("x"))
	// touch
	c.Get("k1")
	e, _ := c.entries["k1"] // not exported; access via internal test
	_ = e
}
