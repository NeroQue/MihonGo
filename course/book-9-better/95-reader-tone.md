# 95. Reader tone

**Time:** 45 min
**Builds on:** [Lesson 55 ,  Fit, spreads and webtoon](../book-5-product/55-reader-fit-and-spread.md), [Lesson 53 ,  Settings drafts](../book-5-product/53-settings-draft.md) and [Lesson 94 ,  Bounded reader prefetch](94-reader-prefetch.md). You need: the reader image layer, the settings draft pattern and a value that survives a restart.

Brightness and warmth are display settings, not image edits. If you change the pixels and save the file, the change follows the image into export, backup and the next device. If you draw a translucent layer over the page, the original image stays untouched. The layer is cheap and can be removed at any time.

Two values are enough for the first version. `Brightness` runs from 20 to 100. `Warmth` runs from 0 to 100. A low brightness adds a black layer with more alpha. Warmth lowers the green and blue parts of a warm overlay so the page looks less blue. Warmth also sets a small minimum alpha, up to 80, so it still has an effect at full brightness. At brightness 100 and warmth 0 the overlay is fully transparent, so the normal reader has no extra layer.

Clamping is part of the model, not only part of the slider. A config file can be edited by hand, restored from an old backup or written by a future version. The app must clamp every value when it loads and when it applies the value. It should then save the corrected value so the next launch starts in a valid state.

Never rewrite the page image. Draw the tone layer after the image and before the page counter. The layer must not capture clicks, keys or scroll events. A screenshot will include it, which is correct for the screen but not for an exported page.

## What you build

![95-reader-tone](../images/95-reader-tone.png)

A reader at night wants a dimmer page and a warmer colour, and neither should change the image file. **Tone** is a display setting: a translucent layer drawn over the page, with a brightness and a warmth value.

The values survive a restart, so they live in the config like the theme. The layer is computed from two numbers, so the model is a small struct and one method. Nothing in the model touches pixels on disk.

The app file is `internal/config/config.go`, beside the theme values from Lesson 53. The lab clamps an out-of-range tone and prints the overlay colour it produces.

## Type this

A tone is two numbers, so the model stays small: `Tone` holds `Brightness` and `Warmth`. `Clamp` brings a value back into range, brightness from 20 to 100 and warmth from 0 to 100. It works on a copy and returns that copy, so the caller decides what to keep. `Overlay` turns the two numbers into a colour and an alpha, which is how transparent the layer is.

The program clamps a tone of 10 and 150, and the result is 20 and 100. It then prints the overlay for that tone and for two more cases. A brightness of 100 gives alpha 0, so nothing is drawn over the page.

Without the clamp, a hand-edited config with brightness 0 turns every page black and the reader shows no error. The user blames the app, not the file.

```go
package main

import "fmt"

type Tone struct {
	Brightness int
	Warmth     int
}

func (t Tone) Clamp() Tone {
	if t.Brightness < 20 {
		t.Brightness = 20
	}
	if t.Brightness > 100 {
		t.Brightness = 100
	}
	if t.Warmth < 0 {
		t.Warmth = 0
	}
	if t.Warmth > 100 {
		t.Warmth = 100
	}
	return t
}

func (t Tone) Overlay() (r, g, b, a uint8) {
	dim := (100 - t.Brightness) * 255 / 100
	warm := t.Warmth * 80 / 100
	alpha := dim
	if warm > alpha {
		alpha = warm
	}
	green := uint8(255 - t.Warmth*40/100)
	blue := uint8(255 - t.Warmth*80/100)
	return 255, green, blue, uint8(alpha)
}

func main() {
	tone := Tone{Brightness: 5, Warmth: 140}.Clamp()
	fmt.Printf("clamped: brightness=%d warmth=%d\n", tone.Brightness, tone.Warmth)

	r, g, b, a := tone.Overlay()
	fmt.Printf("overlay: r=%d g=%d b=%d a=%d\n", r, g, b, a)

	_, _, _, clear := (Tone{Brightness: 100, Warmth: 0}).Overlay()
	fmt.Printf("default alpha: %d\n", clear)

	_, _, _, warm := (Tone{Brightness: 100, Warmth: 100}).Overlay()
	fmt.Printf("warm alpha: %d\n", warm)
}
```

The input brightness is below the floor, so it becomes 20. The input warmth is above the ceiling, so it becomes 100. The overlay has full red, 215 green and 175 blue. Its alpha is 204, which is about 80 percent of 255. The default tone has alpha 0 and adds no colour. At full brightness, warmth alone gives alpha 80; without that minimum, the warm preset would look exactly like the normal preset.

The exact colour is a design choice. The important contract is stable: one function turns stored values into one overlay colour, and every caller uses it.

The layer must be part of the reader, not part of the image cache. The cache stores the original page. The reader draws the page, then the tone layer, then the page counter and buttons. If you put the layer inside the cached image, a later brightness change would need a new cache entry and an export could pick up the old tint.

## Run this

```bash
go run main.go
```

## See this

```text
clamped: brightness=20 warmth=100
overlay: r=255 g=215 b=175 a=204
default alpha: 0
warm alpha: 80
```

## How it works

### Step 1: clamp at the boundary

