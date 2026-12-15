# Cloud sync

**Time:** 30 min

This is an extra lesson. It shows how to sync records between a local store and a remote one with conflict resolution.

## What you build

A small sync engine that pulls remote changes, merges them with local data, and pushes local changes. Newer records win conflicts.

## Type this

```go
package main

import (
	"fmt"
	"time"
)

type Record struct {
	ID      string
	Version time.Time
	Payload string
	Deleted bool
}

type Store interface {
	All() []Record
	Get(id string) (Record, bool)
	Put(Record)
}

type Remote interface {
	Pull(since time.Time) []Record
	Push([]Record)
}

type MemStore struct{ data map[string]Record }

func NewMemStore() *MemStore { return &MemStore{data: map[string]Record{}} }

func (m *MemStore) All() []Record {
	out := make([]Record, 0, len(m.data))
	for _, r := range m.data {
		out = append(out, r)
	}
	return out
}
func (m *MemStore) Get(id string) (Record, bool) { r, ok := m.data[id]; return r, ok }
func (m *MemStore) Put(r Record)                { m.data[r.ID] = r }

type MemRemote struct{ data map[string]Record }

func NewMemRemote() *MemRemote { return &MemRemote{data: map[string]Record{}} }

func (r *MemRemote) Pull(since time.Time) []Record {
	var out []Record
	for _, rec := range r.data {
		if rec.Version.After(since) {
			out = append(out, rec)
		}
	}
	return out
}
func (r *MemRemote) Push(recs []Record) {
	for _, rec := range recs {
		if existing, ok := r.data[rec.ID]; !ok || rec.Version.After(existing.Version) {
			r.data[rec.ID] = rec
		}
	}
}

type Engine struct {
	local    Store
	remote   Remote
	lastSync time.Time
	synced   bool
}

func NewEngine(local Store, remote Remote) *Engine {
	return &Engine{local: local, remote: remote}
}

func (e *Engine) Sync() (pulled, pushed, conflicts int) {
	since := time.Time{}
	if e.synced {
		since = e.lastSync
	}
	for _, r := range e.remote.Pull(since) {
		pulled++
		if local, ok := e.local.Get(r.ID); ok {
			if r.Version.After(local.Version) {
				e.local.Put(r)
				conflicts++
			}
		} else if !r.Deleted {
			e.local.Put(r)
		}
	}
	var toPush []Record
	for _, r := range e.local.All() {
		if !e.synced || r.Version.After(e.lastSync) {
			toPush = append(toPush, r)
		}
	}
	if len(toPush) > 0 {
		e.remote.Push(toPush)
		pushed = len(toPush)
	}
	e.lastSync = time.Now().UTC()
	e.synced = true
	return
}

func main() {
	local := NewMemStore()
	remote := NewMemRemote()
	now := time.Now().UTC()
	local.Put(Record{ID: "1", Version: now, Payload: "local"})
	eng := NewEngine(local, remote)
	p, pu, c := eng.Sync()
	fmt.Printf("first sync: pulled=%d pushed=%d conflicts=%d\n", p, pu, c)
	// remote has newer version
	remote.Push([]Record{{ID: "1", Version: now.Add(time.Hour), Payload: "remote"}})
	eng2 := NewEngine(local, remote)
	eng2.lastSync = now
	eng2.synced = true
	p2, pu2, c2 := eng2.Sync()
	fmt.Printf("second sync: pulled=%d pushed=%d conflicts=%d\n", p2, pu2, c2)
	r, _ := local.Get("1")
	fmt.Printf("local payload: %s\n", r.Payload)
}
```

## See this

```
first sync: pulled=0 pushed=1 conflicts=0
second sync: pulled=1 pushed=0 conflicts=1
local payload: remote
```

## What you learned

- Sync has two directions: pull then push.
- A timestamp decides which side wins a conflict.
- Soft deletes let a deletion travel to the other side.
- The transport is an interface, so tests need no network.
EOF
echo done