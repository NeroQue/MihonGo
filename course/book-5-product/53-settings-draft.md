# 53. Settings drafts

**Time:** 45 min
**Builds on:** [Lesson 33 — Settings and paths](../book-3-core/33-settings-and-paths.md) and [Lesson 47 — The router](47-router.md). You need: `config.Config` and a screen route.

## Type this

The settings screen edits a copy. Nothing is saved until Apply.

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
