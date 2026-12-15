# 102. Health scheduler

**Time:** 60 min
**Builds on:** [Lesson 79 ,  Source health](../book-8-measure/79-source-health.md) and [Lesson 80 ,  Wire the screens](../book-8-measure/80-wire-screens.md). You need: a health probe, a source list and a clock you can replace in tests.

A health probe is useful only if it runs again later. A **scheduler** decides when the next probe is due. It stores three things for each source: the last check, the next check and the number of failures in a row.

Do not probe every source at the same moment. Add **jitter**, a small stable delay per source. Jitter spreads the requests and makes a restart less likely to hit every source at once.

When a probe fails, wait longer before the next try. This is **backoff**. A failure should not turn into a tight retry loop. Cap the wait so a source is not abandoned forever.

The scheduler must not hold a lock while the network call runs. Take the due list, release the lock, probe, then record each result. Otherwise one slow source blocks every row and every button.


## What you build


![102-health-scheduler](../images/102-health-scheduler.png)

One health check tells you a source worked five minutes ago. A **scheduler** decides when each source is checked again, and it must do that without hitting every source at the same second.

Each source gets three values: `Last`, `Next` and `Failures`. A healthy source waits the normal interval. A failing source waits longer after each failure, up to a cap. A jitter term spreads the checks, and the jitter is a function of the source ID so a test can predict it.

The app keeps the scheduler in the engine package, beside the probe from Lesson 79. The lab adds two sources, records one success and one failure, and prints the next check time for each.


## Type this

Two names carry the plan. `Entry` is one source's health record: the last time it was checked, when it is due next, and how many failures in a row it has. `Scheduler` owns the entries and answers four questions: when is this source due, when should it run again, what does the health line say, and which sources are due now.

`Add` puts a new source at once, `Due` returns the ids due at a moment, `Record` stores the result and `Line` prints one row. `jitter` spreads the times so a hundred sources do not all start on the same minute.

Without a stored next time, a restart forgets the backoff and every failing source is retried at once. Without jitter, every source probes on the hour and the site sees a spike.

```go
package main

import (
	"fmt"
	"sort"
	"time"
)

type Entry struct {
	ID       string
	Last     time.Time
	Next     time.Time
	Failures int
}

type Scheduler struct {
	Interval   time.Duration
	MaxBackoff time.Duration
	Jitter     func(string) time.Duration
	Entries    map[string]*Entry
}

func NewScheduler(interval, max time.Duration, jitter func(string) time.Duration) *Scheduler {
	if max < interval {
		max = interval
	}
	return &Scheduler{
		Interval:   interval,
		MaxBackoff: max,
		Jitter:     jitter,
		Entries:    make(map[string]*Entry),
	}
}

func (s *Scheduler) Add(id string, now time.Time) {
	s.Entries[id] = &Entry{ID: id, Next: now}
}

func (s *Scheduler) jitter(id string) time.Duration {
	if s.Jitter == nil {
		return 0
	}
	return s.Jitter(id)
}

func (s *Scheduler) Due(ids []string, now time.Time) []string {
	ordered := append([]string(nil), ids...)
	sort.Strings(ordered)
	var due []string
	for _, id := range ordered {
		entry := s.Entries[id]
		if entry != nil && !entry.Next.After(now) {
			due = append(due, id)
		}
	}
	return due
}

func (s *Scheduler) Record(id string, ok bool, at time.Time) {
	entry := s.Entries[id]
	if entry == nil {
		s.Add(id, at)
		entry = s.Entries[id]
	}
	if ok {
		entry.Failures = 0
		entry.Next = at.Add(s.Interval + s.jitter(id))
	} else {
		entry.Failures++
		backoff := s.Interval * 2
		for i := 1; i < entry.Failures && backoff < s.MaxBackoff; i++ {
			backoff *= 2
		}
		if backoff > s.MaxBackoff {
			backoff = s.MaxBackoff
		}
		entry.Next = at.Add(backoff + s.jitter(id))
	}
	entry.Last = at
}

func (s *Scheduler) Line(id string) string {
	entry := s.Entries[id]
	state := "ok"
	if entry.Failures > 0 {
		state = fmt.Sprintf("failed %d", entry.Failures)
	}
	return fmt.Sprintf("%s: %s next %s last %s", id, state, stamp(entry.Next), stamp(entry.Last))
}

func stamp(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05 UTC")
}

func printDue(s *Scheduler, ids []string, now time.Time) {
	due := s.Due(ids, now)
	fmt.Printf("due %s:", stamp(now))
	for i, id := range due {
		if i > 0 {
			fmt.Print(",")
		}
		fmt.Printf(" %s", id)
	}
	fmt.Println()
}

func main() {
	base := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	s := NewScheduler(time.Minute, 8*time.Minute, func(id string) time.Duration {
		if id == "alpha" {
			return time.Second
		}
		return 2 * time.Second
	})
	s.Add("alpha", base)
	s.Add("beta", base)

printDue(s, []string{"beta", "alpha"}, base)
	s.Record("alpha", true, base)
	s.Record("beta", false, base)
	fmt.Println(s.Line("alpha"))
	fmt.Println(s.Line("beta"))
	printDue(s, []string{"beta", "alpha"}, base.Add(61*time.Second))
}
```

`Due` sorts the IDs, so a map of entries cannot change the output order. `Add` makes a source due immediately; the first probe is not delayed by jitter. `Record` writes the last check and the next check together, so the row cannot show one without the other.

The first failure waits two intervals. The second waits four, and so on, until `MaxBackoff`. The jitter is added after the cap; a capped source still spreads out by its stable offset.

