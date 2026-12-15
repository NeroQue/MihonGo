# 97. Command palette

**Time:** 75 min
**Builds on:** [Lesson 96 ,  Keyboard map and help](96-keyboard-map.md). You need: action IDs, the reader key handler and a place to show a searchable list.

A command palette is a list of things the app can do, filtered by what the reader types. It is not a second menu. Each command has one ID, one title, optional keywords and an enabled rule. The palette shows a disabled command with a reason instead of hiding it. Hiding it makes the reader think the feature is missing.

A router is the value that owns the current screen. In `course/app`, `internal/ui/router.go` holds a stack of routes and the `Go`, `Replace` and `Back` operations. The palette does not keep a second route stack. It asks the router to open a palette route and asks it to go back when the palette closes. The action IDs come from `internal/reader/input.go`, so a palette command and a key press run the same action.

The matching rule must be easy to explain. This lesson gives a title prefix the best score, a keyword match the next score and a title substring the lowest score. Ties are sorted by title. The result is stable, so the same query always shows the same order.


## What you build


![97-command-palette](../images/97-command-palette.png)

The app has more actions than the reader can remember. A **command palette** is one searchable list of everything the app can do, opened from one key.

A command has an ID, a title, optional keywords, an enabled rule and a reason. A disabled command stays in the list with its reason. Hiding it makes the reader think the feature does not exist, and they go looking for a setting instead.

The app files are `internal/ui/settings.go` for the table and `internal/ui/router.go` for the screen that shows it. The lab filters three commands with one query and prints the matches in score order.


## Type this

Two small types carry this lesson. `Command` is one row of the palette: an ID, a title, optional keywords, an enabled flag and a reason. `Match` is a command plus the score it earned against the query.

`matches` scores one command against one query and returns the score with a boolean. `search` collects the matches, sorts them by score and then by title, and returns a new slice.

Without a score, the order follows the table as it happens to sit, so adding one command moves the rows the reader learned. The same word then opens a different list. Without the boolean, a zero score and a miss look the same, and `search` appends a command that did not match. The reader then picks a row that fails when pressed.

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Command struct {
	ID       string
	Title    string
	Keywords []string
	Enabled  bool
	Reason   string
}

type Match struct {
	Command Command
	Score   int
}

func matches(c Command, query string) (int, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 1, true
	}
	title := strings.ToLower(c.Title)
	if strings.HasPrefix(title, q) {
		return 3, true
	}
	for _, word := range c.Keywords {
		if strings.EqualFold(word, q) {
			return 2, true
		}
	}
	if strings.Contains(title, q) {
		return 1, true
	}
	for _, word := range c.Keywords {
		if strings.Contains(strings.ToLower(word), q) {
			return 1, true
		}
	}
	return 0, false
}

func search(commands []Command, query string) []Match {
	var out []Match
	for _, c := range commands {
		if score, ok := matches(c, query); ok {
			out = append(out, Match{Command: c, Score: score})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Command.Title < out[j].Command.Title
	})
	return out
}

func printMatches(label, query string, commands []Command) {
	fmt.Println(label)
	for _, m := range search(commands, query) {
		state := "ready"
		if !m.Command.Enabled {
			state = "disabled: " + m.Command.Reason
		}
		fmt.Printf("%s | %s | %s\n", m.Command.ID, m.Command.Title, state)
	}
}

