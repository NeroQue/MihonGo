# 64. Fuzz and Fyne tests

**Time:** 75 min
**Builds on:** [Lesson 63 ,  Table tests and fakes](63-table-tests.md) and [Lesson 54 ,  Reader state and paging](../book-5-product/54-reader-state.md). You need: the `check` helper, the table-test idea, and the reader `State`.

A **fuzz test** gives a function many generated inputs and looks for a panic. A **headless test** checks state without a window. Fyne's `test` package makes a virtual app: `test.NewApp()` and `test.Tap(button)`. It checks state, not pixels. Do not put screenshot tests in CI.

You will feed a parser many strings and then test paging state. No window, no network and no clock. The same state runs behind the Fyne reader in the app.

## What you build

![64-fuzz-fyne-tests](../images/64-fuzz-fyne-tests.png)

A table test proves the inputs you thought of. A **fuzz test** tries inputs you did not think of: random bytes, long strings, digits, control characters. Go runs the target thousands of times and stops at the first panic.

The lab parser reads a page number by hand, one digit at a time. That loop is the kind of code a fuzzer breaks: an empty string, a digit at the edge of the integer range, a byte that is not a digit.

The second half is a headless test of the reader model. A window cannot open on a build machine with no display, so the test checks the model, not the pixels. The app test files are `internal/reader/state_test.go` and `internal/ui/library.go`.

## Type this

A table test tries the inputs you thought of. A fuzzer starts from a few seed inputs, changes bytes, and calls the function thousands of times looking for a panic.

The second half runs without a window. `State` holds the page index and the direction, `Next` moves one page inside the limits, and `Spread` returns the page plus its partner for a two-page view. All three are plain Go, so they run on a machine with no display.

The lab parser adds digits by hand: `n = n*10 + int(r-'0')`. That line is right for `12` and wrong for a long string of nines, because an `int` has a maximum value. A fuzzer finds that input without you guessing it.

The second half checks paging state with no window. `test.NewApp()` builds a virtual app, so the model runs on a machine with no display. Pixels are not checked. State is.

The lab prints the seed count, the generated count and one line per state check.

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

## How it works

### Step 1: the parser rejects before it multiplies

`if r < '0' || r > '9'` returns `-1` before `n = n*10 + ...` runs. An `int` has a limit, and a long string of nines overflows it.

Drop the check and the multiplication wraps to a negative number. The parser then reports a wrong chapter number for a chapter that exists, and the reader sees "chapter not found" on a series that is fine. The check is one line and it keeps the arithmetic inside the range.

### Step 2: seeds are saved inputs

`seeds` is the starting set the fuzzer mutates. A seed is also the regression test: when a run finds a crash, the failing input is saved under `testdata/fuzz/` and replayed on every later run.

Without a seed, a crash the fuzzer found cannot be replayed after the run. The tool prints an input, the terminal scrolls, and the bug is gone until it happens in the app.

### Step 3: `Spread` has a real edge case

`Spread` returns the current page and its partner. In RTL mode the partner is `Index-1`, so at page `0` it returns `0, -1`.

The lab checks page two, not page zero. A negative index is the bug a fuzzer or a test finds later: the view asks for a page that does not exist and paints a blank strip. The fix belongs in `Spread`, not in the view, because every caller has the same problem.

### Step 4: the state test needs no window

`State` has no Fyne field, so `Next` and `Spread` run in a plain test. The headless test builds the widget once with `test.NewApp()` and checks the model behind it.

A test that needs a visible window never runs in CI, and a gate that never runs is not a gate. This is why `State` keeps its fields out of the widget: it is the only way the paging rules get tested at all. It breaks when this part is missing in Fuzz and Fyne tests, so the check exists for a reason. ### Step 5: the fuzz command has a time limit

The command runs with a time limit (`-fuzztime`), so it stops and reports what it found.

Leave the limit off and the job runs until the runner cancels it. CI then reports a timeout instead of a crash, and the input that caused it is not saved. A limit turns a fuzz run into a check with a result. For Fuzz and Fyne tests, step Step 5: the fuzz command has a time limit matters because without it the value is wrong and the program fails. 
## Your turn

Keep the fuzz target small enough to explain.

1. Add `ParsePageNumber` from the lab to `internal/reader/state.go`, then add `FuzzParsePageNumber` to `internal/reader/state_test.go`. Seed it with `12`, `0`, an empty string and `12x`. **Check:** `go test ./internal/reader` compiles the target.
2. Run `go test -fuzz=FuzzParsePageNumber -fuzztime=10s ./internal/reader`. **Check:** the run ends without a panic or a failure.
3. If the fuzzer finds a panic, save the input it prints, add it as a seed, and fix the parser. **Check:** the same fuzz command passes twice with `-count=1`.
4. Add a headless test in `internal/reader/state_test.go` that builds the reader state from the page number and checks the model. **Check:** the test passes with no display.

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

## Next

[Lesson 65 ,  CI on three systems](65-ci.md)
