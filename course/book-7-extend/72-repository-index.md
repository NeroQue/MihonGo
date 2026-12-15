# 72. The repository index

**Time:** 75 min
**Builds on:** [Lesson 71 ,  The extension manifest](71-extension-manifest.md). You need: the entry check and the real field names.

A Mihon repository is a Git branch that holds a list and a folder of APKs. The list is `index.min.json`: a bare array, one object per extension, with the same `pkg`, `apk`, `lang`, `code` fields that Lesson 71 checked. The keiyoushi repository publishes it at a raw GitHub address, and the app reads that address as text.

The engine installs from a repository, not from a URL you pass with each install. The app has to add the repository once, then ask for one package by name. Two failures follow from getting this wrong: an index parsed as an object gives no rows, and an install sent before the store is added fails with "extension not found", which reads like a broken package rather than a missing step. The lab decodes a real index into `Index`, filters it with `Installable`, and prints what the picker would show.

## What you build

![72-repository-index](../images/72-repository-index.png)

The settings screen needs three things from the repository: how many entries it holds, which of them are safe to show, and what to send when the user picks one.

`Index` is the decoded array of `Extension` rows, and `Installable` is the filter that drops a row without a package name, an APK name or a positive code. The app sends the rest through `internal/engine/queries.go`: `AddStore` registers the repository address, and `Install` sends `updateExtensions` with `patch: {install: true}`.

## Type this

The program holds a small index in a constant, decodes it, and prints three facts. `Extension` is one row with the fields the picker shows. `Index` is a named slice, so the filter can be a method on it. `Installable` returns a new slice and never changes the decoded one, because the settings screen shows both the total and the usable count.

The fixture has two good rows and one row with no APK. Two rows survive, and the second one shows that the filter does not care about language. `main` prints the total, the kept count and the first kept row. A repository with ten thousand rows goes through the same loop, and the filter is the place where a bad row stops being a problem.

```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Extension struct {
	Name    string `json:"name"`
	Pkg     string `json:"pkg"`
	APK     string `json:"apk"`
	Lang    string `json:"lang"`
	Code    int    `json:"code"`
	Version string `json:"version"`
}

// Index is the shape of index.min.json: a bare array of extensions.
type Index []Extension

// Installable drops a row the engine cannot use. It keeps the order, so the
// picker shows the repository order.
func (idx Index) Installable() []Extension {
	out := make([]Extension, 0, len(idx))
	for _, e := range idx {
		if strings.TrimSpace(e.Pkg) == "" || strings.TrimSpace(e.APK) == "" || e.Code <= 0 {
			continue
		}
		out = append(out, e)
	}
	return out
}

const indexJSON = `[
 {"name":"MangaDex","pkg":"eu.kanade.tachiyomi.extension.all.mangadex",
  "apk":"tachiyomi-all.mangadex-v1.4.207.apk","lang":"all","code":207,"version":"1.4.207"},
 {"name":"No File","pkg":"eu.kanade.tachiyomi.extension.en.nofile",
  "apk":"","lang":"en","code":3,"version":"1.0.3"},
 {"name":"Nomi","pkg":"eu.kanade.tachiyomi.extension.en.nomi",
  "apk":"tachiyomi-en.nomi-v1.0.9.apk","lang":"en","code":9,"version":"1.0.9"}
]`

func main() {
	var idx Index
	if err := json.Unmarshal([]byte(indexJSON), &idx); err != nil {
		fmt.Println("decode:", err)
		return
	}
	good := idx.Installable()
	fmt.Printf("entries: %d\n", len(idx))
	fmt.Printf("installable: %d\n", len(good))
	if len(good) == 0 {
		fmt.Println("nothing to install")
		return
	}
	fmt.Printf("first: %s %s (%s)\n", good[0].Name, good[0].Version, good[0].Lang)
}
```

The array form matters. Mihon reads this file as a list, and a wrapper object makes every row disappear without an error, because JSON accepts the object and the slice stays empty. The filter is separate from the decode so the count can still show what the repository sent. A store with zero rows and no message is the hardest kind of bug to report, because nothing in the app says which step failed.

## Run this

```bash
go run main.go
```

## See this

```text
entries: 3
installable: 2
first: MangaDex 1.4.207 (all)
```

## How it works

### Step 1: the index is an array, not an object

`type Index []Extension` matches the first byte `[`. A struct with an `extensions` field would need `{`, and the real file does not have one. `json.Unmarshal` into the wrong shape returns an error, and a learner who ignores it shows an empty store that looks like a network problem. The named slice also gives the filter a home. For The repository index, step Step 1: the index is an array, not an object matters because without it the value is wrong and the program fails. ### Step 2: a row needs three values

`Installable` drops a row when `pkg`, `apk` or `code` is missing. The engine keys its store by package name and downloads by APK name, so a row without either cannot become a source, and the row cannot even be reported by name. Keeping the row would put a button on the screen that fails after a click, and the error would arrive from Java with no context about the repository row that caused it.

### Step 3: the filter copies, it does not edit

`out := make([]Extension, 0, len(idx))` builds a second slice, and the decoded `idx` keeps every row. The settings screen shows "3 entries, 2 usable", and that sentence is only possible when both counts exist. Editing the original in place loses the broken rows, and the user cannot tell a healthy repository from one with half its rows missing. A count that never moves is also a bad sign, because it stays the same when the repository shrinks and the picker offers rows that no longer exist.

### Step 4: the store comes before the install

`AddStore` posts `addExtensionStore` with the index address, then `FetchExtensions` posts `fetchExtensions`, and only then does `Install` post `updateExtensions`. The engine resolves the package name against its stores. An install sent first returns "extension not found", and the message points at the package, not at the missing repository, so the user retries a step that cannot work. A new store is empty until the engine reads its index, and the add returns before that read finishes, so the refresh is the step that makes the next call possible.

### Step 5: the install is one mutation with a patch

`Install` sends `ids: [pkg]` and `patch: {install: true}`. The same mutation removes an extension with `patch: {uninstall: true}`, so the app has one code path and the engine has one handler. Sending a GET, or a body without the patch, leaves the engine with nothing to do and returns a success that changes no files. The user then sees a row marked as installed while the source list stays empty, and a restart does not fix it.

## Your turn

The index is public data, so the app treats every row as untrusted.

1. Add `Index` and `Installable` to `internal/engine/queries.go`. **Check:** a three-row fixture returns two rows and keeps the order.
2. Show the total and the usable count in the settings screen. **Check:** the two numbers differ for a fixture with one broken row.
3. Call `AddStore` and then `FetchExtensions` once when the user saves a repository address. **Check:** a second save does not add a duplicate row, and the list is not empty after the first save on a fresh engine.
4. Call `Install` with the package from the selected row. **Check:** the request body carries that package and `install: true`.

## Check your work

- [ ] The index decodes from a bare array.
- [ ] A row without a package, an APK or a code is not offered.
- [ ] The filter leaves the decoded rows unchanged.
- [ ] `AddStore` runs before `Install`.

## If it fails

- **Every row disappears:** the file is a bare array; decode into `Index`, not a struct with a field.
- **A row with code `0` is offered:** check `e.Code <= 0`, not only an empty string.
- **The install says "extension not found":** the store is missing or the package has a typo; log the address and the package together.
- **A duplicate store row appears:** the engine already holds the address; list the stores before adding.

## Next

[Lesson 73 ,  Search and chapters](73-use-an-extension.md)
