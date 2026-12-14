# 53. Settings drafts

**Time:** 45 min
**Builds on:** [Lesson 33 — Settings and paths](../book-3-core/33-settings-and-paths.md) and [Lesson 47 — The router](47-router.md). You need: `config.Config` and a screen route.

## What you build

Settings are the first screen where a wrong click has a cost. If every control writes to the config file as it changes, a reader who tries four themes writes four files, and a reader who closes the window after a mistake has already saved it.

So the screen keeps two copies. `current` is what the app runs with. `draft` is what the controls edit. Apply moves the draft into current and saves once. Cancel throws the draft away and copies current back.

The app file is `internal/ui/settings.go`, and the saved value is the `config.Config` from Lesson 33. The lab prints both copies at each step, so you can see the moment a draft diverges and the moment it is adopted.

## Type this

Read the two fields in `Settings`. `current` is the copy the app runs with, and `draft` is the copy the controls change. `New` starts them equal, so a screen with no edits would save exactly what it loaded. Each setter writes only `draft`. `main` writes `s.draft.PageSize` by hand, because no setter exists for that field yet.

`Apply` copies `draft` into `current`, and the caller saves `current` once. `Cancel` copies `current` back into `draft`. The four printed lines show the two copies drift apart, meet at Apply, and separate again before Cancel.

In the app, this is `internal/ui/settings.go`.

```go
package main

import "fmt"

type Config struct {
	Theme     string
	Direction string
	PageSize  int
}

type Settings struct {
	current Config
	draft   Config
}

func New(current Config) *Settings {
	return &Settings{current: current, draft: current}
}

func (s *Settings) SetTheme(theme string) {
	s.draft.Theme = theme
}

func (s *Settings) SetDirection(direction string) {
	s.draft.Direction = direction
}

func (s *Settings) Apply() {
	s.current = s.draft
}

func (s *Settings) Cancel() {
	s.draft = s.current
}

func main() {
	s := New(Config{Theme: "light", Direction: "ltr", PageSize: 100})
	fmt.Printf("current: %s %s %d\n", s.current.Theme, s.current.Direction, s.current.PageSize)

	s.SetTheme("dark")
	s.SetDirection("rtl")
	s.draft.PageSize = 120
	fmt.Printf("draft: %s %s %d\n", s.draft.Theme, s.draft.Direction, s.draft.PageSize)

	s.Apply()
	fmt.Printf("saved: %s %s %d\n", s.current.Theme, s.current.Direction, s.current.PageSize)

	s.SetTheme("sepia")
	s.Cancel()
	fmt.Printf("after cancel: %s %s %d\n", s.draft.Theme, s.draft.Direction, s.draft.PageSize)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
current: light ltr 100
draft: dark rtl 120
saved: dark rtl 120
after cancel: dark rtl 120
```

## How it works

### Step 1: two fields, one type

`Settings` holds two `Config` values. `Config` is a small struct of plain values, so a copy is cheap and complete. A pointer to the live config would make the draft and the app the same value, and Cancel would have nothing to restore.

### Step 2: `New` copies, it does not alias

`New` sets both fields to the same argument. Go copies structs on assignment, so the two fields are independent from that line on. This is the one place where a reader who came from a language with references must slow down.

### Step 3: setters touch the draft only

`SetTheme` and `SetDirection` write to `s.draft`. A setter that wrote to `current` would make Apply meaningless and save on every keystroke. Keeping the writes in one place means the rule "controls edit the draft" is visible in four short methods.

### Step 4: `Apply` is one assignment, then one save

`Apply` copies the draft into current. In the app it also validates the draft first and returns an error instead of copying a bad value. The order matters: validate, save, then copy. A save that fails must leave the screen on the draft so the reader can fix it.

### Step 5: `Cancel` restores the whole struct

`Cancel` assigns current back into draft. Field by field copies are the bug here: add a fourth setting and one forgotten line leaves a value from the cancelled edit. One assignment cannot forget a field.

### Step 6: the draft lives in the screen, not in the config file

The screen owns the draft and the app owns current. When the settings screen closes, the draft goes with it. A draft written to disk on close would be a save with no Apply, and the reader would find a setting they cancelled in effect after a restart. The screen builds the draft from current every time it opens, so a closed screen leaves nothing behind.

## Your turn

Keep the saved config and the draft separate. `Validate` checks the draft before it becomes Current; it does not save it.

1. Give the screen a `Current` config and a separate `Draft` copy. **Check:** changing a draft field does not change `Current`.
2. Add `Cancel`. It copies `Current` back into `Draft`. **Check:** change the theme, press Cancel, and the old theme returns.
3. Add `Apply`. Validate the draft, save it once, then copy it into `Current`. **Check:** the log shows one write for one Apply, not one write per control.
4. Close the screen without Apply after several changes. **Check:** reopen it and the saved values are still the old ones.

## Check your work

- [ ] Draft and Current are separate values.
- [ ] Cancel restores every draft field.
- [ ] Apply validates before it writes.
- [ ] One Apply makes one save call.

## If it fails

- **A closed screen still changes the saved config:** the draft points at the same value as Current. Copy it at open, not at close.
- **Every click writes the file:** save in `Apply` only. Do not save from each setter.
- **Cancel keeps one changed field:** copy the whole config, not only the theme.
- **Apply saves an invalid path:** call `Validate` before `Apply`, and keep the old Current value when it fails.

## Next

[Lesson 54 — Reader state and paging](54-reader-state.md)
