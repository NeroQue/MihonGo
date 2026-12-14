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

### Step 1: `$HOME` is one folder, not a guess

`$HOME` expands to your real home folder before `mkdir` runs. That matters because the path must be absolute. A relative path such as `Books` points at a different folder for every working directory, which is the bug this lesson removes.

Start the app from two places and the library appears to vanish. The data is still on disk, in the folder you happened to start from.

### Step 2: Path asks the OS for the folder

`config.Path()` calls `os.UserConfigDir` and joins `yomu/config.json`. If that call fails, the app must show the error; joining an empty string would write the config into the working folder and lose it on the next start. Only `Path` can fail this way, so check its error before you call `Load` or use a store path. A fallback to the working folder looks harmless on one machine, then scatters settings across every folder the user starts the app from. Report the error and stop while the fix is small.

### Step 3: Load starts from defaults

`config.Load(path)` starts with `Default()` and then reads the file. Missing fields keep their default values, so a short file written by an older version still loads. The `Config.Save` method writes the same shape for the next run. A nil error and a `dark` theme from a missing file prove the defaults ran, not that a file was found. The program must not create the file just to read it again.

### Step 4: the OS owns the config root

`os.UserConfigDir()` returns `~/.config` on Linux, `~/Library/Application Support` on macOS and `%AppData%` on Windows. Hard-coding `~/.config` works on one system and fails on the other two. Every call that can fail returns an error, and the check asks you to return it rather than drop it.

`os.UserConfigDir` reads the environment. A user with `XDG_CONFIG_HOME` set gets that folder, and the app must follow it, or two config files appear and the app reads the wrong one.

### Step 5: join, do not concatenate

The app builds three paths from one root: the config file, the cache folder and the library folder. If any of them is joined by hand, the app works on your machine and fails on the next system it reaches. A path that cannot be found must stop setup before the store opens.

`filepath.Join(configDir, "yomu", "config.json")` adds the separator the OS expects and cleans the result. `configDir + "/yomu/config.json"` looks the same on Linux and breaks the day a Windows path arrives with a backslash: the path is then half backslash, half slash, and the file is never found.

### Step 6: a first run is not a failure

`os.ReadFile` returns an error when the file is missing, and that error wraps `os.ErrNotExist`. `errors.Is(err, os.ErrNotExist)` tells two cases apart: no file yet means "use the defaults", while a corrupt file means "tell the user". A first run that treats a missing file as a crash teaches the reader to distrust the app on day one.

## The shipped calls

This block names the three config calls. The gate compiles each type against the shipped package.

```go api
var _ func() (string, error) = config.Path
var _ func() config.Config = config.Default
var _ func(string) (config.Config, error) = config.Load
```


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
