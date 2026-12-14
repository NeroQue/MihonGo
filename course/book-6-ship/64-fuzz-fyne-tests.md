# 64. Fuzz and Fyne tests

**Time:** 75 min
**Builds on:** [Lesson 63 — Table tests and fakes](63-table-tests.md) and [Lesson 54 — Reader state and paging](../book-5-product/54-reader-state.md). You need: the `check` helper, the table-test idea, and the reader `State`.

A **fuzz test** gives a function many generated inputs and looks for a panic. A **headless test** checks state without a window. Fyne's `test` package makes a virtual app: `test.NewApp()` and `test.Tap(button)`. It checks state, not pixels. Do not put screenshot tests in CI.

You will feed a parser many strings and then test paging state. No window, no network and no clock. The same state runs behind the Fyne reader in the app.

## Type this

This is a complete program. In the app, the fuzz target goes in a `_test.go` file; the state checks go in `internal/reader/state_test.go`.

```go
package main

import (
	"fmt"
	"os"
	"strings"
)

func ParsePageNumber(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return -1
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}

type State struct {
	Index int
	Total int
	RTL   bool
}

func (s *State) Next() bool {
	if s.Index >= s.Total-1 {
		return false
	}
	s.Index++
	return true
}

func (s *State) Spread() (int, int) {
	if s.RTL {
		return s.Index, s.Index - 1
	}
	return s.Index, s.Index + 1
}

var failed bool

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
		failed = true
		return
	}
	fmt.Printf("PASS %s\n", name)
}

func main() {
	seeds := []string{"12", "10.5", "", "Extra", "-1", "12.5.1"}
	for _, s := range seeds {
		_ = ParsePageNumber(s)
	}
	fmt.Printf("fuzz: %d seeds, 0 panics\n", len(seeds))

	for i := 0; i < 50; i++ {
		_ = ParsePageNumber(strings.Repeat("9", i%6))
	}
	fmt.Println("fuzz: 50 generated inputs, 0 panics")

	st := State{Total: 3}
	check("state/next", st.Next(), true)
	check("state/next-again", st.Next(), true)
	check("state/at-end", st.Next(), false)

	st.RTL = true
	st.Index = 2
	a, b := st.Spread()
	check("state/spread-rtl", a*10+b, 21)

	if failed {
		os.Exit(1)
	}
	fmt.Println("PASS: 6 seeds, 50 generated inputs, 4 state checks")
}
```

## Run this

```bash
go run main.go
```

## See this

```text
fuzz: 6 seeds, 0 panics
fuzz: 50 generated inputs, 0 panics
PASS state/next
PASS state/next-again
PASS state/at-end
PASS state/spread-rtl
PASS: 6 seeds, 50 generated inputs, 4 state checks
```

## Your turn

Keep the fuzz target small enough to explain.

1. Add `FuzzParsePageNumber` to `internal/reader/state_test.go`. Seed it with `12`, `0`, an empty string and `12x`. **Check:** `go test ./internal/reader` compiles the target.
2. Run `go test -fuzz=FuzzParsePageNumber -fuzztime=10s ./internal/reader`. **Check:** the run ends without a panic or a failure.
3. If the fuzzer finds a panic, save the input it prints, add it as a seed, and fix the parser. **Check:** the same fuzz command passes twice with `-count=1`.
4. Run the existing headless Fyne test after the parser change. **Check:** the window model still builds without a display.

## Check your work

- [ ] The target is named `FuzzParsePageNumber` and takes `*testing.F`.
- [ ] All four seed inputs are present.
- [ ] The 10-second fuzz run does not panic.
- [ ] The headless Fyne test still passes.

## If it fails

- **`no fuzz targets found`:** the function name must start with `Fuzz`, and the file must end in `_test.go`.
- **The fuzzer panics on empty input:** guard the empty string before indexing or parsing.
- **A failure disappears in the next run:** the failing input was not added as a seed. Add it.
- **The Fyne test needs a display:** use `test.NewApp` and the headless test setup from the lesson, not `ShowAndRun`.
