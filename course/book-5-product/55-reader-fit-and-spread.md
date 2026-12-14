# 55. Fit, spreads and webtoon

**Time:** 75 min
**Builds on:** [Lesson 54 — Reader state and paging](54-reader-state.md). You need: the reader index and page count.

## Type this

The page has a size. The window has a size. One function gives the scale. A second gives the page pairs. A **spread** is two pages shown together. A **cover alone** puts page 0 in its own pair. **Fit** means how the page scales to the window: contain, width, height or original size.

In the app, this is `internal/reader/fit.go`.

```go
package main

import (
	"fmt"
	"image"
)

type Fit int

const (
	FitContain Fit = iota
	FitWidth
	FitHeight
	FitOriginal
)

type Direction int

const (
	LTR Direction = iota
	RTL
	Webtoon
)

func fitScale(page, view image.Point, mode Fit) float32 {
	if page.X <= 0 || page.Y <= 0 {
		return 1
	}
	sw := float32(view.X) / float32(page.X)
	sh := float32(view.Y) / float32(page.Y)
	switch mode {
	case FitWidth:
		return sw
	case FitHeight:
		return sh
	case FitOriginal:
		return 1
	default:
		return min(sw, sh)
	}
}

func Pairs(total int, d Direction, coverAlone bool) [][2]int {
	if d == Webtoon {
		return nil
	}
	var out [][2]int
	start := 0
	if coverAlone && total > 0 {
		out = append(out, [2]int{0, 0})
		start = 1
	}
	for i := start; i < total; i += 2 {
		j := i + 1
		if j >= total {
			j = i
		}
		out = append(out, [2]int{i, j})
	}
	return out
}

func main() {
	page := image.Pt(1000, 2000)
	view := image.Pt(500, 1500)
	fmt.Printf("width: %.2f\n", fitScale(page, view, FitWidth))
	fmt.Printf("height: %.2f\n", fitScale(page, view, FitHeight))
	fmt.Printf("contain: %.2f\n", fitScale(page, view, FitContain))
	fmt.Printf("original: %.2f\n", fitScale(page, view, FitOriginal))
	fmt.Println("pairs:", Pairs(5, LTR, true))
	fmt.Println("webtoon:", Pairs(5, Webtoon, true))
}
```

## Run this

```bash
go run main.go
```

## See this

```text
width: 0.50
height: 0.75
contain: 0.50
original: 1.00
pairs: [[0 0] [1 2] [3 4]]
webtoon: []
```

## Your turn

Keep the page and view sizes fixed while you compare results. The lab names contain as `FitContain`; the reference app starts its `Fit` values at `FitWidth`. If you use the app enum, add a named contain value or keep contain in the default branch; do not assume zero means contain.

1. Open the `FitHeight` branch in `internal/reader/fit.go`. Run `go run main.go` and compare the `height:` line with the height scale you expect from a 1000×2000 page in a 500×1500 view. **Check:** the height scale is `0.75`.
2. Add a test for `fitScale` in contain mode and run `go test ./internal/reader`. Use a page larger than the view in both directions. **Check:** the scale makes the scaled width at most 500 and the scaled height at most 1500.
3. Add an RTL branch to `Pairs` and run `go test ./internal/reader`. Reverse the order of the pairs, not the page numbers inside a pair. **Check:** each pair still reads left page then right page, but the pair list runs from the back of the book to the front.
4. Add a webtoon case and run `go run main.go`. **Check:** `Pairs(5, Webtoon, true)` returns no pairs, and the view uses a scrolling list instead.

## Check your work

- [ ] `FitHeight` divides by the page height, not the page width.
- [ ] Contain mode never scales a page larger than the viewport.
- [ ] RTL reverses the pair order and leaves `[1 2]` as `[1 2]`.
- [ ] Webtoon returns no pairs and does not hide pages.

## If it fails

- **Height scale is the width scale:** use `view.Y / page.Y` in the `FitHeight` branch.
- **RTL prints `[2 1]`:** reverse the slice of pairs, not each pair; the pair contents stay in reading order.
- **The last page disappears:** when `j >= total`, set `j = i` so the final page is its own pair.
- **Webtoon shows blank pages:** return `nil` from `Pairs`; do not return one empty pair.
