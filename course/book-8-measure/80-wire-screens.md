# 80. Wire the screens

**Time:** 75 min
**Builds on:** [Lesson 72 — The repository index](../book-7-extend/72-repository-index.md), [Lesson 75 — A design pass](../book-7-extend/75-design-pass.md), [Lesson 78 — The statistics screen](78-statistics-screen.md) and [Lesson 79 — Source health](79-source-health.md). You need: the manager, the theme, the cards and the health report.

The models only matter when the screens use them. The settings screen must call the real manager. The library screen must build cards from the real store and the selected theme.

Do not keep a second copy of the installed list or the theme name. Read them from the manager and `ThemeByName`.

## What you build

The models are finished: the manager installs extensions, the theme names its tokens, the card builds its lines, and the health check reports on sources. None of them is on a screen.

Wiring is the one lesson where a model and a widget meet. The rule stays the same: the screen holds the model, the setter changes one field, and a save happens once when the reader asks for it. A widget never owns state.

The lab builds a small `Screen` with a manager interface, a repository URL, a theme and cards, then prints one line that shows all four. The app file is `internal/ui/settings.go`.

## Type this

The program wires four finished models into one screen and prints the line that shows all four. `Screen` holds a `Manager` interface, a repository URL, a theme name and a list of `Card`. `Install` asks the manager for one source. `View` renders the screen as one string.

This is the only lesson where a model and a widget meet, and the rule does not change. The screen owns the state and a method changes one field. The widget never owns state.

Read `Install` first, then `View`. `View` names what is missing when a field is empty, so a blank screen says why. That method is also the test surface: the lab checks it without a window. Lesson 78 built the stats screen the same way.

`Screen` owns the `Manager` it talks to, the URL sources come from, the theme name and the card list. `Manager` is the small interface the screen calls: `Installed`, `Install` and `Remove`. `memoryManager` is the test double that answers those three calls without a network. `View` returns one line, and that line is what the lab prints.

```go
package main

import "fmt"

type Manager interface {
	Installed() []string
	Install(id string) error
	Remove(id string) error
}

type Card struct {
	Title    string
	Subtitle string
}

type Screen struct {
	RepoURL string
	Theme   string
	Manager Manager
	Cards   []Card
}

func (s *Screen) Install(id string) error {
	if s.RepoURL == "" {
		return fmt.Errorf("set a repository URL first")
	}
	return s.Manager.Install(id)
}

func (s *Screen) View() string {
	return fmt.Sprintf("repo=%s theme=%s sources=%d cards=%d", s.RepoURL, s.Theme, len(s.Manager.Installed()), len(s.Cards))
}

type memoryManager struct {
	installed []string
}

func (m *memoryManager) Installed() []string { return m.installed }
func (m *memoryManager) Install(id string) error {
	m.installed = append(m.installed, id)
	return nil
}
func (m *memoryManager) Remove(id string) error {
	m.installed = nil
	return nil
}

func main() {
	screen := &Screen{
		RepoURL: "https://repo.test/index.json",
		Theme:   "dark",
		Manager: &memoryManager{},
		Cards:   []Card{{Title: "Blue Hour", Subtitle: "1 chapter · 50%"}},
	}
	if err := screen.Install("example"); err != nil {
		fmt.Println("install:", err)
		return
	}
	fmt.Println(screen.View())
}
```

The screen owns the repository URL and the theme name. It does not own the installed list. That list comes from the manager. A **manager** is the object that owns the installed manifests, the registry and the save path. If you add a source twice, the manager decides whether that is an update or an error.

## Run this

```bash
go run main.go
```

## See this

```text
repo=https://repo.test/index.json theme=dark sources=1 cards=1
```

## How it works

### Step 1: the screen holds an interface, not a struct

`Manager` is the three methods the screen calls. A test passes `memoryManager` and the screen can install and remove without a network or a disk. If `Screen` held the concrete manager type instead, no test could run without a real repository, and the wiring would only be checked by eye in a window.

### Step 2: a setter changes one field

`SetRepository` and `SetTheme` each write one field and nothing else. They do not save. The reader presses Apply, and the settings draft from Lesson 53 writes the whole config once. A setter that saved would write the file on every keystroke, which is slow and leaves half-typed values on disk, so Apply no longer means anything.

### Step 3: the guard says what is missing

