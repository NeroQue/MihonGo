# 95. Cloud sync

**Time:** 60 min
**Builds on:** [Lesson 48 ,  Library state](../book-5-product/48-library-state.md) and [Lesson 83 ,  Reading events](../book-8-measure/76-reading-events.md). You need: a local store and a remote store.

Two devices, one library. Sync copies changes in both directions and resolves conflicts when both sides changed the same record. The engine must not assume a network: it talks to a `Remote` [[interface](../reference/glossary.md#interface)](../reference/glossary.md#interface), so tests use an in-memory remote.

## What you build

![cloud sync flow](../images/cloud-sync-flow.png)

You build a sync engine that pulls remote changes, merges them into the local store, and pushes local changes. Newer records win conflicts. Deletions are soft, so a deletion travels to the other side.

The app file is `internal/syncer/syncer.go`. It defines `Record`, `Store`, `Remote`, `JSONStore`, `InMemoryRemote` and `Engine`. Later lessons add a sync button that calls `Engine.Sync`.

Three decisions matter. First, the transport is an interface: the engine never touches HTTP. Second, conflict resolution is last-write-wins by timestamp. Third, soft deletes: a deleted record keeps its ID with a deleted flag, so the other side learns about it.

## Type this

Start with the record.

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Record struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Version time.Time `json:"version"`
	Payload []byte    `json:"payload,omitempty"`
	Deleted bool      `json:"deleted,omitempty"`
}
```

The local store is a JSON file. It supports get, put and delete. Delete sets the deleted flag instead of removing the row.

```go
type Store interface {
	All() ([]Record, error)
	Get(id string) (Record, error)
	Put(Record) error
	Delete(id string) error
}

type JSONStore struct {
	path string
	mu   sync.Mutex
}

func (s *JSONStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// load, find, set Deleted=true and bump Version, save
	return nil
}
```

The remote is an interface. `InMemoryRemote` stores records in a map and is used by tests.

```go
type Remote interface {
	Pull(since time.Time) ([]Record, error)
	Push(records []Record) error
}
```

The engine runs one sync cycle: pull, merge, push. It remembers the last sync time, so the next cycle only moves changes.

```go
type Engine struct {
	local     Store
	remote    Remote
	now       func() time.Time
	lastSync  time.Time
	hasSynced bool
}

func (e *Engine) Sync() (pulled, pushed, conflicts int, err error) {
	since := time.Time{}
	if e.hasSynced {
		since = e.lastSync
	}
	remoteChanges, err := e.remote.Pull(since)
	if err != nil {
		return 0, 0, 0, err
	}
	localRecords, err := e.local.All()
	if err != nil {
		return 0, 0, 0, err
	}
	localByID := map[string]Record{}
	for _, r := range localRecords {
		localByID[r.ID] = r
	}
	for _, r := range remoteChanges {
		pulled++
		local, ok := localByID[r.ID]
		if !ok {
			if r.Deleted {
				continue
			}
			e.local.Put(r)
			continue
		}
		if r.Version.After(local.Version) {
			if r.Deleted {
				e.local.Delete(r.ID)
			} else {
				e.local.Put(r)
			}
			conflicts++
		}
	}
	var toPush []Record
	for _, r := range localRecords {
		if !e.hasSynced || r.Version.After(e.lastSync) {
			toPush = append(toPush, r)
		}
	}
	if len(toPush) > 0 {
		e.remote.Push(toPush)
		pushed = len(toPush)
	}
	e.lastSync = e.now().UTC()
	e.hasSynced = true
	return pulled, pushed, conflicts, nil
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
- Remember the last sync time to move only changes.

## Your task

Create `internal/syncer/syncer.go` with `Record`, `Store`, `Remote`, `JSONStore`, `InMemoryRemote` and `Engine`. Implement `NewStore`, `All`, `Get`, `Put`, `Delete`, `Pull`, `Push`, `Sync`. Write tests for: store round trip, missing file, empty path, corrupt file, push and pull, pull remote into local, conflict newer wins, remote newer overwrites, deletion, delete local. Run `go test ./internal/syncer/`.
EOF
echo done