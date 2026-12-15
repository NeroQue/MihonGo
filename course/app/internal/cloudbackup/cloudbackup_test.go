package cloudbackup

import (
	"os"
	"path/filepath"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "cb.json"), NewInMemoryTransport())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := New("", NewInMemoryTransport()); err == nil {
		t.Fatal("expected error")
	}
}

func TestNilTransportRejected(t *testing.T) {
	if _, err := New(filepath.Join(t.TempDir(), "cb.json"), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestBackupAndRestore(t *testing.T) {
	s := newStore(t)
	b, err := s.Backup("k1", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if b.Size != 5 || b.Checksum == "" {
		t.Fatalf("backup: %+v", b)
	}
	data, err := s.Restore("k1")
	if err != nil || string(data) != "hello" {
		t.Fatalf("restore: %v %s", err, data)
	}
	if !s.Has("k1") || s.Count() != 1 {
		t.Fatal("has/count")
	}
}

func TestMissingKeyRestore(t *testing.T) {
	s := newStore(t)
	if _, err := s.Restore("nope"); err == nil {
		t.Fatal("expected error")
	}
}

func TestChecksumMismatch(t *testing.T) {
	transport := NewInMemoryTransport()
	s, _ := New(filepath.Join(t.TempDir(), "cb.json"), transport)
	s.Backup("k1", []byte("hello"))
	// corrupt transport data
	transport.Upload("k1", []byte("world"))
	if _, err := s.Restore("k1"); err == nil {
		t.Fatal("expected checksum error")
	}
}

func TestDelete(t *testing.T) {
	s := newStore(t)
	s.Backup("k1", []byte("x"))
	if err := s.Delete("k1"); err != nil {
		t.Fatal(err)
	}
	if s.Has("k1") {
		t.Fatal("expected removed")
	}
	if err := s.Delete("nope"); err != nil {
		t.Fatal(err)
	}
}

func TestList(t *testing.T) {
	s := newStore(t)
	s.Backup("b", []byte("2"))
	s.Backup("a", []byte("1"))
	list := s.List()
	if len(list) != 2 || list[0].Key != "a" {
		t.Fatalf("list: %+v", list)
	}
}

func TestRoundTripManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cb.json")
	transport := NewInMemoryTransport()
	s, _ := New(path, transport)
	s.Backup("k1", []byte("hello"))
	s2, err := New(path, transport)
	if err != nil {
		t.Fatal(err)
	}
	if !s2.Has("k1") {
		t.Fatal("expected has after reload")
	}
	data, _ := s2.Restore("k1")
	if string(data) != "hello" {
		t.Fatalf("data: %s", data)
	}
}

func TestMissingFileEmpty(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "x", "cb.json"), NewInMemoryTransport())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count() != 0 {
		t.Fatal("expected empty")
	}
}

func TestCorruptManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cb.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	if _, err := New(path, NewInMemoryTransport()); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestBackupEmptyKey(t *testing.T) {
	s := newStore(t)
	if _, err := s.Backup("", []byte("x")); err == nil {
		t.Fatal("expected error")
	}
}