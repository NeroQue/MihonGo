package reader

import "image"

type Direction int

const (
	LTR Direction = iota
	RTL
	Webtoon
)

type Fit int

const (
	FitWidth Fit = iota
	FitHeight
	FitOriginal
)

type State struct {
	Index     int
	Total     int
	Direction Direction
	Fit       Fit
	Zoom      float32
	Offset    image.Point
	Spread    bool
}

func Next(s State) (State, bool) {
	if s.Index >= s.Total-1 {
		return s, false
	}
	s.Index++
	return s, true
}

func Prev(s State) (State, bool) {
	if s.Index <= 0 {
		return s, false
	}
	s.Index--
	return s, true
}
