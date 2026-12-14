# 58. Downloads: the queue

**Time:** 75 min
**Builds on:** [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md) and [Lesson 57 — Progress and history](57-progress-history.md). You need: a chapter and a page count.

## What you build

A chapter has 20 pages and each page is a request. Fetching them one at a time on the UI thread freezes the window, and fetching all of them at once opens 20 connections to a server that asks you to slow down.

A **queue** holds work until a **worker** takes it. Two workers can fetch two pages at the same time, and the queue keeps the rest in order. A `sync.WaitGroup` counts jobs that are still running, so the program can wait for all of them without sleeping.

The lab queues two jobs, lets two workers drain them, and prints the counts in a sorted order. The app file is `internal/downloads/manager.go`, and the `PageFetcher` in task 1 is what makes it testable without a network.

## Type this

A download is a queue. Two workers take jobs. Each job counts its pages. The queue, not the button, decides when a job runs.

A chapter has twenty pages, and each page is one request. Fetching them one after another leaves the window waiting on the network. Fetching all twenty at once opens twenty connections to a server that asked you to slow down.

`Job` is one chapter being downloaded. It holds the page count and how many pages are done. `Manager` holds the queue and a fixed number of workers. A worker takes one job and finishes it before it takes the next, so the number of open requests never goes above the worker count.

`WaitGroup` counts jobs that are still running. That is what lets `Wait` return after the last page instead of after a sleep.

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

## How it works

### Step 1: the channel is the queue

`jobs chan *Job` is unbuffered, so a send waits until a worker is free. That back pressure is the point: `Enqueue` cannot run ahead of the workers and build a list of a thousand pending jobs in memory.

### Step 2: `Start` creates the workers, `Enqueue` does not

Workers start once and run until the channel closes. A version that started a goroutine per job would ignore the worker count and open as many connections as there are pages.

### Step 3: `WaitGroup` counts jobs, not workers

`wg.Add(1)` happens in `Enqueue`, before the send, and `wg.Done()` happens when a job finishes. Counting jobs is what lets `Wait` return after the last page and not after the last worker idles.

### Step 4: close after `Wait`, never before

`Wait` blocks until the count is zero, then closes the channel, and each `range` loop ends. A close before the last `Done` sends on a closed channel and panics, which is the most common bug in a first queue.

### Step 5: sort before printing

Two workers finish in either order, so the job slice is sorted by ID before the print. The output is then the same on every run, which is what makes the check possible.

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

## Next

[Lesson 59 — Downloads: offline and resume](59-download-offline.md)
