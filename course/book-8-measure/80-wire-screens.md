# 80. Wire the screens

**Time:** 75 min
**Builds on:** [Lesson 72 ,  The repository index](../book-7-extend/72-repository-index.md), [Lesson 75 ,  A design pass](../book-7-extend/75-design-pass.md), [Lesson 78 ,  The statistics screen](78-statistics-screen.md) and [Lesson 79 ,  Source health](79-source-health.md). You need: the manager, the theme, the cards and the health report.

The models only matter when the screens use them. The settings screen must call the real manager. The library screen must build cards from the real store and the selected theme.

Do not keep a second copy of the installed list or the theme name. Read them from the manager and `ThemeByName`.


## What you build


![80-wire-screens](../images/80-wire-screens.png)

The models are finished: the manager installs extensions, the theme names its tokens, the card builds its lines, and the health check reports on sources. None of them is on a screen.

Wiring is the one lesson where a model and a widget meet. The rule stays the same: the screen holds the model, the setter changes one field, and a save happens once when the reader asks for it. A widget never owns state.

The lab builds a small `Screen` with a manager [interface](../reference/glossary.md#interface), an engine address, a store URL, a theme and cards, then prints one line that shows them. The app file is `internal/ui/settings.go`.


## Type this

The program wires the models into one screen and prints the line that shows them. `Screen` holds a `Manager` interface, an engine address, a store URL, a theme name and a list of `Card`. `Install` asks the manager for one extension. `View` renders the screen as one string.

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
	EngineURL string
	StoreURL  string
	Theme     string
	Manager   Manager
	Cards     []Card
}

func (s *Screen) Install(id string) error {
	if s.EngineURL == "" {
		return fmt.Errorf("set an engine address first")
	}
	return s.Manager.Install(id)
}

