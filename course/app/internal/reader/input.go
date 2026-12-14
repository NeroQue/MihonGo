package reader

import "image"

type Action int

const (
	None Action = iota
	NextPage
	PrevPage
	ZoomIn
	ZoomOut
	ResetZoom
)

func FromKey(key string) Action {
	switch key {
	case "right", "d", "space":
		return NextPage
	case "left", "a":
		return PrevPage
	case "+", "=":
		return ZoomIn
	case "-":
		return ZoomOut
	case "0":
		return ResetZoom
	}
	return None
}

func Apply(s State, a Action, viewport, page image.Point) State {
	switch a {
	case NextPage:
		s, _ = Next(s)
	case PrevPage:
		s, _ = Prev(s)
	case ZoomIn:
		s.Zoom, s.Offset = ZoomAt(s.Zoom, 1.2, image.Point{viewport.X / 2, viewport.Y / 2}, s.Offset)
	case ZoomOut:
		s.Zoom, s.Offset = ZoomAt(s.Zoom, 1/1.2, image.Point{viewport.X / 2, viewport.Y / 2}, s.Offset)
	case ResetZoom:
		s.Zoom = 1
		s.Offset = image.Point{}
	}
	s.Offset = ClampOffset(s.Offset, viewport, page, s.Zoom)
	return s
}
