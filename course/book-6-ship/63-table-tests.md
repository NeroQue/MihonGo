# 63. Table tests and fakes

**Time:** 75 min
**Builds on:** [Lesson 31 ,  The store save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md). You need: `Series`, the `Repository` ideas `Put` and `All`, and the history record. The lab uses a small `Series` value so it fits in one file; the same test shape works for `Progress`.

A **table test** is one test function with a list of cases. Each case has a name, an input and the result you want. A **fake** is a small implementation of an [interface](../reference/glossary.md#interface) that behaves like the real thing. It stores data or returns an error you choose.

You will test a chapter number parser and a fake repository. The parser is pure logic: text goes in, a number comes out. The fake has no disk and no window, so the test is fast and repeatable.

## What you build

![63-table-tests](../images/63-table-tests.png)

Lesson 28 asked for one table test. This lesson explains why the table is worth the extra lines, and how to write one that fails for a useful reason.

A **table test** is one test function and a slice of cases. Each case has a name, an input and the expected result. The loop runs them all, so a new case costs three lines. The alternative, one test function per case, hides the rule inside a test name and repeats the setup.

The lab runs six parser cases and two checks against a fake repository. `git` has no part in it. The app test file is `internal/domain/domain_test.go`, and the same shape replaces the single case you wrote in Lesson 28.

## Type this

A test function with one case tells you one thing. A table test runs six cases in one loop, and each case carries the name that will appear in the output.

Each case is a value: a name, the input and the wanted result. `Series` is the record the fake stores, `Repo` is the two methods the app needs, and `Put` and `All` are those methods. The loop compares the result with the wanted value and prints the name when the two fail to match. A new rule costs one line, and a failure names the rule without a debugger.

The second half uses a fake. `Repo` is the interface the store satisfies. `fakeRepo` satisfies it with a map and a planted error, so the error path runs with no disk and no delay. A fake with a database, a clock and a logger is a second implementation, and it brings its own bugs.

The lab prints one line per case and exits non-zero when any case fails.

This is a complete program. In the app, the parser cases go in `internal/domain/domain_test.go`; the fake goes in the test file of the package that needs it.

```go
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Series struct {
	ID    string
	Title string
}

type Repo interface {
	Put(Series) error
	All() []Series
}

type fakeRepo struct {
	data map[string]Series
	fail error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{data: make(map[string]Series)}
}

func (f *fakeRepo) Put(s Series) error {
	if f.fail != nil {
		return f.fail
	}
	f.data[s.ID] = s
	return nil
}

func (f *fakeRepo) All() []Series {
	out := make([]Series, 0, len(f.data))
	for _, s := range f.data {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func ParseChapterNumber(s string) float64 {
	s = strings.TrimSpace(s)
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n < 0 {
		return -1
	}
	return n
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
	cases := []struct {
		name string
		in   string
		want float64
	}{
		{"whole", "12", 12},
		{"decimal", "10.5", 10.5},
		{"extra-part", "12.5.1", -1},
		{"empty", "", -1},
		{"word", "Extra", -1},
		{"negative", "-1", -1},
	}
	for _, c := range cases {
		check("parse/"+c.name, ParseChapterNumber(c.in), c.want)
	}

	var repo Repo = newFakeRepo()
	check("fake/stores-one", repo.Put(Series{"s1", "Blue Hour"}) == nil && len(repo.All()) == 1, true)
	repo.(*fakeRepo).fail = fmt.Errorf("disk full")
	check("fake/reports-error", repo.Put(Series{"s2", "Paper Moon"}) != nil, true)

	if failed {
		os.Exit(1)
	}
	fmt.Println("PASS: 6 table cases, 2 fake checks")
}
```

## Run this

```bash
go run main.go
```

## See this

```text
PASS parse/whole
PASS parse/decimal
PASS parse/extra-part
PASS parse/empty
PASS parse/word
PASS parse/negative
PASS fake/stores-one
PASS fake/reports-error
PASS: 6 table cases, 2 fake checks
```

## How it works

### Step 1: the case struct names the parts

`name`, `in` and `want` are the three things a reader of a failure needs. `name` says which rule broke, `in` is the value that broke it, and `want` is the answer the code should have produced.

A test without `name` prints `case 3 failed`, and you count rows to find it. The name costs one string and saves that count on every failing run.

### Step 2: the failure message carries both values

`fmt.Printf("FAIL %s: got %v, want %v")` prints the difference without a debugger. The same message works in `t.Run` later, where the subtest name is the case name and the failing row appears in the report.

A test that only says `false` costs a second run with a print statement inside the code, which is how a one-line fix turns into a detour. A message with both values answers the question at the moment it appears.

### Step 3: a fake removes the slow part

`fakeRepo` holds a map and an error field. `Put` returns the planted error, so the error path runs without a disk.

A fake is small on purpose: three fields and two methods. A fake with a database, a clock and a logger is a second implementation, and it arrives with its own bugs. The two checks at the end prove both paths: one store, then one error.

### Step 4: `All` sorts, so the output is stable

A map range gives a random order, and a test that compared slices would pass or fail by luck. `All` sorts by ID, so the fake is predictable.

The same rule applies to the real store in `internal/domain`. The test proves the order the app promised the screen, and the screen stops moving.

When the order breaks, the failure names the case and both values, so you know it is the sort and not the map.

### Step 5: one `failed` flag ends the process

Each check sets `failed` and keeps going, so one run reports every broken case.

`os.Exit(1)` at the end makes the command fail for `go test` and for CI: the process exits non-zero and the run fails. Exit on the first failure and the other five cases stay hidden until the first one is fixed, one rebuild at a time. A five-minute test run then becomes five runs.

## Your turn

Let the test tell you what the parser does.

1. Read the existing table and its failure message. Add a case named `Chapter 12` with the result you believe is correct. **Check:** the new case runs and reports a clear `got` and `want` value.
2. Run the lab. If it fails, read the first mismatch before you edit the parser. **Check:** the lab prints a `FAIL` line with both `got` and `want`, or a `PASS` line when your expected value matches the current parser.
3. Make the smallest parser change that satisfies the case. Run the lab again. **Check:** every existing case still passes.
4. Copy the case into the app test in `internal/domain/domain_test.go`, run `go test ./internal/domain`, then fix the app parser. **Check:** the app test fails before the fix and passes after it.

## Check your work

- [ ] The new case has a name, input and expected value.
- [ ] The failure message prints both `got` and `want`.
- [ ] The app test failed before the parser change.
- [ ] `go test ./internal/domain` is green after the change.

## If it fails

- **The new case passes before the fix:** your expected value is wrong, or the parser already handles the prefix. Re-read the parser.
- **The test panics:** the parser indexes an empty string. Check `TrimSpace` and the length before slicing.
- **The lab passes but the app test fails:** the two parsers differ. Move the rule into the app package instead of copying it.
- **Only the new case fails:** keep the old cases; do not delete a case to make the table green.

## Next

[Lesson 64 ,  Fuzz and Fyne tests](64-fuzz-fyne-tests.md)
