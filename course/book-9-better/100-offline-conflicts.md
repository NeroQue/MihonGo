# 100. Offline conflicts

**Time:** 75 min
**Builds on:** [Lesson 61 ,  Export and import](../book-5-product/61-export-import.md) and [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md). You need: saved progress, a stable record ID and a version number.

Offline use is not only reading a downloaded page. The reader can also change progress, add a bookmark or mark a chapter read while the network is down. Those changes must reach the store later without overwriting a newer change from another device.

Two guards make the case safe. An idempotency key makes a replay harmless: the server remembers a key it already applied. A base version makes a conflict visible: an operation built from version 1 cannot apply to version 2. The queue keeps the operation until it applies or the reader resolves the conflict.


## What you build


![100-offline-conflicts](../images/100-offline-conflicts.png)

A reader marks a chapter read on the train with no network. Later the phone that also runs the app marks it unread. Both changes reach the store, and one of them must lose without being silently dropped.

An **operation** is one change with a base version: what the client believed the record was. The server compares `Base` with its own version. A match applies the change and bumps the version. A mismatch returns `conflict` with the current version, and the client decides.

The app file is `internal/progress/store.go`. The lab applies one operation, then a stale one, retries it, then replays the first, and prints the result of each.


## Type this

`Server` keeps a value, a version and the set of keys it has applied. `Apply` reads the key first, then `Base`. Operation `a` has base 1 and applies, so the value moves to version 2. Operation `b` also has base 1, so it conflicts and the answer names the current version. The program rebuilds `b` with base 2, and that one applies.

The last call replays `a`. The key `finish-blue-1` is already in the set, so nothing changes and the answer says `duplicate`. That is what makes a retry safe after a dropped response: the second delivery cannot apply one change twice.

Watch the order of those two checks. A duplicate key must win over a version check, or a replay would report a conflict that is not real.

```go
package main

import "fmt"

type Op struct {
	ID     string
	Key    string
	Series string
	Base   int
	Value  string
}

type Server struct {
	Version map[string]int
	Value   map[string]string
	Applied map[string]bool
}

func NewServer() *Server {
	return &Server{
		Version: map[string]int{"blue": 1},
		Value:   map[string]string{"blue": "unread"},
		Applied: make(map[string]bool),
	}
}

func (s *Server) Apply(op Op) (int, string) {
	if s.Applied[op.Key] {
		return s.Version[op.Series], "duplicate"
	}
	current := s.Version[op.Series]
	if op.Base != current {
		return current, "conflict"
	}
	s.Version[op.Series] = current + 1
	s.Value[op.Series] = op.Value
	s.Applied[op.Key] = true
	return s.Version[op.Series], "applied"
}

func main() {
	s := NewServer()
	a := Op{ID: "a", Key: "read-blue-1", Series: "blue", Base: 1, Value: "read"}
	b := Op{ID: "b", Key: "finish-blue-1", Series: "blue", Base: 1, Value: "done"}

version, status := s.Apply(a)
	fmt.Printf("a: %s version=%d\n", status, version)
	version, status = s.Apply(b)
	fmt.Printf("b: %s current=%d\n", status, version)
	b.Base = version
	version, status = s.Apply(b)
	fmt.Printf("b retry: %s version=%d\n", status, version)
	version, status = s.Apply(a)
	fmt.Printf("a replay: %s version=%d\n", status, version)
	fmt.Printf("value=%s version=%d\n", s.Value["blue"], s.Version["blue"])
}
```

The key is not the operation ID. Two devices can both create operation `a` with different contents. The idempotency key describes the effect: `finish-blue-1` can apply only once. The base version is checked after the duplicate key, so a replay returns the current version without applying twice.


## Run this


```bash
go run main.go
```


## See this


```text
a: applied version=2
b: conflict current=2
b retry: applied version=3
a replay: duplicate version=3
value=done version=3
```


## How it works


### Step 1: the base version is the whole mechanism

`if op.Base != current { return current, "conflict" }` is the check. `Base` is the version the client read before it started editing. A change built on an old read cannot overwrite a newer one.

Last write wins without `Base`, and the lost change is invisible: the reader edits the title on a phone, the laptop saves a rating, and one of the two disappears. The version is small, but it is the only record of what the client had seen.

