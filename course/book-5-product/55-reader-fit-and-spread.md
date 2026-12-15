# 55. Fit, spreads and webtoon

**Time:** 75 min
**Builds on:** [Lesson 54 ,  Reader state and paging](54-reader-state.md). You need: the reader index and page count.

## What you build

![55-reader-fit-and-spread](../images/55-reader-fit-and-spread.png)

A page of 1000×2000 pixels almost never matches the window. Something has to scale it, and the choice of scale is a reading preference, not a detail: some readers want the whole page visible, some want the page as wide as the window, and some want the original size.

A spread puts two pages side by side. For a left-to-right book the pairs run `(0,1)`, `(2,3)`, and so on. A cover usually sits alone, so the pairs shift by one and the story still opens as `(2,3)`. A webtoon is one tall strip, so there are no pairs at all.

The lab scales one page in four modes and prints the pair list for a five-page chapter. The app file is `internal/reader/fit.go`.

## Type this

A page of 1000×2000 pixels almost never matches the window. Something has to scale it, and the choice of scale is a reading preference, not a detail: some readers want the whole page visible, some want the page as wide as the window, and some want the original size.

`Fit` is the scale mode: `FitContain`, `FitWidth`, `FitHeight` or `FitOriginal`. `Direction` is the reading order from Lesson 54: `LTR`, `RTL` or `Webtoon`. A **spread** is two pages shown together. A **cover alone** puts page 0 in its own pair.

`image.Point` is the standard library's pair of integers, `X` and `Y`, and `image.Pt` builds one. `min` is a Go builtin that returns the smaller of two numbers.

`fitScale` takes the page size, the view size and the mode, and returns one number: the scale factor. `Pairs` takes the page count, the `Direction` and the cover flag, and returns the page pairs. Neither function loads an image or reads a widget.

The result is a scale factor, not a new image size, so one number works for a cover, a page or a spread. A page of 1000 by 2000 in a window of 500 by 1500 gives 0.50 wide and 0.75 high, so `FitContain` picks 0.50 and `FitHeight` picks 0.75.

Pairs come from the index, not from the images. Page 0 alone shifts every later pair by one, so the story still opens on pages 1 and 2. Without that shift, a cover would sit beside page 1 and every spread after it would be off by one page.

The lab scales one page in four modes and prints the pair list for a five-page chapter. The app file is `internal/reader/fit.go`.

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

## How it works

### Step 1: two scale factors, then a choice

`sw` is the view width divided by the page width. `sh` is the same for height. Every mode is a choice between these two numbers and `1`, which is why the switch is four short lines and no math is repeated.

Write the division once and the modes stay consistent. Write `view.X / page.X` inside each branch and one copy will use the wrong field, which produces a scale that is right for landscape pages and wrong for portrait ones.

### Step 2: contain takes the smaller factor

`min(sw, sh)` scales the page until one dimension fills the view and the other leaves a gap. Choosing the larger factor would crop the page, and a cropped page loses panel edges, which is where the dialogue sits.

The gap is visible and harmless. A crop is silent until the reader notices a missing line of text. For Fit, spreads and webtoon, step Step 2: contain takes the smaller factor matters because without it the value is wrong and the program fails. ### Step 3: a zero size returns `1`

`page.X <= 0 || page.Y <= 0` guards against a page that has not loaded. Dividing by zero in Go with `float32` gives `Inf`, and an infinite scale crashes the widget instead of showing the next page.

Returning `1` keeps the screen usable: the page draws at its own size for one frame, and the real size arrives with the image. For Fit, spreads and webtoon, step Step 3: a zero size returns `1` matters because without it the value is wrong and the program fails. ### Step 4: pairs come from the index, not the image

`Pairs` works on numbers. A five-page chapter with the cover alone gives `[0 0]`, `[1 2]`, `[3 4]`. The single page repeats its index, so the view code has one shape: always two slots, sometimes the same page twice.

A pair type that held two image pointers would need a nil check in the view and a rule for the missing half. Two indexes always exist.

### Step 5: the last page becomes its own pair

Inside the loop, `j := i + 1` and then `if j >= total { j = i }`. An odd page count leaves one page at the end, and without that line the last pair points past the chapter.

The reader then sees a blank right-hand page on the final spread, or the view asks for a page the loader does not have. Both look like a missing page in the archive.

### Step 6: webtoon returns no pairs

`if d == Webtoon { return nil }` is a real branch, not a special case in the view. The view asks `Pairs` and gets `nil`, then switches to a scrolling list. One question, one answer, and no mode check inside the layout code.

Without it, a webtoon would be drawn in pairs, which halves the width of every strip and breaks the vertical read the format is built for.

`Pairs` answers with a slice of two indexes. Five pages with the cover flag on gives `[0]`, `[1 2]`, `[3 4]`. The same five pages with the flag off gives `[0 1]`, `[2 3]`, `[4 4]`, because the last page is alone and repeats its index. Webtoon gives an empty slice: there is no pair to draw, so the view draws one page at a time and never asks for a second column.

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

## Next

[Lesson 56 ,  Reader input and zoom](56-reader-input-zoom.md)
