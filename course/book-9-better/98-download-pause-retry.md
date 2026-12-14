# 98. Download pause and retry

**Time:** 75 min
**Builds on:** [Lesson 58 — Downloads: the queue](../book-5-product/58-download-queue.md) and [Lesson 59 — Downloads: offline and resume](../book-5-product/59-download-offline.md). You need: the queue, a chapter job and the saved byte offset.

A download can stop for three different reasons: the reader paused it, the connection failed, or the app closed. One boolean cannot tell those apart. A small state machine can. It also makes retry safe: a retry starts at the saved position, not at the beginning. The wait before a retry is **backoff**; it grows after each failure so a broken server is not hit in a tight loop.

The lab uses a byte stream, so one `Offset` number shows the saved position. The real app downloads one page file at a time. Its saved position is `Done`, the number of complete pages. Use `Done` where the lab uses `Offset`; the state rules are the same.

A **state machine** is a set of named states and the moves allowed between them. Here the states are `queued`, `running`, `paused`, `retrying`, `done` and `failed`. The allowed moves are deliberately narrow. A job cannot pause before it starts, and it cannot resume after it is done. An invalid move returns an error, so the UI can show the real state instead of guessing.

## What you build

A download can stop for three reasons: the reader paused it, the connection failed, or the app closed. A single boolean cannot say which one happened, and a retry then restarts a chapter that was already half written.

A **state machine** is a small set of states and the moves allowed between them. `queued` goes to `running`, `running` goes to `paused`, `retrying` or `done`, and an illegal move returns an error that names the current state. The saved offset is what makes a retry cheap.

The app file is `internal/downloads/manager.go`. The lab moves a job through five states and prints the offset after each step.

## Type this

The job has 100 bytes to write and starts in `queued`. `Start` moves it to `running`. `Advance(40)` writes 40 bytes and stops there, because `Advance` refuses to write unless the state is `running`. `Pause` moves to `paused` and keeps the offset, so the work already done is not lost.

`Fail` returns 2 seconds the first time and 4 the next. It returns a number instead of sleeping, which keeps the test fast and puts the timer in one place. `Retry` moves a `retrying` job back to `running` and leaves the offset alone, so the next attempt starts at 60 instead of zero.

The app file is `internal/downloads/manager.go`. The offset is the reason a retry is cheap.

```go
package main

import "fmt"

type State string

const (
	Queued   State = "queued"
	Running  State = "running"
	Paused   State = "paused"
	Retrying State = "retrying"
	Done     State = "done"
	Failed   State = "failed"
)

type Job struct {
	Name     string
	State    State
	Offset   int
	Total    int
	Attempts int
}

func (j *Job) Start() error {
	if j.State != Queued && j.State != Paused {
		return fmt.Errorf("cannot start from %s", j.State)
	}
	j.State = Running
	return nil
}

func (j *Job) Pause() error {
	if j.State != Running {
		return fmt.Errorf("cannot pause from %s", j.State)
	}
	j.State = Paused
	return nil
}

func (j *Job) Advance(n int) {
	if j.State != Running {
		return
	}
	j.Offset += n
	if j.Offset >= j.Total {
		j.Offset = j.Total
		j.State = Done
	}
}

func (j *Job) Fail() int {
	if j.State != Running {
		return 0
	}
	j.Attempts++
	if j.Attempts >= 3 {
		j.State = Failed
		return 0
	}
	j.State = Retrying
	return 1 << j.Attempts
}

func (j *Job) Retry() error {
	if j.State != Retrying {
		return fmt.Errorf("cannot retry from %s", j.State)
	}
	j.State = Running
	return nil
}

func print(j *Job) {
	fmt.Printf("%s %d/%d attempts=%d\n", j.State, j.Offset, j.Total, j.Attempts)
}

func main() {
	j := &Job{Name: "Blue Hour 01", State: Queued, Total: 100}
	j.Start()
	j.Advance(40)
	print(j)
	j.Pause()
	print(j)
	j.Start()
	j.Advance(20)
	wait := j.Fail()
	fmt.Printf("retry wait=%ds\n", wait)
	j.Retry()
	j.Advance(40)
	print(j)
}
```

