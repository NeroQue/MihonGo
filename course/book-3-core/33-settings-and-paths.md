# 33. Settings and paths

**Time:** 60 min
**Builds on:** [Lesson 32 — Atomic writes and backup](32-atomic-and-backup.md). You need: a store that saves and loads one file.

## What you build

The store is ready and has nowhere to live. If the app writes `library.json` in the folder you start it from, the same command from another folder opens an empty library. The data did not change; the working directory did.

The shipped `internal/config` package fixes that. `Path()` asks the OS for the user config folder and returns `.../yomu/config.json`. It is the only call that returns an error by itself. `Default()` fills the fields a missing file needs and cannot fail. `Load(path)` reads the file at the path you give it, keeps defaults for missing fields, and returns the config plus an error.

The lab reads a missing file, then reads a real file with the theme changed. That is the exact path the app takes on a first run and on later runs.

## Type this

`Path()` returns two values because the OS call can fail. A missing `$XDG_CONFIG_HOME`, a broken home folder or a denied folder is a real error. The app must report it, not join an empty string.

`Default()` returns a `Config` value, not an error. It fills `LibraryDir` with `$HOME/Yomu`, `DownloadsDir` below that, theme `dark`, workers `3` and the local engine URL. Defaults are values, and a missing file is not a failure.

`Load(path)` starts from `Default()`, then reads the file at `path`. A missing file returns the defaults with `nil`; that is the first-run case. A present file overrides fields. An empty `LibraryDir` after decoding is filled again, so an old file cannot leave the app with no library.

Only `Path()` returns an error on its own. `Default()` has no failure path. `Load` returns `(Config, error)` because a read or a JSON error is possible, and the caller must decide whether to continue with defaults.

The config file stays separate from the library. A user who copies settings to another machine does not copy gigabytes of images. `Default().LibraryDir` sits under the home folder, not under the config folder returned by `Path()`.

Stay in `$HOME/yomu-book3` and replace `main.go` with this program.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"example.com/yomu/internal/config"
)

func main() {
	p, err := config.Path()
	fmt.Println("path:", err == nil && filepath.IsAbs(p))

	dir, _ := os.MkdirTemp("", "yomu-config-")
	defer os.RemoveAll(dir)
	missing := filepath.Join(dir, "config.json")
	cfg, err := config.Load(missing)
	fmt.Println("missing theme:", cfg.Theme, "error:", err)

	cfg.Theme = "light"
	if err := cfg.Save(missing); err != nil {
		fmt.Println("save:", err)
		return
	}
	loaded, err := config.Load(missing)
	fmt.Println("loaded theme:", loaded.Theme, "error:", err)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
path: true
missing theme: dark error: <nil>
loaded theme: light error: <nil>
```

## How it works

### Step 1: Path joins a real folder

`config.Path()` calls `os.UserConfigDir` and then `filepath.Join`. The call returns two values because the OS lookup can fail. The program prints `true` only when the path is absolute. A failed call returns an empty path; using it would put the config in whatever folder the user started from, and the next run would not find it.

### Step 2: Default returns values, not an error

`config.Default()` builds a full `Config` with `LibraryDir` under the home folder, a downloads folder, theme `dark`, three workers and the local engine URL. No file is read, so no error is possible. The program reads a missing file next; the returned theme is still `dark`, and the error is `nil`. That pair is the first-run contract: defaults are success, not failure. A `Default` that returned an error would make every caller handle a failure that cannot happen and would tempt them to skip the check that matters.

### Step 3: Load layers the file over defaults

`config.Load(path)` starts with `Default()` and then reads the JSON file. A missing file keeps every default. A present file replaces only the fields it names. The program changes the theme to `light`, saves, loads again and prints `light`. If the file held bad JSON, `Load` would return the defaults plus an error, and the caller would report it. Ignore that error and the app silently resets the user's theme, folder and worker count.

### Step 4: Save writes the shape that Load reads

`Config.Save` marshals the same struct that `Load` decodes. The program writes to a temporary folder so it can run twice with the same output. In the app the path comes from `Path()`, not from the working folder. Config and library stay apart: copying settings to a new machine must not copy the images, and a library on a large disk must not move when settings change. Write a different shape here and the next Load fails on a file the app wrote itself.

### Step 5: the temporary folder is removed

`os.MkdirTemp` makes a fresh folder, and `defer os.RemoveAll` deletes it when `main` returns. The program never prints the folder name, because it changes on every run and the See this output would stop matching. The same rule applies to the real store: a test that leaves files behind fills the disk and hides which file a later failure used.

## Your turn

1. In `~/code/yomu`, create `internal/config/config.go` with `package config`. Add `Path() (string, error)`. It returns `config.json` below `os.UserConfigDir()` in a `yomu` folder. **Check:** `go build ./...` compiles, and the path is absolute.
2. Add `Config` with `LibraryDir`, `DownloadsDir`, `Theme`, `Workers`, `EngineURL` and `RepositoryURL`. Add `Default()` with theme `dark`, and `Load(path)`. **Check:** a missing file returns the default config and `nil`.
3. Call `Path()` and `Load(path)` from `main`, then print `cfg.Theme`. **Check:** the theme comes from the file, not from a hard-coded value.
4. Keep the library outside the config folder. `Default()` puts it in `$HOME/Yomu`. **Check:** `cfg.LibraryDir` is not below `config.Path()`.
5. Run the app once after deleting the config file. **Check:** it starts with the default theme and does not crash.

## Check your work

- [ ] `Path` returns an error value. `Default` and `Load` keep the `Config` return.
- [ ] A missing config returns defaults and `nil`.
- [ ] The loaded theme comes from the file.
- [ ] Config and library folders are different.

## If it fails

- **A path is `""`:** check the error from `os.UserConfigDir` or `os.UserHomeDir`; do not ignore it.
- **A first run fails:** return the default config when `errors.Is(err, os.ErrNotExist)`.
- **The theme is always `light`:** pass the real config path to `Load` and decode the `theme` field.
- **The JSON has `<your-home>` in it:** that is a placeholder from the book. Run the corrected shell block; it expands `$HOME`.

## Next

[Lesson 34 — Folders and CBZ](34-folders-and-cbz.md)