`Brightness` stays in `20..100` and `Warmth` in `0..100`. A brightness of zero turns the page black, and a warmth of 140 is outside the range the overlay formula was designed for. The floor of 20 keeps the page readable at the dimmest setting.

The clamp belongs in the model, not in the slider. A config restored from an old backup never passes through a slider, so a slider-only clamp leaves brightness 5 in memory and the first page is black. Clamping on load and again on apply costs two comparisons.

### Step 2: dim comes from the distance to 100

`(100 - Brightness) * 255 / 100` gives the alpha of a black overlay. At brightness 100 the alpha is 0 and the page is untouched. At 20 the alpha is 204, which is dark and still readable.

The subtraction points the right way. `Brightness * 255 / 100` would make 100 fully black, so the brightest setting would hide the page. When the screen goes black at the top of the slider, check the order of that subtraction first.

### Step 3: warmth lowers blue more than green

`green := 255 - Warmth*40/100` and `blue := 255 - Warmth*80/100` keep red at 255. Removing blue makes an image look warmer without tinting it orange. Removing all three channels by the same amount would only darken the page, so the reader could not tell warmth from brightness.

Red stays at 255 on purpose. A lower red value makes skin tones grey, and a manga page loses the warm paper look that the setting is named after.

### Step 4: the larger of the two effects wins

`alpha = max(dim, warm)` uses one layer for both settings. Two layers double the compositing cost on every page and, worse, the page counter sits between them, so one value dims the text and the other does not. A reader who wants a warm night page gets one overlay, and the values stay independent.

Without the maximum, the two values would need two passes over the page and each pass would use a different opacity. Without the minimum warmth alpha of 80, the warm preset at full brightness returns alpha 0 and looks exactly like the normal preset. The user presses the preset and sees nothing happen.

### Step 5: one path from config to the layer

The slider writes the draft, Apply saves `Config`, and the reader reads `Config` when it builds a page. A second copy of `Tone` inside the reader drifts the first time a settings change is cancelled. The reader then shows the wrong brightness, and the page dims even though Cancel was pressed. A restart fixes the display and hides the cause, which makes the bug hard to find later. Keep one `Tone` value in `Config` and pass it down.

## Your turn

Wire the values through one path: config, model, reader layer. Do not let the slider and the reader each keep their own copy. This course app has models, not a Fyne window. `SeriesScreen` in `internal/ui/series.go` returns the values your window draws; the model never edits page pixels.

1. Add `ReaderBrightness` and `ReaderWarmth` to `internal/config/config.go`. Default to 100 and 0. Validate on load and repair an invalid value instead of returning an error. **Check:** a config with brightness 0 and warmth 999 loads as 20 and 100 and is saved in that form.

2. Put the clamp and overlay functions in the reader package. Keep the overlay arithmetic out of the Fyne widget. **Check:** a table test covers 0, 20, 100 and 101 for both values.

3. In `internal/ui/series.go`, add a `Tone` field to `SeriesScreen` and a method that returns the overlay colour from the model. A real window draws a filled rectangle from that value above the page and below the controls. The model must not edit the page bytes. **Check:** changing the tone returns a different colour, and the saved page bytes stay the same.

4. In `internal/ui/settings.go`, add draft brightness and warmth fields. A draft is a second copy of the settings; it does not save until the reader confirms. A real window binds the draft to two sliders. Apply a change to the current reader immediately, but save only when the user releases the control or closes settings. **Check:** moving a slider changes the screen value; pressing Cancel restores the saved values.

5. Add a reset action. It must restore 100 and 0 through the same save path, not by hiding the layer and leaving the old config. **Check:** after reset and restart, the overlay is back to alpha 0.

6. Keep the tone out of the image bytes, export and backup. The export function must copy the original page. **Check:** a page exported with brightness 20 is byte-identical to the same page exported at 100.

7. Use one overlay for paged, spread and webtoon modes. Do not recreate the image when the tone changes; refresh the layer only. **Check:** changing warmth does not reload the page from disk.

8. Add a preset action to `internal/reader/input.go` and bind it in `internal/config/config.go`: normal, dim and warm. The presets must clamp and save through the same config path. **Check:** each preset survives a restart, the warm preset has a non-zero alpha, and the status text names the active preset.

## Check your work

- [ ] An out-of-range stored value is clamped on load.
- [ ] The default tone adds no visible layer.
- [ ] The overlay sits above the page and below the controls.
- [ ] The overlay does not capture input.
- [ ] Changing tone does not rewrite or reload the image.
- [ ] Reset saves the default values.

## If it fails

- **The page stays dark after reset:** the layer is hidden but the old values remain in config. Set both values to the defaults and save.
- **The controls stop working:** the overlay is covering them or handling pointer events. Put it directly above the image and below the control container.
- **The image becomes permanently dim:** the code edits pixels or saves a filtered copy. Draw a layer and leave the source bytes alone.
- **A hand-edited config panics the reader:** the slider receives an out-of-range value. Clamp in the model before you build the widget.
- **The spread has a different colour from a single page:** each view builds its own overlay. Call one overlay function and pass the same values to both.
- **The page reloads on every slider move:** the handler rebuilds the image. Refresh only the layer and keep the loaded page.

## Next

[Lesson 96 ,  Keyboard map and help](96-keyboard-map.md)