`Advance` does nothing unless the job is running. That one guard prevents a paused job from growing when a late response arrives. `Fail` returns a wait in seconds but does not sleep. The scheduler, not the job, owns the timer.

## Run this

```bash
go run main.go
```

## See this

```text
running 40/100 attempts=0
paused 40/100 attempts=0
retry wait=2s
done 100/100 attempts=1
```

## How it works

### Step 1: six states, and each one is a fact

`queued`, `running`, `paused`, `retrying`, `done` and `failed` describe what the queue knows. A boolean plus an offset leaves the reader guessing whether a stopped job will continue. The state is the answer.

### Step 2: every method guards its entry state

`Start` accepts `queued` and `paused`, `Pause` accepts only `running`. An unguarded method turns a double click into two workers on one job, and the second writes the same page over the first.

### Step 3: the error names the state

`cannot pause from queued` tells the caller what happened. A bare `invalid state` sends the reader to the logs, and the logs say the same sentence.

### Step 4: the offset is the resume point

`Advance(n)` adds to `Offset` only while the job is running. The offset is where the next request starts. A retry that begins at zero re-downloads the pages that are already on disk and wastes the one thing the queue exists to save.

### Step 5: backoff grows between attempts

`Attempts` counts the tries, and the wait is a function of that count. A fixed wait hammers a server that is already failing. A wait that grows gives the server time and stops the reader from retrying in a tight loop that never succeeds.

## Your turn

Keep the state machine small, then connect it to the queue.

1. In `internal/downloads/manager.go`, add the six states and the transition methods. Every method that is not allowed from the current state returns an error that names that state. **Check:** a table test covers every state pair and expects an error for every illegal move.
2. Add `Done` and `Attempts` to the saved job. `Done` counts complete pages, not bytes. Save after each page. On load, a running job becomes paused, not running. **Check:** close and reopen a job with four complete pages and confirm it starts paused at `Done: 4`.
3. Add a backoff function with a 1-second first wait, a double after each failure, and a cap. Attempt three becomes failed, not an endless retry. **Check:** the table prints 1, 2, 4, 8, 8 and then failed.
4. Make the retry use `Done`. It must not fetch page 1 again. If your fetcher uses a byte range, use its saved byte `Offset` instead; in this page-based app, `Done` is the offset. **Check:** a fake fetcher records each page it is asked for and sees page 5 after four complete pages.
5. Add pause and resume state to the download row in `internal/ui/library.go`. The row reads the job state and exposes the allowed action; it does not keep a second copy. A window can render a button from that value. **Check:** after pause, the row reports `resume`, and a second pause call cannot start a second worker.
6. Cancel the job when the reader removes the chapter. Cancellation must free the worker and leave the partial file in a recoverable state. **Check:** the queue length returns to zero and a new download can start without waiting.
7. Add a test with a fetcher that fails twice and succeeds on the third attempt. Assert the page files are not duplicated. **Check:** the chapter directory has one file per page and the page count equals the expected total, not the sum of the retries.
8. Run `go test ./...`, `go test -race ./internal/downloads`, and download one chapter with a fake fetcher. **Check:** both commands exit 0 and the job reaches `done` with a non-zero attempts count.

## Check your work

- [ ] Every state move is explicit and tested.
- [ ] A saved running job reloads as paused.
- [ ] Retry starts at the saved offset, not zero.
- [ ] Backoff is capped and attempt three fails.
- [ ] Pause does not leave a second worker running.
- [ ] The final file has no duplicated bytes.

## If it fails

- **The retry starts at page one:** the downloader loops from zero and ignores `Done`. Start at `Done`, skip files that already exist, and assert the first requested page in a fake fetch.
- **Pause says paused but bytes keep arriving:** the worker checks the state only once at the start. Check it before each write, or cancel the request context on pause.
- **The job retries forever:** `Attempts` is reset on every retry. Increment it on failure and compare it with the cap before changing to `retrying`.
- **A saved job starts itself on load:** the load path calls `Start`. Load into `paused` and wait for the reader to resume.
- **The page count grows after a failed write:** `Done` is updated before the page write succeeds. Write the page, close it, then update `Done`.
- **Two workers write the same file:** the UI starts a new goroutine on every click. Keep one worker per job ID in the manager and reject a second start.

## Next

[Lesson 99 — Storage quota](99-storage-quota.md)
