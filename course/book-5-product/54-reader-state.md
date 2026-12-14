# 54. Reader state and paging

**Time:** 75 min
**Builds on:** [Lesson 27 — Series and Chapter](../book-3-core/27-series-and-chapter.md). You need: a chapter with a page count.

## Type this

The reader is a state. `Next` and `Prev` change only the index. They do not draw, load or save.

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
