package ui

import (
	"fmt"
	"strings"

	"example.com/yomu/internal/domain"
)

// Card is the data a cover card needs. It is deliberately free of widgets so
// the layout can be tested and the same values can drive Fyne.
type Card struct {
	Title    string
	Subtitle string
	Badge    string
	Progress int
}

// CardFor turns a series and its reading progress into one card. Progress is
// clamped to 0..100; a finished chapter is always 100%. A downloaded series
// gets the only badge the library needs: OFFLINE.
func CardFor(series domain.Series, chapters int, progress domain.Progress) Card {
	if chapters < 0 {
		chapters = 0
	}
	title := strings.TrimSpace(series.Title)
	if title == "" {
		title = "Untitled"
	}

	percent := 0
	switch {
	case progress.Finished:
		percent = 100
	case progress.Total > 0:
		percent = progress.Page * 100 / progress.Total
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	word := "chapters"
	if chapters == 1 {
		word = "chapter"
	}

	badge := ""
	if series.Downloaded > 0 {
		badge = "OFFLINE"
	}

	return Card{
		Title:    title,
		Subtitle: fmt.Sprintf("%d %s · %d%%", chapters, word, percent),
		Badge:    badge,
		Progress: percent,
	}
}

// ProgressLabel is the compact percentage shown at the end of a card.
func (c Card) ProgressLabel() string {
	return fmt.Sprintf("%d%%", clampPercent(c.Progress))
}

// Lines is the terminal rendering used by the reference app and its tests.
// It has no ANSI color; the Fyne layer applies the Theme separately.
func (c Card) Lines() []string {
	title := strings.TrimSpace(c.Title)
	if title == "" {
		title = "Untitled"
	}
	subtitle := strings.TrimSpace(c.Subtitle)
	if subtitle == "" {
		subtitle = c.ProgressLabel()
	}

	percent := clampPercent(c.Progress)
	filled := (percent*10 + 50) / 100
	bar := "[" + strings.Repeat("#", filled) + strings.Repeat("-", 10-filled) + "]"

	lines := []string{title, subtitle, bar}
	badge := strings.TrimSpace(c.Badge)
	if badge != "" {
		lines = append(lines, badge)
	}
	return lines
}

func clampPercent(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}
