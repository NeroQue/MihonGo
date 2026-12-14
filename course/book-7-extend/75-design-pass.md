# 75. A design pass

**Time:** 60 min
**Builds on:** [Lesson 36 — The first library rows](../book-3-core/36-first-library-rows.md), [Lesson 49 — The library screen](../book-5-product/49-library-screen.md) and [Lesson 53 — Settings and themes](../book-5-product/53-settings-draft.md). You need: the library rows, the grid and the theme setting.

The app works. Now make it calm. A reader is a quiet room: paper background, ink text, one accent, one badge.

![The library at rest: a paper background, a white sidebar, three cover cards and one teal accent](library-mockup.svg)

That is the target, not a screenshot. Your covers and titles will differ. The spacing, the palette and the single accent should not.

This is a small design system, not a new screen. You pick the tokens once and every card uses them. A **token** is a named design value, such as `Ink` or `Gap`; the view reads the name, not a hard-coded hex string in every widget.

## Type this

```go
package main

import (
	"fmt"
	"strings"
)

type Theme struct {
	Name       string
	Background string
	Surface    string
	Ink        string
	Muted      string
	Accent     string
	Radius     int
	Gap        int
}

func Light() Theme {
	return Theme{
		Name:       "light",
		Background: "#F7F3EA",
		Surface:    "#FFFFFF",
		Ink:        "#1E1B16",
		Muted:      "#6F6A61",
		Accent:     "#2F6F62",
		Radius:     12,
		Gap:        16,
	}
}

func Dark() Theme {
	return Theme{
		Name:       "dark",
		Background: "#14120F",
		Surface:    "#1E1B17",
		Ink:        "#F4EFE6",
		Muted:      "#A8A094",
		Accent:     "#7BC4B2",
		Radius:     12,
		Gap:        16,
	}
}

type Card struct {
	Title    string
	Subtitle string
	Badge    string
	Progress int
}

func (c Card) Lines() []string {
	percent := c.Progress
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	filled := (percent*10 + 50) / 100
	bar := "[" + strings.Repeat("#", filled) + strings.Repeat("-", 10-filled) + "]"
	lines := []string{c.Title, c.Subtitle, bar}
	if c.Badge != "" {
		lines = append(lines, c.Badge)
	}
	return lines
}

func main() {
	for _, theme := range []Theme{Light(), Dark()} {
		fmt.Printf("%s: %s %s %s\n", theme.Name, theme.Background, theme.Surface, theme.Accent)
	}
	card := Card{
		Title:    "Blue Hour",
		Subtitle: "2 chapters · 50%",
		Badge:    "OFFLINE",
		Progress: 50,
	}
	for _, line := range card.Lines() {
		fmt.Println(line)
	}
}
```

`#F7F3EA` is warm paper, not white. `#2F6F62` is the one accent: selection, progress and the focus ring. `Radius` and `Gap` are numbers, so the grid can use the same spacing everywhere.

The badge is the only decoration. A card with a badge and a coloured border and a shadow is noise.

## Run this

```bash
go run main.go
```

## See this

```text
light: #F7F3EA #FFFFFF #2F6F62
dark: #14120F #1E1B17 #7BC4B2
Blue Hour
2 chapters · 50%
[#####-----]
OFFLINE
```

## Your turn

Make the model first, then look at the window.

1. Add `internal/ui/theme.go` and `internal/ui/card.go`. **Check:** light and dark themes carry every token, and an unknown name falls back to light.
2. Convert the hex strings to `color.NRGBA` in the Fyne view. Apply the background, surface and ink tokens. **Check:** the window changes with the theme, not only one button.
3. Do the library pass: one title size, one metadata size, at most two metadata lines, one progress indicator, and `OFFLINE` only for files on disk. **Check:** no card shows more than two metadata lines, and only a card whose chapter is on disk shows `OFFLINE`.
4. Screenshot both themes and check the focus ring with the keyboard. **Check:** focus is visible without colour alone.
5. Write the colour and radius choices in `docs/DESIGN-NOTES.md`. **Check:** the note explains why, not only which hex value.

## Check your work

- [ ] Light and dark use the same token names.
- [ ] One accent marks selection and progress.
- [ ] The `OFFLINE` badge appears only for local pages.
- [ ] Keyboard focus is visible in both themes.

## If it fails

- **The window still looks like the default theme:** the app is not calling `Settings().SetTheme`.
- **Text disappears in dark mode:** the ink token is still the light value.
- **A card shows a bar and a percentage:** remove one; keep the clearer one.
- **The `OFFLINE` badge lies:** check the chapter path on disk, not the series title.
