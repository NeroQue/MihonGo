# 58. Downloads: the queue

**Time:** 75 min
**Builds on:** [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md) and [Lesson 57 — Progress and history](57-progress-history.md). You need: a chapter and a page count.

## Type this

A download is a queue. Two workers take jobs. Each job counts its pages. The queue, not the button, decides when a job runs.

In the app, this is `internal/downloads/manager.go`.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

type Job struct {
	ID    string
	Pages int
	Done  int
	Err   error
}

type Manager struct {
	jobs    chan *Job
	workers int
	wg      sync.WaitGroup
}

func NewManager(workers int) *Manager {
	if workers < 1 {
		workers = 1
	}
	return &Manager{jobs: make(chan *Job), workers: workers}
}

func (m *Manager) Start() {
	for i := 0; i < m.workers; i++ {
		go m.worker()
	}
}

func (m *Manager) Enqueue(j *Job) {
	m.wg.Add(1)
	m.jobs <- j
}

func (m *Manager) Wait() {
	m.wg.Wait()
	close(m.jobs)
}

func (m *Manager) worker() {
	for j := range m.jobs {
		for i := 0; i < j.Pages; i++ {
			j.Done++
		}
		m.wg.Done()
	}
}

func main() {
	m := NewManager(2)
	m.Start()

	j1 := &Job{ID: "j1", Pages: 3}
	j2 := &Job{ID: "j2", Pages: 2}
	m.Enqueue(j1)
	m.Enqueue(j2)
	m.Wait()

	jobs := []*Job{j1, j2}
	sort.Slice(jobs, func(i, k int) bool { return jobs[i].ID < jobs[k].ID })
	for _, j := range jobs {
		fmt.Printf("%s: %d/%d\n", j.ID, j.Done, j.Pages)
	}
}
```

The channel is unbuffered. `Enqueue` blocks when both workers are busy; that is **backpressure**. A buffered channel would accept work faster than the disk can finish it.

A **PageFetcher** is a small interface with one job: return the bytes for a page. A test can pass a fake fetcher; the app passes the real source. **JobState** is a named value for the job's stage: queued, running, done or failed.

## Run this

```bash
go run main.go
```

## See this

```text
j1: 3/3
j2: 2/2
```

## Your turn

Keep the queue testable without a real network.

1. Add a `PageFetcher` interface that returns bytes for a page. Give the manager a folder and a fetcher, then run `go test ./internal/downloads`. **Check:** a fake fetcher with two pages writes two files under the chapter folder.
2. Write each page to a temporary file, close it, then rename it to `001.jpg`; run `go test ./internal/downloads`. Use three digits so the files sort in page order. **Check:** the folder contains `001.jpg` and `002.jpg`, with no `.tmp` files.
3. Skip a page when the target exists and its size is greater than zero; run `go test ./internal/downloads`. **Check:** a second run fetches zero pages for the same chapter.
4. Add `JobState` values for queued, running, done and failed, then run `go test ./internal/downloads`. The worker updates the job; the UI receives a snapshot. **Check:** a slow job shows running, then done, and a fetch error shows failed.

## Check your work

- [ ] Page names are zero-padded and sort correctly.
- [ ] A successful write leaves no temporary file.
- [ ] A zero-byte file is fetched again.
- [ ] The UI does not read job fields while a worker writes them.

## If it fails

- **Pages sort as 1, 10, 2:** format the index with `%03d`, not `%d`.
- **A partial file looks complete:** write to `.tmp`, sync, close, then rename; skip only non-zero targets.
- **A failed job stays active:** set failed and keep the error on the job before you send the snapshot.
- **The race detector fires:** send a copied snapshot to the UI; never share the live job pointer.