In the app, a ticker asks for due sources every few seconds. It must pass a context to each probe and skip the next tick while that probe is still running. Two probes for one source would race on the same entry.


## Run this


```bash
go run main.go
```


## See this


```text
due 2026-01-15 12:00:00 UTC: alpha, beta
alpha: ok next 2026-01-15 12:01:01 UTC last 2026-01-15 12:00:00 UTC
beta: failed 1 next 2026-01-15 12:02:02 UTC last 2026-01-15 12:00:00 UTC
due 2026-01-15 12:01:01 UTC: alpha
```


## How it works


### Step 1: `Next` is stored, so restarts do not reset the plan

A computed `Next` from `Last` alone loses the backoff after a restart, and every failing source is retried at once on the next start. Storing `Next` keeps the plan on disk with the rest of the health record.

`Add` sets `Next` to now, so a new source is probed once and not after one interval. A reader who installs a source wants to know whether it works today, not in an hour. The same rule covers a source the reader just re-enabled.

### Step 2: backoff doubles and stops at a cap

The wait grows with `Failures` and stops at `MaxBackoff`. A doubling without a cap grows past a day after eleven failures, and the source is never checked again. The cap keeps recovery possible.

`Record` writes both `Last` and `Next` in one call, so a crash cannot leave the two out of step. A failure count that survives but a next time that does not makes the scheduler retry a dead site every minute after a restart.

### Step 3: the cap is never below the interval

`if max < interval { max = interval }` in the constructor. A cap smaller than the base interval makes a failing source checked more often than a healthy one, which is the opposite of what the reader wants.

The check runs once, at construction. Comparing on every `Record` call hides the bad config in a branch nobody reads. The reader then cannot tell why a failing source is checked more often than a working one.

### Step 4: jitter is a function, not a random call

`Jitter func(string) time.Duration` takes the source ID. A test passes `func(string) time.Duration { return 0 }` and gets exact times. A `math/rand` call inside the scheduler makes every test flaky and every failure impossible to reproduce.

Jitter is added after the cap, so a failing source still lands off the exact minute. Adding it before the cap would let a large jitter push the wait past `MaxBackoff`, and the cap would stop meaning anything.

### Step 5: due checks are sorted

The list of due sources is sorted by ID. A map range would check them in a different order per run, and the reader would see the health list reshuffle for no reason.

`Due` copies the ids and returns a new slice, so the caller cannot delete from the scheduler's map by accident. A source removed from the returned slice stays scheduled, and the health report still shows it.


## Your turn

Keep the scheduler separate from the probe. The scheduler answers "when is this source due?". The probe answers "what happened when I called it?". Do not put both responsibilities in one type.

1. In the engine package, add an `Entry` and a `Scheduler` beside the probe. The scheduler owns interval, maximum backoff, jitter, and a map from source ID to entry. **Check:** `cd course/app && go build ./internal/engine` passes with no new network call.
2. Add `Add`, `Due` and `Record`. `Due` returns IDs in sorted order. `Record` updates `Last`, `Next` and `Failures` under one lock. **Check:** a source added at a fixed time is due at that time, and a success sets a later next time.
3. Add a stable jitter function. Jitter is a small extra delay, so two sources do not start at the same instant. It takes the source ID and returns the same duration on every call. Do not use `math/rand` without a seed you store. **Check:** two calls for one ID return the same value; two different IDs can differ.
4. Make the first failure wait two intervals, then double up to a maximum. Reset the failure count after a success. **Check:** failure one, two and the capped failure print the expected next times.
5. `internal/ui/settings.go`: show the last check and the next check for each source. A source that has never been checked must say `never`, not a zero date. **Check:** the row contains both labels and the never-checked case does not show a year zero.
6. `internal/ui/settings.go`: add a `Schedule` method to `SettingsScreen` for one probe cycle. A ticker is a timer that calls a function at a fixed interval; the app loop can call this method, but the model does not own a window. Collect due IDs, release the lock, probe with a timeout, then record every result. Do not start a second probe for an ID that is still running. **Check:** a slow fake probe returns one row, and the scheduler still lists the next due time.
7. Add tests with a fixed clock: success, failure, cap, jitter and a source that is not due. **Check:** `cd course/app && go test ./internal/engine ./internal/ui` passes without a network.
8. Run the app's health path twice with the fixed clock. **Check:** both runs print the same next and last times.


## Check your work

- [ ] A new source is due once, then waits for its interval. - [ ] A failed source waits longer, up to the cap. - [ ] A success resets the failure count. - [ ] Two runs with the same clock produce the same times. - [ ] A source that was never checked says `never`.

- [ ] No probe holds the scheduler lock during the call. - [ ] A slow probe cannot start twice for the same source.


## If it fails

- **Every source is due on every tick:** `Record` never updates `Next`, or the loop ignores `Due` and probes the full list. Probe only the returned IDs. - **The next time changes on each run:** jitter uses an unseeded random source or the current clock. Pass the ID and a stored seed; keep the clock injected.

- **The failure wait never grows:** the backoff is reset before it is used, or the loop starts from the wrong count. Compute from `Failures`, then assign it. - **The wait grows without limit:** cap it with `MaxBackoff` after the doubling loop. - **The UI freezes while a source is down:** the probe runs inside the button or under the scheduler lock.

Move the call outside the lock and update the row with `fyne.Do`. - **A source has two probes at once:** the ticker does not track in-flight IDs. Mark one in flight, skip it on the next tick, and clear the mark when the result is recorded. - **The time is different for two users:** format a UTC time.

Do not print a local zone without its offset.


## Next

[Lesson 103 ,  HTTP cache](103-http-cache.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
