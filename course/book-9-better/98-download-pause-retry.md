# 98. Download pause and retry

**Time:** 75 min
**Builds on:** [Lesson 58 ,  Downloads: the queue](../book-5-product/58-download-queue.md) and [Lesson 59 ,  Downloads: offline and resume](../book-5-product/59-download-offline.md). You need: the queue, a chapter job and the saved byte offset.

A download can stop for three different reasons: the reader paused it, the connection failed, or the app closed. One boolean cannot tell those apart. A small state machine can. It also makes retry safe: a retry starts at the saved position, not at the beginning. The wait before a retry is **backoff**; it grows after each failure so a broken server is not hit in a tight loop.

The lab uses a byte stream, so one `Offset` number shows the saved position. The real app downloads one page file at a time. Its saved position is `Done`, the number of complete pages. Use `Done` where the lab uses `Offset`; the state rules are the same.

A **state machine** is a set of named states and the moves allowed between them. Here the states are `queued`, `running`, `paused`, `retrying`, `done` and `failed`. The allowed moves are deliberately narrow. A job cannot pause before it starts, and it cannot resume after it is done. An invalid move returns an error, so the UI can show the real state instead of guessing.


## What you build


![98-download-pause-retry](../images/98-download-pause-retry.png)

A download can stop for three reasons: the reader paused it, the connection failed, or the app closed. A single boolean cannot say which one happened, and a retry then restarts a chapter that was already half written.

A **state machine** is a small set of states and the moves allowed between them. `queued` goes to `running`, `running` goes to `paused`, `retrying` or `done`, and an illegal move returns an error that names the current state. The saved offset is what makes a retry cheap.

The app file is `internal/downloads/manager.go`. The lab moves a job through five states and prints the offset after each step.


## Type this

Two names carry the rules. `State` is the job's condition, and `Job` is the record that holds it with the bytes written so far, the total size and the attempt count.

`Start` moves a queued job to running, `Advance` writes bytes while it runs, `Pause` stops it and keeps the offset, and `Retry` resumes after a failure. Each one refuses to run from the wrong `State` and reports the state it found. `Fail` returns the wait before the next attempt instead of sleeping, so the test stays fast and the timer lives in one place. The job record keeps its offset, so a retry continues where the last attempt stopped.

Without the split between `paused` and `failed`, a retry cannot tell a chapter the reader stopped from a chapter the network dropped. The queue then either restarts finished work or never retries at all, and the reader sees two jobs in one state do opposite things.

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

`queued`, `running`, `paused`, `retrying`, `done` and `failed` describe what the queue knows. A boolean plus an `Offset` leaves the reader guessing whether a stopped job will continue. `State` is the answer, and the screen can print it without asking a second question.

Six names are also the reason the UI can show a verb that fits: Resume for `paused`, Retry for `failed`. With one flag, every stopped job gets the same button and half of them do the wrong thing.

### Step 2: every method guards its entry state

`Start` accepts `queued` and `paused`, `Pause` accepts only `running`. An unguarded method turns a double click into two workers on one job, and the second writes the same page over the first.

The guard also gives the caller an error instead of a silent no-op. A paused job that receives `Pause` twice keeps its offset and reports the state it is in, which is what the button needs to grey itself out.

### Step 3: the error names the state

`cannot pause from queued` tells the caller what happened. A bare `invalid state` sends the reader to the logs, where the same sentence appears with no state in it.

Name both ends when you can: `cannot pause from queued, want running`. The reader then knows which move to make first, and the message doubles as the help text for the button. A log line from last week still names the state, so you can tell whether the job was queued or paused when it stopped.

### Step 4: the offset is the resume point

`Advance(n)` adds to `Offset` only while the job is running. `Offset` is where the next request starts. A retry that begins at zero re-downloads the pages already on disk and wastes the one thing the queue exists to save.

The check is not only about speed. A chapter that fails at page 40 of 41 and restarts at page 1 can fail again at page 40, so the download never finishes, and the reader sees a job that never completes.

### Step 5: backoff grows between attempts

`Attempts` counts the tries, and the wait is a function of that count. A fixed wait hammers a server that is already failing. A wait that grows gives the server time and stops a tight retry loop that never succeeds.

Returning the wait instead of sleeping keeps `Fail` testable. A test calls `Fail` twice and compares 2 and 4 seconds; with a real `time.Sleep` the test takes six seconds and proves less.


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

- **The retry starts at page one:** the downloader loops from zero and ignores `Done`. Start at `Done`, skip files that already exist, and assert the first requested page in a fake fetch. - **Pause says paused but bytes keep arriving:** the worker checks the state only once at the start.

Check it before each write, or cancel the request context on pause. - **The job retries forever:** `Attempts` is reset on every retry. Increment it on failure and compare it with the cap before changing to `retrying`. - **A saved job starts itself on load:** the load path calls `Start`.

Load into `paused` and wait for the reader to resume. - **The page count grows after a failed write:** `Done` is updated before the page write succeeds. Write the page, close it, then update `Done`. - **Two workers write the same file:** the UI starts a new [goroutine](../reference/glossary.md#goroutine) on every click.

Keep one worker per job ID in the manager and reject a second start.


## Next

[Lesson 99 ,  Storage quota](99-storage-quota.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