func (s *Screen) View() string {
	return fmt.Sprintf("engine=%s store=%s theme=%s sources=%d cards=%d", s.EngineURL, s.StoreURL, s.Theme, len(s.Manager.Installed()), len(s.Cards))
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
		EngineURL: "http://127.0.0.1:4567",
		StoreURL:  "https://repo.test/index.min.json",
		Theme:     "dark",
		Manager:   &memoryManager{},
		Cards:     []Card{{Title: "Blue Hour", Subtitle: "1 chapter · 50%"}},
	}
	if err := screen.Install("eu.kanade.tachiyomi.extension.all.mangadex"); err != nil {
		fmt.Println("install:", err)
		return
	}
	fmt.Println(screen.View())
}
```

The screen owns the engine address, the store URL and the theme name. It does not own the installed list. That list comes from the manager. A **manager** is the object that talks to the engine: it adds the store, installs one package and lists what the engine reports. If you install a package twice, the engine decides whether that is an update or no change.


## Run this


```bash
go run main.go
```


## See this


```text
engine=http://127.0.0.1:4567 store=https://repo.test/index.min.json theme=dark sources=1 cards=1
```


## How it works


### Step 1: the screen holds an interface, not a struct

`Manager` is the three methods the screen calls. A test passes `memoryManager` and the screen can install and remove without a network or a disk. If `Screen` held the concrete manager type instead, no test could run without a real engine, and the wiring would only be checked by eye in a window. Step Step 1: the screen holds an interface, not a struct

### Step 2: a setter changes one field

`SetRepository` and `SetTheme` each write one field and nothing else. They do not save. The reader presses Apply, and the settings draft from Lesson 53 writes the whole config once. A setter that saved would write the file on every keystroke, which is slow and leaves half-typed values on disk, so Apply no longer means anything. Step Step 2: a setter changes one field

### Step 3: the guard says what is missing

`Install` returns `set an engine address first` when the address is empty. A nil pointer or a silent no-op leaves the button doing nothing, and the reader clicks it again and again. The message names the field to fill, so the next action is obvious. A guard is cheaper than a disabled button, because it also covers a URL cleared after the button was built.

### Step 4: `View` is a test surface

`View()` joins four things into one line: where sources come from, which theme is active, how many sources are installed and how many cards the library holds. It is not the window and it draws nothing. It is the smallest string that proves the wiring, because every field the screen owns appears in it. When a field goes missing after a refactor, this line changes and the test fails before anyone opens the app.

### Step 5: one layer per task

Each task wires one layer, then runs one build or test. Wiring three layers at once and then debugging a blank window is the slow path, because the blank screen does not say which layer broke. The check after each task is the only signal you get. `Remove` follows the same shape as `Install`: guard, call, refresh, print. Step Step 5: one layer per task

### Step 6: one path for install and remove

`Install` and `Remove` each check their input, call the manager, then refresh the count. Written as two different shapes, one of them forgets the refresh, and the screen shows an old number while the state behind it is correct. The lab calls both once, so the printed count proves the refresh ran after each call. Step Step 6: one path for install and remove
## Your turn

Wire one layer at a time. Run the named test after each layer.

1. `internal/ui/settings.go`: keep `Current` and `Draft`. Add fields for the manager interface, engine address, store URL, theme and the `engine.Probe`. **Check:** `cd course/app && go build ./internal/ui` passes, and a zero `SettingsScreen` does not panic when read.
2. Add `SetEngine`, `SetRepository` and `SetTheme`. Each setter changes one field and does not save the whole config by itself. **Check:** a test sets each value and reads back only that value.
3. Add `InstallExtension` and `InstalledExtensions`, and call the manager for both. The manager adds the store before the install, and the engine owns the installed list. **Check:** a fake manager sees one install call and returns the new list.
4. Add `RemoveExtension`. If the engine returns an error, the screen keeps the last list, so the rows still match what the user saw. **Check:** a failed remove returns the error and still lists one source.
5. `Sources` must list the engine's sources even when a probe fails. When the engine is unreachable, return no rows and let the engine row carry the error. **Check:** a one-source engine still returns one row.
6. `internal/ui/library.go`: add a `Theme` and a `Cards` method. Set the theme through `SetTheme`. `Cards` reads chapters and progress from the store; it does not read a second list. If a read fails, keep the error in `CardErr`; `CardErr` is the saved read error, not a second card list. Do not show `0 chapters` as if it were real data. **Check:** a dark theme and one stored series produce one dark-theme card; a broken chapter read sets `CardErr`.
7. `internal/ui/health.go`: make `HealthScreen.Rows` call `SourceHealth.Row`. **Check:** the output contains the checked time.
8. `cmd/yomu/main.go`: start a fake engine, install from the fixture store, search, read one chapter, log three reading events, save, reload, print the stats summary, run the probe with a fixed clock, render the first card and print the first source row. **Check:** the demo prints `stats: 6 pages`, `health: 2 rows, 0 failed` and the checked source row.
9. Test the settings path through the real manager and a fake engine. Add the store, install, check the source list, remove, then list again. Do not use a live engine. **Check:** the list after install has one row; the list after remove has none.
10. Run `cd course/app && go test ./...` and `cd course/app && go test -race ./...`. Then run the demo with `cd course/app && go run ./cmd/yomu` and compare every line with `demo.txt`. That folder is the reference copy; run the same two test commands in your app as well. **Check:** both test commands exit 0 in both trees and the diff is empty.
11. Do not run a network probe on the UI [goroutine](../reference/glossary.md#goroutine). Call `InstallExtension`, `RemoveExtension` or `Sources` from a separate goroutine; when the call returns, send the rows back to the UI with `fyne.Do` if you built a Fyne window. The reference app has no window, so test the model call in a goroutine with a slow fake engine. **Check:** the caller does not block while the fake probe runs, and the rows arrive after it returns.


## Check your work

- [ ] The settings screen has one source of truth: the manager.
- [ ] The library cards use the selected theme and the saved chapters.
- [ ] The source row shows the name, version, state and checked time.
- [ ] A failed probe stays visible.
- [ ] The demo is deterministic; two runs print the same output.
- [ ] No test contacts a real network.


## If it fails

- **The source list is empty:** check that `Installed()` asks the engine, not a local slice in the screen.
- **Every card says 0 chapters:** the library store has no chapters, or the card read returns an error you hid.
- **The checked time changes:** pass a fixed `Now` to every checker in the demo and the test.
- **The card theme is light after choosing dark:** call `SetTheme` before `Load`, or make `Load` keep the chosen theme.
- **The demo test fails on one line:** print the output, find the first different line, and fix that layer before changing the expected file.


## Next

[Lesson 81 ,  Series metadata](../book-9-better/81-series-metadata.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
