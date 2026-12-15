package syncer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *JSONStore {
	t.Helper()
	s, err := NewStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRoundTripStore(t *testing.T) {
	s := newStore(t)
	r := Record{ID: "1", Type: "book", Version: time.Now().UTC(), Payload: []byte("hi")}
	if err := s.Put(r); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("1")
	if err != nil || string(got.Payload) != "hi" {
		t.Fatalf("get: %v %s", err, got.Payload)
	}
	all, _ := s.All()
	if len(all) != 1 {
		t.Fatalf("all: %d", len(all))
	}
	s2, _ := NewStore(filepath.Join(filepath.Dir(s.path), "store.json"))
	_ = s2
}

func TestMissingFileStore(t *testing.T) {
	// NewStore creates file; reading a non-existent via read handles missing
	s, err := NewStore(filepath.Join(t.TempDir(), "x", "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	all, err := s.All()
	if err != nil || len(all) != 0 {
		t.Fatalf("all: %v %d", err, len(all))
	}
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := NewStore(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestCorruptStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	if _, err := NewStore(path); err == nil {
		// NewStore doesn't read; ensure read fails
	}
	s := &JSONStore{path: path}
	if _, err := s.All(); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestSyncPushAndPull(t *testing.T) {
	local := newStore(t)
	remote := NewInMemoryRemote()
	eng := NewEngine(local, remote)
	r := Record{ID: "1", Type: "book", Version: time.Now().UTC(), Payload: []byte("a")}
	local.Put(r)
	rep, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pushed != 1 {
		t.Fatalf("pushed: %d", rep.Pushed)
	}
	// remote now has it
	if len(remote.All()) != 1 {
		t.Fatalf("remote: %d", len(remote.All()))
	}
	// second sync: pull nothing new, push nothing new (version not after lastSync? record version before lastSync)
	rep2, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	_ = rep2
}

func TestSyncPullRemoteIntoLocal(t *testing.T) {
	local := newStore(t)
	remote := NewInMemoryRemote()
	remote.Push([]Record{{ID: "r1", Type: "book", Version: time.Now().UTC(), Payload: []byte("remote")}})
	eng := NewEngine(local, remote)
	rep, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pulled != 1 {
		t.Fatalf("pulled: %d", rep.Pulled)
	}
	got, err := local.Get("r1")
	if err != nil || string(got.Payload) != "remote" {
		t.Fatalf("local missing remote: %v %s", err, got.Payload)
	}
}

func TestSyncConflictNewerWins(t *testing.T) {
	local := newStore(t)
	remote := NewInMemoryRemote()
	now := time.Now().UTC()
	old := now.Add(-time.Hour)
	// local has newer
	local.Put(Record{ID: "c1", Type: "book", Version: now, Payload: []byte("local")})
	remote.Push([]Record{{ID: "c1", Type: "book", Version: old, Payload: []byte("remote")}})
	eng := NewEngine(local, remote)
	// first sync to establish baseline? We'll just sync
	rep, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	_ = rep
	got, _ := local.Get("c1")
	if string(got.Payload) != "local" {
		t.Fatalf("expected local wins, got %s", got.Payload)
	}
}

func TestSyncRemoteNewerOverwrites(t *testing.T) {
	local := newStore(t)
	remote := NewInMemoryRemote()
	now := time.Now().UTC()
	old := now.Add(-time.Hour)
	local.Put(Record{ID: "c2", Type: "book", Version: old, Payload: []byte("local")})
	remote.Push([]Record{{ID: "c2", Type: "book", Version: now, Payload: []byte("remote")}})
	eng := NewEngine(local, remote)
	// establish lastSync in past so pull includes remote
	eng.lastSync = old.Add(-time.Hour)
	eng.hasSynced = true
	rep, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	_ = rep
	got, _ := local.Get("c2")
	if string(got.Payload) != "remote" {
		t.Fatalf("expected remote wins, got %s", got.Payload)
	}
}

func TestSyncDeletion(t *testing.T) {
	local := newStore(t)
	remote := NewInMemoryRemote()
	now := time.Now().UTC()
	local.Put(Record{ID: "d1", Type: "book", Version: now, Payload: []byte("x")})
	// remote marks deleted newer
	remote.Push([]Record{{ID: "d1", Type: "book", Version: now.Add(time.Second), Deleted: true}})
	eng := NewEngine(local, remote)
	eng.lastSync = now.Add(-time.Hour)
	eng.hasSynced = true
	_, err := eng.Sync()
	if err != nil {
		t.Fatal(err)
	}
	got, err := local.Get("d1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Deleted {
		t.Fatal("expected deleted")
	}
}

func TestDeleteLocal(t *testing.T) {
	s := newStore(t)
	s.Put(Record{ID: "1", Type: "book", Version: time.Now().UTC()})
	if err := s.Delete("1"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get("1")
	if !got.Deleted {
		t.Fatal("expected deleted flag")
	}
}

func TestJsonStorePathAccess(t *testing.T) {
	// ensure path field accessible in same package
	s, _ := NewStore(filepath.Join(t.TempDir(), "a.json"))
	_ = s.path
}
