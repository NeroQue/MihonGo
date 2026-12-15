# 15. Goroutines and channels

**Time:** 45 minutes.
**Builds on:** [Lesson 14 ,  Interfaces](14-interfaces.md). You need: the `library` package, a program that starts with `go run .`, and functions you can call.

## What you build

![15-goroutines-and-channels](../images/15-goroutines-and-channels.png)

One search takes 50 ms. Three searches, one after another, take 180 ms. The three sources do not depend on each other, so the order does not matter. The waiting is the whole cost.

A **[goroutine](../reference/glossary.md#goroutine)** is a function that runs beside the current one. A **channel** carries values from one goroutine to another. You start three searches at once, each search sends its result into the channel, and `main` collects three results.

You build this in `main.go` with a slow fake search. The app uses the same pattern in `internal/work/pool.go`: each source runs in its own goroutine and the results come back through a channel. When you reach Book 4 you will add cancellation, limits and caching to it. Today the goal is one idea: start work at the same time, collect it in one place.

The output will show a total near 70 ms, not 180 ms. That number is the proof that the searches ran together.

## Type this

`time.Sleep` stands in for a network call. It pauses one goroutine and does not stop the others. Each source returns a small `result`, and `searchAll` owns the channel and the collection.

The keyword `go` starts a function and returns at once, so `main` keeps going while the three searches sleep. A channel has a type, here `chan result`.

The arrow moves a value. `results <- r` sends into the channel. `<-results` receives one value from it. A function that takes `ch chan result` can send, because the channel is shared by every goroutine that holds it.

The receive loop runs three times, once for each start. Skip one receive and a value stays in the buffer; the program prints two results and exits. Ask for more values than you sent and Go stops the program with `all goroutines are asleep`, which means no work is left that can make progress.

Replace `main.go` with this:

```go
package main

import (
	"fmt"
	"time"
)

type result struct {
	source string
	titles []string
}

func search(name string, delay time.Duration) result {
	time.Sleep(delay)
	return result{
		source: name,
		titles: []string{name + ": One", name + ": Two"},
	}
}

func searchAll(names []string) []result {
	ch := make(chan result, len(names))
	for _, name := range names {
		go func(name string) {
			ch <- search(name, delayFor(name))
		}(name)
	}

	results := make([]result, 0, len(names))
	for range names {
		results = append(results, <-ch)
	}
	return results
}

func delayFor(name string) time.Duration {
	if name == "Local" {
		return 50 * time.Millisecond
	}
	if name == "MangaDex" {
		return 60 * time.Millisecond
	}
	return 70 * time.Millisecond
}

func main() {
	start := time.Now()
	for _, r := range searchAll([]string{"Local", "MangaDex", "Slow Site"}) {
		fmt.Printf("%s: %d results\n", r.source, len(r.titles))
	}
	fmt.Println("took", time.Since(start).Round(10*time.Millisecond))
}
```

## Run this

```bash
go run .
```

## See this

```text
Local: 2 results
MangaDex: 2 results
Slow Site: 2 results
took 70ms
```

The last line can move by 10 ms on a busy machine. What matters is that it is near 70, not near 180.

## How it works

### Step 1: the cost of doing one thing at a time

Call `search("Local", 50ms)`, then `search("MangaDex", 60ms)`, then the slow one. Each call sleeps, so the waits add: 50 + 60 + 70 = 180 ms. Nothing is computed during that time. The program is asleep, not busy.

One slow source holds up every source after it. Add a source that waits two seconds and the local answer, ready in 50 ms, still reaches the screen two seconds late. The cost is paid by the reader, who sees an empty list while the fastest source has already answered.

### Step 2: start a function beside you

```text
go func(name string) {
	ch <- search(name, delayFor(name))
}(name)
```

`go` in front of a call means "start this and continue at once". The call returns immediately, before `search` has finished. Three of these start three goroutines. `main` does not wait for them here.

The `(name)` at the end is the call. The function literal is the value being called. Without the final `(name)`, you define a function and never run it.

### Step 3: pass the name as a parameter

The goroutine needs the name from the loop. You pass it as a parameter instead of reading the loop variable inside the literal.

Before Go 1.22, all three goroutines could read the same loop variable and print `Slow Site` three times. Go 1.22 gives each iteration a new variable, so both forms work now. The parameter is still the clearer line: what the goroutine needs, it receives.

### Step 4: the channel

```text
ch := make(chan result, len(names))
```

`make(chan result, 3)` creates a channel that carries `result` values and holds three of them. A channel is a queue with a type: send with `ch <- v`, receive with `<-ch`.

The buffer of three means each send completes even when the receiver is not ready yet. With no buffer, `make(chan result)`, a send waits until a receiver arrives. Both work here, because `main` reaches the receive loop while the goroutines sleep. The buffer removes a timing rule you would otherwise have to think about.

### Step 5: receive once per source

This loop is where the speed becomes visible, and where a wrong count hangs the program. `for i := 0; i < 3; i++` receives three values, so the bound has to match the number of sources. Leave a stale `2` and the program prints two results and exits while the third value waits in the buffer. A stale `4` asks for more than you sent, and it stops with `all goroutines are asleep`.

```text
for range names {
	results = append(results, <-ch)
}
```

You started three sends, so you receive three times. `<-ch` waits until a value is ready, then returns it. The loop ends after the third receive.

Receiving in a loop is how you avoid guessing which source finishes first. The channel hands you whatever is ready.

### Step 6: the order you get back

The results arrive in finish order: Local (50 ms), MangaDex (60 ms), Slow Site (70 ms). That happens to match the input order here, because the delays increase.

`searchAll` appends whatever `<-results` hands it, so the order is the order of finishing. Swap the two delays and the printed lines swap with them, while the code does not change.

Change the delays and the order changes. This is a real property of the design, not a bug. If a screen needs a fixed order, sort after collection, or keep each result at its input index in the slice.

### Step 7: why the channel is not closed

`close(ch)` tells a receiver "no more values". You know the count, so you do not need the signal.

Closing has a cost: a send on a closed channel panics with `send on closed channel`. Close a channel in the goroutine that sends, after the last send, and only when the receiver loops until the channel closes. For Goroutines and channels, step Step 7: why the channel is not closed matters because without it the value is wrong and the program fails. ## Your turn

1. Add a fourth source, `"Backup"`, to `delayFor` with a delay of 65 ms. **Check:** `go run .` still prints three lines, because the name is not in the input slice yet.
2. Add `"Backup"` to the slice in `main`. **Check:** the program prints four lines, and `Backup: 2 results` comes before `Slow Site: 2 results`.
3. Change the channel line to `make(chan result)`, with no buffer. **Check:** the four lines and the total near 70 ms stay the same, so the buffer is about timing safety, not correctness.
4. Change the slow source delay to 300 ms. **Check:** the total prints near 300 ms. It does not print 420 ms, which proves the searches overlap.

## Check your work

- [ ] Three results arrive and each line ends in `2 results`.
- [ ] The total time is close to the slowest source, not the sum.
- [ ] The goroutine receives `name` as a parameter and not from the loop variable.
- [ ] Removing the `go` keyword makes the total time jump to the sum of the delays.

## If it fails

- **`fatal error: all goroutines are asleep - deadlock!`:** you receive more times than you send, or the channel has no buffer and no receiver ever arrives. Receive exactly `len(names)` times.
- **`panic: send on closed channel`:** `close` runs before the last send. Remove the close, or move it after the last send.
- **Every line says the same source:** the goroutine reads a shared loop variable. Pass `name` as a parameter.
- **The total is about 180 ms:** the `go` keyword is missing, so each call finishes before the next starts.
- **`declared and not used: results`:** you replaced the return and left the slice unused. Return it or print inside the loop.

## Next

[Lesson 16 ,  Context and HTTP](16-context-and-http.md)


## Try it

Change one value in the example and re-run. Notice what changes.
