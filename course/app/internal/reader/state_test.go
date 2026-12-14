package reader

import (
	"image"
	"testing"
)

func TestNextAndPrev(t *testing.T) {
	s := State{Index: 0, Total: 3}
	s, ok := Next(s)
	if !ok || s.Index != 1 {
		t.Fatalf("next = %+v, %v", s, ok)
	}
	s, ok = Prev(s)
	if !ok || s.Index != 0 {
		t.Fatalf("prev = %+v, %v", s, ok)
	}
	if _, ok := Prev(s); ok {
		t.Fatal("prev at the first page must fail")
	}
	s = State{Index: 2, Total: 3}
	if _, ok := Next(s); ok {
		t.Fatal("next at the last page must fail")
	}
}

func TestFitScale(t *testing.T) {
	page := image.Point{1000, 2000}
	viewport := image.Point{500, 500}
	if got := FitScale(page, viewport, FitWidth); got != 0.5 {
		t.Fatalf("width = %v", got)
	}
	if got := FitScale(page, viewport, FitHeight); got != 0.25 {
		t.Fatalf("height = %v", got)
	}
	if got := FitScale(page, viewport, FitOriginal); got != 1 {
		t.Fatalf("original = %v", got)
	}
}

func TestPairs(t *testing.T) {
	got := Pairs(4, LTR, true)
	want := [][2]int{{0, -1}, {1, 2}, {3, -1}}
	if len(got) != len(want) {
		t.Fatalf("pairs = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pairs = %v, want %v", got, want)
		}
	}
	if Pairs(5, Webtoon, false) != nil {
		t.Fatal("webtoon must not use pairs")
	}
}

func TestZoomAndClamp(t *testing.T) {
	zoom, offset := ZoomAt(1, 2, image.Point{100, 100}, image.Point{})
	if zoom != 2 || offset != (image.Point{-100, -100}) {
		t.Fatalf("zoom = %v, offset = %v", zoom, offset)
	}
	got := ClampOffset(image.Point{500, 500}, image.Point{100, 100}, image.Point{200, 200}, 2)
	if got != (image.Point{150, 150}) {
		t.Fatalf("clamp = %v", got)
	}
}
