# 63. Table tests and fakes

**Time:** 75 min
**Builds on:** [Lesson 31 — The store save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 57 — Progress and history](../book-5-product/57-progress-history.md). You need: `Series`, the `Repository` ideas `Put` and `All`, and the history record. The lab uses a small `Series` value so it fits in one file; the same test shape works for `Progress`.

A **table test** is one test function with a list of cases. Each case has a name, an input and the result you want. A **fake** is a small implementation of an interface that behaves like the real thing. It stores data or returns an error you choose.

You will test a chapter number parser and a fake repository. The parser is pure logic: text goes in, a number comes out. The fake has no disk and no window, so the test is fast and repeatable.

## Type this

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

	repo := newFakeRepo()
	check("fake/stores-one", repo.Put(Series{"s1", "Blue Hour"}) == nil && len(repo.All()) == 1, true)
	repo.fail = fmt.Errorf("disk full")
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
