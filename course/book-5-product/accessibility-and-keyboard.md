# Accessibility and keyboard navigation

**Time:** 45 min

## What you build

Keyboard shortcuts for the reader and a focus order that makes sense.

## Why

A reader is used for hours. Mouse-only control tires the hand. Keyboard control is faster and helps users who cannot use a mouse.

## Rules

1. Every action has a keyboard shortcut.
2. Shortcuts are listed in a help dialog.
3. Focus moves in reading order.
4. The current focus is visible.

## Type this

```go
package main

import (
	"fmt"
)

type KeyMap struct {
	Next string
	Prev string
	Zoom string
}

func (k KeyMap) Print() {
	fmt.Printf("next=%s prev=%s zoom=%s\n", k.Next, k.Prev, k.Zoom)
}

func main() {
	k := KeyMap{Next: "Right", Prev: "Left", Zoom: "+"}
	k.Print()
}
```

## Run this

```
go run main.go
```

## See this

```
next=Right prev=Left zoom=+
```

## Your turn

1. Add `FullScreen` and `Close` shortcuts. **Check:** the help dialog lists them.
2. Store the key map in config. **Check:** a changed shortcut persists after restart.
3. Add a focus ring to the selected grid cell. **Check:** tab moves focus visibly.

## If it fails

- **Shortcut does nothing:** the key handler is not attached to the canvas. Use `canvas.SetOnTypedKey`.
- **Shortcut fires twice:** two handlers are registered. Register once in the screen constructor.
- **Focus skips a widget:** set `Focusable` on custom widgets.