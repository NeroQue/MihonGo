package reader

import "image"

func FitScale(page, viewport image.Point, mode Fit) float32 {
	if page.X <= 0 || page.Y <= 0 || viewport.X <= 0 || viewport.Y <= 0 {
		return 1
	}
	sw := float32(viewport.X) / float32(page.X)
	sh := float32(viewport.Y) / float32(page.Y)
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

// Pairs returns page pairs. -1 means an empty half, for a cover or the last page.
func Pairs(total int, d Direction, coverAlone bool) [][2]int {
	if total <= 0 || d == Webtoon {
		return nil
	}
	var out [][2]int
	start := 0
	if coverAlone {
		out = append(out, [2]int{0, -1})
		start = 1
	}
	for i := start; i < total; i += 2 {
		j := i + 1
		if j >= total {
			j = -1
		}
		if d == RTL {
			out = append(out, [2]int{j, i})
		} else {
			out = append(out, [2]int{i, j})
		}
	}
	return out
}

func ZoomAt(zoom, factor float32, at, offset image.Point) (float32, image.Point) {
	next := zoom * factor
	if next < 0.5 {
		next = 0.5
	}
	if next > 4 {
		next = 4
	}
	if zoom <= 0 {
		zoom = 1
	}
	dx := float32(at.X - offset.X)
	dy := float32(at.Y - offset.Y)
	out := image.Point{
		X: at.X - int(dx*next/zoom),
		Y: at.Y - int(dy*next/zoom),
	}
	return next, out
}

func ClampOffset(offset image.Point, viewport, page image.Point, zoom float32) image.Point {
	if zoom < 1 {
		zoom = 1
	}
	w := int(float32(page.X) * zoom)
	h := int(float32(page.Y) * zoom)
	maxX := (w - viewport.X) / 2
	maxY := (h - viewport.Y) / 2
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if offset.X < -maxX {
		offset.X = -maxX
	}
	if offset.X > maxX {
		offset.X = maxX
	}
	if offset.Y < -maxY {
		offset.Y = -maxY
	}
	if offset.Y > maxY {
		offset.Y = maxY
	}
	return offset
}
