# 54. Reader state and paging

**Time:** 75 min
**Builds on:** [Lesson 27 ,  Series and Chapter](../book-3-core/27-series-and-chapter.md). You need: a chapter with a page count.

## What you build

![54-reader-state](../images/54-reader-state.png)

The reader shows one page at a time. The page number is the only state that matters, and every way of turning a page has to agree on it: a tap, an arrow key, a swipe and the progress bar.

Without one function per movement, each control changes the page number itself and four controls means four edge cases. A tap past the last page must stop. A swipe back at page zero must stop. A progress bar dragged to the end must not produce page 200 of 20.

So the page lives in one `State`, and one function per movement returns the next state plus a `bool` that says whether the move happened. The screen decides what to do when the answer is `false`. The app file is `internal/reader/state.go`.

## Type this

The reader shows one page at a time. The page number is the only state that matters, and every way of turning a page has to agree on it: a tap, an arrow key, a swipe and the progress bar.

`State` holds the page `Index`, the page count `Total`, and the reading `Dir`. The index is zero based, so page 1 is index 0, and `Total` is a count, not an index. Keep those two ideas apart and the guard writes itself: the last valid index is `Total - 1`.

`Direction` is a number with three names: `LTR`, `RTL` and `Webtoon`. `Next` and `Prev` take a state and return two values: the new state and a `bool` that answers one question, did the page change?

Without one function per movement, each control changes the page number itself and four controls means four edge cases. A tap past the last page must stop. A swipe back at page zero must stop. A progress bar dragged to the end must not produce page 200 of 20. With one function per movement, the edge lives in one place per direction and the screen only reads the answer.

The lab walks a five-page chapter from the start to the end, prints both moves, then presses Next once more to show the stop.

In the app, this is `internal/reader/state.go`.

```go
package main

import "fmt"

type Direction int

const (
	LTR Direction = iota
	RTL
	Webtoon
)

type State struct {
	Index int
	Total int
	Dir   Direction
}

func Next(s State) (State, bool) {
	if s.Index >= s.Total-1 {
		return s, false
	}
	s.Index++
	return s, true
}

func Prev(s State) (State, bool) {
	if s.Index <= 0 {
		return s, false
	}
	s.Index--
	return s, true
}

func main() {
	s := State{Index: 0, Total: 5, Dir: LTR}
	fmt.Printf("start: %d/%d\n", s.Index, s.Total)

	s, ok := Next(s)
	fmt.Printf("next: %d %v\n", s.Index, ok)

	s, ok = Prev(s)
	fmt.Printf("prev: %d %v\n", s.Index, ok)

	for s.Index < s.Total-1 {
		s, _ = Next(s)
	}
	s, ok = Next(s)
	fmt.Printf("end: %d %v\n", s.Index, ok)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
start: 0/5
next: 1 true
prev: 0 true
end: 4 false
```

## How it works

### Step 1: `State` is small and copyable

`Index`, `Total` and `Dir` are plain values. `Next` and `Prev` take a state and return a new one, so there is no shared value to race with when the window redraws.

Lesson 56 adds zoom and pan to the same struct, and the same shape keeps working. A pointer receiver here would let one callback change the page while another is drawing it.

### Step 2: the `bool` is the important half

`(State, bool)` answers two questions at once: where the reader is, and whether this press did anything. A caller that reads only the state cannot tell "moved to the last page" from "was already there".

The screen uses the `bool` to ignore a tap at the end instead of repainting the same page. Without it, the screen would compare the old and new state on every press, which is the same check written in a worse place.

### Step 3: the guard comes before the change

`if s.Index >= s.Total-1` returns the state unchanged. The comparison is against `Total-1` because indexes start at zero.

An off-by-one here shows one page past the end, which is a blank screen and a bug report about missing pages. The reverse mistake, `>` instead of `>=`, lets the index reach `Total`, and the page loader asks for a page that does not exist.

### Step 4: the loop proves termination

The `for s.Index < s.Total-1` loop presses Next until the last page, then presses once more. The final print shows `4 false`: the index stops at four of five pages, and the end is a real, visible state rather than a stall.

If a bug let Next wrap to zero, this loop would run forever. A loop that ends is proof that the guard works, which a single call cannot show.

### Step 5: the reader does not open the next chapter

Reaching the last page is not a chapter change. `ChapterID` stays as it is, and the screen decides whether to offer the next chapter.

A state that opened the next chapter by itself would make a back gesture land in a different chapter than the one the reader was reading. It would also load pages in the middle of a turn, which is the freeze this book spent a lesson removing. The screen is the only place that knows whether a next chapter exists, so the state cannot make that decision without guessing wrong.

### Step 6: `Dir` changes the meaning of a turn

The direction is part of the state because a turn in a right-to-left book is not the same turn. Lessons 55 and 56 read this field and swap the pair order and the key mapping.

The state carries the fact once, and every input reads it from there. A second copy of the setting in the screen would drift the first time a reader changed the direction while a chapter was open. The call is `Direction`. 
## Your turn

The state moves the page; the screen decides what happens next.

1. Add `ChapterID` to `State`. **Check:** a state built for chapter `c1` still carries `c1` after Next and Prev.
2. Add `Finished`. It is true when the chapter has at least one page and the index is on the last page. **Check:** a five-page chapter is finished at index 4, and a zero-page chapter is not finished.
3. Test both ends. **Check:** Next at the last page returns `false` and keeps the index; Prev at page 0 returns `false` and keeps the index.
4. Leave the next-chapter decision to the reader screen. **Check:** reaching the last page does not change `ChapterID` or open a new chapter by itself.

## Check your work

- [ ] `ChapterID` survives page moves.
- [ ] `Finished` is false for a zero-page chapter.
- [ ] Next and Prev do not wrap.
- [ ] The state does not open the next chapter.

## If it fails

- **Next wraps to page 0:** check the last-page condition before you add one. Return the same state on failure.
- **A zero-page chapter reports finished:** check `Total > 0` first; `Total-1` is `-1` otherwise.
- **The chapter ID disappears:** copy the whole state in Next and Prev; do not build a new state from only the index.
- **The reader jumps chapters by itself:** keep that decision in the screen, outside `Next` and `Prev`.

## Next

[Lesson 55 ,  Fit, spreads and webtoon](55-reader-fit-and-spread.md)