`Install` returns `set a repository URL first` when the URL is empty. A nil pointer or a silent no-op leaves the button doing nothing, and the reader clicks it again and again. The message names the field to fill, so the next action is obvious. A guard is cheaper than a disabled button, because it also covers a URL cleared after the button was built.

### Step 4: `View` is a test surface

`View()` joins four things into one line: where sources come from, which theme is active, how many sources are installed and how many cards the library holds. It is not the window and it draws nothing. It is the smallest string that proves the wiring, because every field the screen owns appears in it. When a field goes missing after a refactor, this line changes and the test fails before anyone opens the app.

### Step 5: one layer per task

Each task wires one layer, then runs one build or test. Wiring three layers at once and then debugging a blank window is the slow path, because the blank screen does not say which layer broke. The check after each task is the only signal you get. `Remove` follows the same shape as `Install`: guard, call, refresh, print.

### Step 6: one path for install and remove

`Install` and `Remove` each check their input, call the manager, then refresh the count. Written as two different shapes, one of them forgets the refresh, and the screen shows an old number while the state behind it is correct. The lab calls both once, so the printed count proves the refresh ran after each call.

## Your turn

Wire one layer at a time. Run the named test after each layer.

1. `internal/ui/settings.go`: keep `Current` and `Draft`. Add fields for the manager interface, repository URL, theme and `HealthChecker`. **Check:** `go build ./internal/ui` passes, and a zero `SettingsScreen` does not panic when read.
2. Add `SetRepository` and `SetTheme`. Each setter changes one field and does not save the whole config by itself. **Check:** a test sets each value and reads back only that value.
3. Add `InstallExtension` and `InstalledExtensions`, and call the manager for both. The manager owns the lock and saves the store before the registry changes. **Check:** a fake manager sees one install call and returns the new list.
4. Add `RemoveExtension`. If the manager returns a save error, the manifest must stay in memory so the list still matches the registry. **Check:** a failed remove returns the error and still lists one source.
5. `Sources` must list installed manifests even when a probe fails. When no fetcher is configured, list them as `not checked`. **Check:** a failed fake source still returns one row.
6. `internal/ui/library.go`: add a `Theme` and a `Cards` method. Set the theme through `SetTheme`. `Cards` reads chapters and progress from the store; it does not read a second list. If a read fails, keep the error in `CardErr`; `CardErr` is the saved read error, not a second card list. Do not show `0 chapters` as if it were real data. **Check:** a dark theme and one stored series produce one dark-theme card; a broken chapter read sets `CardErr`.
7. `internal/ui/health.go`: make `HealthScreen.Rows` call `SourceHealth.Row`. **Check:** the output contains the checked time.
8. `cmd/yomu/main.go`: install from the fixture repository, search, log three reading events, save, reload, print the stats summary, run health with a fixed clock, render the first card and print the first source row. **Check:** the demo prints `stats: 6 pages`, `health: 1 probe, 0 failed` and the checked source row.
9. Test the settings path through the real manager and a real store. Install, check the registry, reload the store, remove, then reload again. Do not use a live repository. **Check:** the reload after install has one manifest; the reload after remove has none.
10. Run `go test ./...` and `go test -race ./...`. Then run the demo and compare every line with `demo.txt`. **Check:** both test commands exit 0 and the diff is empty.
11. Do not run a network probe on the UI goroutine. Call `InstallExtension`, `RemoveExtension` or `Sources` from a separate goroutine; when the call returns, send the rows back to the UI with `fyne.Do` if you built a Fyne window. The reference app has no window, so test the model call in a goroutine with a slow fake fetcher. **Check:** the caller does not block while the fake probe runs, and the rows arrive after it returns.

## Check your work

- [ ] The settings screen has one source of truth: the manager.
- [ ] The library cards use the selected theme and the saved chapters.
- [ ] The source row shows the name, version, state and checked time.
- [ ] A failed probe stays visible.
- [ ] The demo is deterministic; two runs print the same output.
- [ ] No test contacts a real network.

## If it fails

- **The source list is empty:** check that `Installed()` returns the store list, not a local slice in the screen.
- **Every card says 0 chapters:** the repository does not implement the card read methods, or the store has no chapters.
- **The checked time changes:** pass a fixed `Now` to every checker in the demo and the test.
- **The card theme is light after choosing dark:** call `SetTheme` before `Load`, or make `Load` keep the chosen theme.
- **The demo test fails on one line:** print the output, find the first different line, and fix that layer before changing the expected file.

## Next

[Lesson 81 — Series metadata](../book-9-better/81-series-metadata.md)
