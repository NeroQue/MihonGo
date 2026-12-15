package ui

import (
	"fmt"

	"example.com/yomu/internal/domain"
)

type SeriesState struct {
	Series   domain.Series
	Chapters []domain.Chapter
	Progress domain.Progress
}

type SeriesScreen struct {
	State SeriesState
}

func (s *SeriesScreen) SetProgress(p domain.Progress) {
	s.State.Progress = p
}

func (s *SeriesScreen) Rows() []string {
	out := make([]string, len(s.State.Chapters))
	for i, ch := range s.State.Chapters {
		mark := ""
		if ch.ID == s.State.Progress.ChapterID {
			mark = fmt.Sprintf(" | read %d/%d", s.State.Progress.Page+1, s.State.Progress.Total)
		}
		out[i] = fmt.Sprintf("%s | %d pages%s", ch.Label(), ch.PageCount, mark)
	}
	return out
}