### Step 2: duplicates are recognised, not applied twice

`Applied[op.Key]` holds the idempotency key. A retry after a timeout sends the same key, and the second arrival returns `duplicate` with the current version. Applying it twice would bump the version for one change and make every other client conflict on its next save.

The check comes before the version check. A replay carries an old `Base`, so a version test first would report a conflict that never happened, and the client would drop a change that already landed.

### Step 3: the version rises only on a change

`current + 1` runs inside the success branch. A bump on a conflict teaches the client that its change landed, and the next retry then matches a version that never changed.

The version is per record, not per server. One global counter makes every save on every record conflict with every other, and the reader cannot save a chapter that nobody else touched.

### Step 4: the client keeps the losing change

A `conflict` returns the server version and the word `conflict`; the server's value stays in `Server.Value`. The client needs both to show the reader a choice or to merge. Returning only an error throws away the reader's edit, which is the outcome this lesson exists to prevent.

Without the value, the client cannot show the two versions side by side and has to pick one blind. The value in the answer is the server's, and the reader decides which title to keep.

### Step 5: the queue is per record and ordered

Offline changes are queued per record, in the order the reader made them. A single global queue mixes records and sends an older change after a newer one, so a rename made at noon lands after a rename made at six.

Per-record order is the smallest guarantee that makes `Base` meaningful. Two records can be sent in parallel because they never share a version, and the queue keeps each record's order.


## Your turn

Build the queue around the record, not around the screen.

1. In `internal/progress/store.go`, add a version field to each saved progress record. Increment it on every local write inside the same lock that writes the file. **Check:** two writes produce versions 2 and 3, and a reload keeps the last one.
2. Add a pending-operation record beside the progress record in `internal/progress/store.go`. It holds an idempotency key, a series ID, a base version and a payload. Save the queue before the network call. **Check:** a process restart still finds the operation in the queue.
3. In `internal/app/library.go`, make the offline write path append to the queue and return a local result. The screen must show "saved locally" until the operation applies. **Check:** turning the network off still saves a progress change and adds one queue row.
4. Implement replay in order. Stop at the first conflict; do not skip it and apply later operations that depend on the same series. **Check:** a conflict leaves the later operation queued, and the queue order is unchanged.
5. Resolve a conflict with a clear choice: keep local, keep remote, or merge non-overlapping fields. Record the choice next to the operation. Do not resolve by silently taking the larger page number. **Check:** each choice produces one final value and removes only that operation.
6. Make duplicate delivery safe. Apply the same operation twice and assert the version increases once. **Check:** the second call returns `duplicate` and the stored value is unchanged.
7. In `internal/ui/library.go`, add a conflict row with both values and two choices. The row is data, not transient widget state, and must remain after a restart. A window can draw the two choices. **Check:** a saved conflict is visible, and choosing one value clears it.
8. Add a test that runs two clients against one fake server: both start at version 1, one applies, the other conflicts, then retries. **Check:** the final value matches the chosen policy and no operation is lost.
9. Run `go test ./...`, `go test -race ./internal/app ./internal/progress`, and repeat the same operation twice through the queue. **Check:** both commands exit 0 and the duplicate does not change the version.


## Check your work

- [ ] A local write and its queue entry are saved together.
- [ ] The queue survives a restart.
- [ ] A duplicate key does not apply twice.
- [ ] A base-version conflict stops dependent operations.
- [ ] The reader can see and resolve the conflict.
- [ ] No operation is removed before it applies or is resolved.


## If it fails

- **The same progress change applies twice:** the key is built from the operation ID or a timestamp. Build it from the record and the intended effect, such as `finish-blue-1`. - **A replay returns a conflict instead of duplicate:** the duplicate check runs after the base-version check. Check `Applied` first.

- **The queue loses an operation on restart:** the in-memory append happens before the save, and the save fails. Save the queue and the local value in one transaction, or reject the local change. - **A later operation applies over a conflict:** replay continues after the first error. Stop the series at that operation and leave the rest queued.

- **The conflict row disappears after a reload:** the row is built from transient UI state. Persist the conflict with both values and the operation key. - **Two clients overwrite each other with the same value:** a matching value is not proof of safety. Still check the key and version; the next operation may depend on the version.


## Next

[Lesson 101 ,  Source priority and fallback](101-source-priority.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