func main() {
	commands := []Command{
		{ID: "settings", Title: "Open settings", Keywords: []string{"preferences", "config"}, Enabled: true},
		{ID: "theme", Title: "Toggle theme", Keywords: []string{"dark", "light"}, Enabled: true},
		{ID: "download-all", Title: "Download all", Keywords: []string{"queue", "offline"}, Enabled: false, Reason: "select a series"},
	}
	printMatches("query: set", "set", commands)
	printMatches("query: down", "down", commands)
}
```

The `Enabled` flag and the `Reason` are separate fields. A command can be enabled and still have a stale reason string; treat the reason as required only when the command is disabled. The view should show the reason, not a generic "not available".


## Run this


```bash
go run main.go
```


## See this


```text
query: set
settings | Open settings | ready
query: down
download-all | Download all | disabled: select a series
```


## How it works


### Step 1: the score says why a row matched

A title prefix scores 3, an exact keyword 2, and any other contains 1. A command that cannot run here still appears, greyed, with its reason: a row that vanishes looks like a missing feature. `search` sorts by score and then by title, so `down` puts `Download chapter` above `Mark as downloaded`.

A flat list ordered by insertion makes the best match land wherever the table happens to place it. The reader cannot tell why one row came first, and stops trusting the order. Sorting by title alone puts `Archive` above `Download` for the query `down`, which is worse than no order at all.

### Step 2: an empty query shows everything

`if q == "" { return 1, true }` keeps the whole list visible when the palette opens. A palette that opens empty looks broken, and the reader has to remember a word before they can find anything.

The score of 1 is not a special case for sorting, because every row has it and the title tiebreak decides the order. If you returned 0 instead, an empty query would rank below a real match and the first row would change after one keystroke.

### Step 3: keywords are the words people type

`Keywords` holds the words a reader uses, not the words in the title. `dark` finds the theme command even when the title says `Appearance`. The title is for reading, the keywords are for searching.

A keyword match scores 2, above a title substring, because the reader typed the word the app promised. Without keywords, a command whose title does not share a single letter with the reader's word is invisible, and they conclude the feature is missing.

### Step 4: the disabled reason is part of the command

`Enabled` and `Reason` travel together. `No chapter selected` explains why Download is greyed out, and the reader learns the order of operations from the palette itself.

A hidden disabled command is worse than a listed one. The reader searches for `download`, gets nothing, and cannot tell whether the feature is missing or the query is wrong. Listing it with a reason turns a dead end into a next step.

### Step 5: one table, three readers

The palette, the menu and the keyboard map all read the command table. A second list of `Command` values for the menu drifts the first time a command is renamed, and one of the three then runs an ID that no handler knows, so the command fails with no message.

Keep the table in one file and pass it to each reader. When a command gains a keyword, every surface picks it up in the same build.


## Your turn

Build the palette from the outside in. Keep the command list in one place. A **command table** is one slice of `Command` values. The palette filters that slice; it does not keep a second list for the menu or for the keyboard.

1. In `internal/ui/settings.go`, define `Command` with ID, title, keywords, an enabled function and a disabled reason. The enabled function takes the current screen state, so the palette does not copy the state. **Check:** a test with an empty state disables "Download all" with a non-empty reason, and a state with one selected series enables it.
2. Add a command table that includes Settings, Theme, Search, Download all, Clear cache and Help. Give every command a unique ID and at least one keyword. **Check:** a test proves every ID is unique and every disabled command has a reason.
3. Implement `Matches(query)` with the three scores from the lab. Treat an empty query as a score of 1 and return all commands in title order. **Check:** `set` returns Settings first, and an empty query returns all commands alphabetically.
4. In `internal/ui/router.go`, add a `palette` route and `OpenPalette` and `ClosePalette` methods. Route changes use the existing stack; do not keep a second boolean in a global. The view sends key input to these methods. **Check:** opening adds one route, closing returns to the same screen, and a normal `Go` while the palette is open closes it first.
5. In `internal/ui/router.go`, add a `RunCommand` method for the selected command. On Enter, it runs the command once. A disabled command does nothing and keeps the palette route open with its reason visible. **Check:** a fake command records one call when enabled, zero calls when disabled.
6. In `internal/ui/router.go`, map each command to an action ID from `internal/reader/input.go`. The palette and the key handler call the same action function; do not add a second switch. **Check:** a test runs the Settings command from both paths and records the same handler call.
7. In `internal/ui/library.go`, move the current-screen state needed by the enabled checks into one method. The palette calls that method; it does not inspect widgets directly. **Check:** changing the selected series changes the Download all row after a repaint.
8. Run `go test ./...`, `go test -race ./internal/ui ./internal/reader`, and drive the palette through the router. **Check:** both test commands exit 0, a test opens the palette route and changes the selected index, and Enter runs only the highlighted command.


## Check your work

- [ ] One command table feeds the palette and the keyboard actions.
- [ ] Matching is case-insensitive and has a stable order.
- [ ] Disabled commands show a specific reason.
- [ ] Escape closes the palette and returns focus to the previous screen.
- [ ] Enter cannot run a disabled command.
- [ ] No test opens a real window or contacts the network.


## If it fails

- **Typing `set` shows Theme first:** the score is being applied after the sort, or the sort compares the wrong field. Sort by score descending, then title ascending. - **A disabled row disappears:** the search filter checks `Enabled` before building results. Filter by text only; apply enabled state when the command runs.

- **Enter runs two commands:** the key handler is registered twice, or the palette calls the action and the underlying button also fires. Register one Enter handler and stop the event from reaching the screen. - **The palette stays open after a screen change:** the palette has its own route flag outside the router.

Close it from the router change path, and keep one route stack. - **The reason says "unavailable" instead of why:** the enabled function returns only a bool. Return a bool and a reason, or keep a separate reason method that the disabled check must fill. - **A command works from the palette but not from its key:** the two paths use different action IDs.

Use one registry; the palette is only another caller.


## Next

[Lesson 98 ,  Download pause and retry](98-download-pause-retry.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
