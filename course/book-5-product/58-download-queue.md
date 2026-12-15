# 58. Downloads: the queue

**Time:** 75 min
**Builds on:** [Lesson 41 ,  MangaDex chapters](../book-4-sources/41-mangadex-chapters.md) and [Lesson 57 ,  Progress and history](57-progress-history.md). You need: a chapter and a page count.

## What you build

![58-download-queue](../images/58-download-queue.png)

A chapter has 20 pages and each page is a request. Fetching them one at a time on the UI thread freezes the window, and fetching all of them at once opens 20 connections to a server that asks you to slow down.

A **queue** holds work until a **worker** takes it. Two workers can fetch two pages at the same time, and the queue keeps the rest in order. A `sync.WaitGroup` counts jobs that are still running, so the program can wait for all of them without sleeping.

The lab queues two jobs, lets two workers drain them, and prints the counts in a sorted order. The app file is `internal/downloads/manager.go`, and the `PageFetcher` in task 1 is what makes it testable without a network.

## Type this

A chapter has twenty pages, and each page is one request. Fetching them one after another leaves the window waiting on the network. Fetching all twenty at once opens twenty connections to a server that asked you to slow down.

A **queue** holds work until a **worker** is free. `Job` is one chapter being downloaded: its page count and how many pages are done. `Manager` owns a channel of jobs and a fixed number of workers.

`NewManager` builds one and never allows fewer than one worker. `Start` launches the workers once. `Enqueue` adds a job and tells the wait group. `Wait` blocks until every job is done, then closes the channel. `worker` is the loop that takes jobs and finishes them.

The channel is unbuffered, so `Enqueue` waits when both workers are busy. That wait is the point: it stops a thousand clicks from becoming a thousand open connections.

Type the program in a new folder as `main.go`. The app file is `internal/downloads/manager.go`.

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

A **PageFetcher** is a small [interface](../reference/glossary.md#interface) with one job: return the bytes for a page. A test can pass a fake fetcher; the app passes the real source. **JobState** is a named value for the job's stage: queued, running, done or failed.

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

`jobs chan *Job` is unbuffered, so a send waits until a worker is ready to receive. The queue is not a slice on purpose.

With a slice and no lock, two workers would read the same index and download one page twice, then write the same file at the same moment. A buffered channel would accept work faster than the disk can finish it, and the pending list would grow without limit.

### Step 2: `Start` creates the workers, `Enqueue` does not

`Start` runs `worker` in a loop, once per worker in the count, and then returns. Workers live until the channel closes.

A version that started a [goroutine](../reference/glossary.md#goroutine) per job would ignore the worker count. Every click would open its own connection, and the server would see the burst this lesson exists to prevent, which ends in errors for every job on that chapter.

### Step 3: `WaitGroup` counts jobs, not workers

`Enqueue` calls `wg.Add(1)` before the send, and `worker` calls `wg.Done()` when a job finishes. `Wait` then returns after the last page.

Count workers instead of jobs and `Wait` returns as soon as each worker idles, sometimes before the last job arrives. The print then runs on half-filled jobs and the counts in the output are wrong. Counting jobs gives one exact moment for the print.

### Step 4: close after `Wait`, never before

`Wait` blocks on the counter, reaches zero, then closes the channel. Each `range` loop in `worker` ends, and the goroutines exit.

Close early and the next `Enqueue` sends on a closed channel and panics with `send on closed channel`, because a closed channel refuses every later send. The panic happens on the UI goroutine, so the whole window goes down. The window closes and the pending chapter is lost, which is the most common bug in a first queue.

### Step 5: sort before printing

Both workers finish in an order the scheduler chooses, so the lab sorts `jobs` by `ID` before the loop prints.

Print in completion order and the two lines swap between runs, so the output check fails at random and the reader cannot tell a bug from a fast disk. The sort is what lets `## See this` name one exact output, and it is the same reason `Continue` sorts in Lesson 57.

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

[Lesson 59 ,  Downloads: offline and resume](59-download-offline.md)
