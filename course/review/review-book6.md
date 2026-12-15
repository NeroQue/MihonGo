# Review lab: Book 6 (tests and shipping)

**Time:** 20 min. Revisits Lessons 63–69.

## Task

Write a table test and a fuzz target for a natural-sort compare.

## Type this

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func lessNatural(a, b string) bool {
	na, _ := strconv.Atoi(strings.TrimSuffix(a, ".txt"))
	nb, _ := strconv.Atoi(strings.TrimSuffix(b, ".txt"))
	if na != 0 && nb != 0 {
		return na < nb
	}
	return a < b
}

func TestLessNatural(t *testing.T) {
	cases := []struct{ a, b string; want bool }{
		{"2.txt", "10.txt", true},
		{"10.txt", "2.txt", false},
		{"a.txt", "b.txt", true},
	}
	for _, c := range cases {
		if got := lessNatural(c.a, c.b); got != c.want {
			t.Errorf("lessNatural(%s,%s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func FuzzLessNatural(f *testing.F) {
	f.Add("2.txt", "10.txt")
	f.Fuzz(func(t *testing.T, a, b string) {
		_ = lessNatural(a, b)
	})
}

func main() { fmt.Println("ok") }
```

## Run this

```
go test -run TestLessNatural -v .
go test -fuzz=FuzzLessNatural -fuzztime=5s .
```

## See this

```
--- PASS: TestLessNatural (0.00s)
PASS
```

## Check

- The fuzz run finishes without a crash.
- No panic on empty strings.