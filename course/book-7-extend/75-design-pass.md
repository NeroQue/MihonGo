# 75. A design pass

**Time:** 60 min
**Builds on:** [Lesson 36 ,  The first library rows](../book-3-core/36-first-library-rows.md), [Lesson 49 ,  The library screen](../book-5-product/49-library-screen.md) and [Lesson 53 ,  Settings and themes](../book-5-product/53-settings-draft.md). You need: the library rows, the grid and the theme setting.

The app works. Now make it calm. A reader is a quiet room: paper background, ink text, one accent, one badge.

![The library at rest: a paper background, a white sidebar, three cover cards and one teal accent](library-mockup.svg)

That is the target, not a screenshot. Your covers and titles will differ. The spacing, the palette and the single accent should not.

This is a small design system, not a new screen. You pick the tokens once and every card uses them. A **token** is a named design value, such as `Ink` or `Gap`; the view reads the name, not a hard-coded hex string in every widget.

## What you build

![75-design-pass](../images/75-design-pass.png)

Every screen works and the app looks like a prototype. A design pass is not a rewrite of the layout. It is a small set of decisions applied in one place: a background, a surface, one ink colour, one muted colour, one accent, one radius and one gap.

The reason to do it at the end is that the theme needs every screen to exist. The reason to do it in one file is that a colour written in five screens drifts. `Theme` holds the values, `Light` and `Dark` return two sets, and the Fyne view converts hex strings once.

The card is the second half. A card shows a title, one line of metadata, one badge and one progress bar. Two lines of metadata is the limit. The app files are `internal/ui/theme.go` and `internal/ui/card.go`.

## Type this

The program prints the two palettes and one card. `Light` and `Dark` return a `Theme` with the same field names, so every screen asks for the same names and gets the right colour. `Card.Lines` turns one series into the lines a card shows.

A token is a named value. The view asks for `Ink` or `Accent`, so one change here reaches every screen. Lesson 49 built the library screen and Lesson 53 built the theme setting. This program gives both a single source of colour.

The card is the second half. It shows one title, one line of metadata, one badge and one progress bar. The bar is text in the model, `[#####-----]`, so its width is data the reader can test without opening a window.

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

## How it works

### Step 1: a token is a name for a decision

`Background`, `Surface`, `Ink`, `Muted` and `Accent` are **tokens**: names a screen asks for instead of hex values. A redesign changes five strings, not fifty call sites. A screen that hard-codes `color.NRGBA{...}` cannot follow the theme, and the dark version of that screen then shows light text on a light box. The token is the seam between the decision and the drawing.

### Step 2: light and dark are two values of one type

`Light()` and `Dark()` return the same struct with different strings, so every screen asks for the same names and gets the right value. The theme switch from Lesson 23 sets one value. An unknown name falls back to light, because a bad config should show a readable app, not a blank window. Without the fallback a typo in the settings file leaves the app unusable and the error invisible.

### Step 3: the progress bar is text in the model

`Card.Lines()` clamps the percent to `0..100`, rounds it to ten cells and builds `[###-------]`. The model holds no widget, so the bar can be tested without a window, and the view has one job: draw the string. A widget bar inside the model would need a display to test and would tie the data to Fyne; then the same model cannot feed the statistics screen.

### Step 4: the badge is a state, not a decoration

`OFFLINE` appears only when the chapter files are on disk. A badge shown for every card stops meaning anything, and the reader loses the one signal that says "this works without a network". The check reads the chapter path, not the series title, so a half-downloaded chapter does not claim to be available. A wrong badge costs the user a trip to a dead reader.

### Step 5: the focus ring is part of the theme

A reader who uses the keyboard must see where the next key press goes. The ring needs a colour that contrasts with both surfaces, which is why task 4 checks it in both themes. A focus ring that disappears on the dark background makes the app unusable without a mouse, and the user cannot report it as a bug because nothing looks broken. The ring is a value in `Theme`, next to `Ink` and `Accent`, so it follows a redesign like every other colour. `SetTheme` is the one call that applies it.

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

## Next

[Lesson 76 ,  Reading events](../book-8-measure/76-reading-events.md)
