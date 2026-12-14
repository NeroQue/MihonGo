# 33. Settings and paths

**Time:** 60 min
**Builds on:** [Lesson 32 — Atomic writes and backup](32-atomic-and-backup.md). You need: JSON, a version field, a save that survives a crash, and the idea that the app owns config and library folders.

## What you build

Lesson 32 left you with a store that saves and loads one JSON file without losing it to a crash. The store is ready. It has nowhere to live.

If the app writes `library.json` into the folder you started it from, that file moves when you start the app somewhere else. Run it from your home folder and the library is there. Run it from `Downloads` and the library is empty. The data did not change. The working directory did. The **working directory** is the folder the terminal is in when a program starts.

So the app asks the operating system for two fixed places. One holds settings, which are small and personal. The other holds the library, which can grow to gigabytes. They stay separate because a user who copies their config to a new machine does not want to copy every image with it.

Three calls cover this in `internal/config`. `Path() (string, error)` asks the OS and returns the config file name. `Default() Config` fills the fields a missing file needs, and it cannot fail. `Load(path string) (Config, error)` reads the file at the path you give it. Only `Path` returns an error on its own; `Load` reports a read or JSON error and falls back to default values when the file is absent.

You write the config file from a shell first, so you can see the shape with your own eyes. Then you move the same work into `internal/config/config.go`. The check is simple: delete the config file, start the app, and it must come up with defaults instead of an error.

## Type this

Config and data do not belong in the folder where you started the program. On Linux, config goes under `~/.config/yomu`. The library is a folder you choose; this example uses `~/Books`, and downloads live below it. macOS and Windows use different config roots, but the rule is the same: ask the OS, then join a name.

The command below creates the config folder and the library folder, then writes one config file. Run it in a terminal. It is one line of work today, and the first thing to break tomorrow, when the file has a `version` field and an older copy does not.

In the app, `config.Path` returns the config file path, `config.Default` sets the library folder, and `config.Load(path)` reads the file. A wrong path there is not a visible error: the app opens a store in a folder the user never chose.

```bash
libraryDir="$HOME/Books"
mkdir -p "$libraryDir" ~/.config/yomu
printf '{"version":1,"theme":"dark","libraryDir":"%s"}\n' "$libraryDir" > ~/.config/yomu/config.json
```

`$HOME` is your real home folder. `mkdir -p` makes the folders and does nothing if they already exist. `printf` writes one line. The JSON has a `version`, so a later change can migrate the file instead of guessing at it. Skip the version and the first migration has to guess which old files exist and which never carried the field. On the first run the folder does not exist yet, and every later run depends on the file this command writes.

## Run this

```bash
cat ~/.config/yomu/config.json   # Linux
# macOS: cat "$HOME/Library/Application Support/yomu/config.json"
# Windows PowerShell: Get-Content $env:AppData\yomu\config.json
```

## See this

This is a sample. Your command prints your real home path in place of `<your-home>`.

```text
{"version":1,"theme":"dark","libraryDir":"<your-home>/Books"}
```

The angle brackets are a placeholder. Do not copy them into Go code.

In the app, compute the same locations with Go:

```text
configDir, _ := os.UserConfigDir()
dataDir, _ := os.UserHomeDir()
configPath := filepath.Join(configDir, "yomu", "config.json")
libraryPath := filepath.Join(dataDir, "Books")
```

`os.UserConfigDir` returns the right config root for the OS. `os.UserHomeDir` returns the data root used in this example; the library is its `Books` child. `filepath.Join` adds the separator the OS expects. Do not hard-code `<your-home>`; use `$HOME` in the shell and `os.UserHomeDir` in Go.

## How it works

### Step 1: `$HOME` is one folder, not a guess

`$HOME` expands to your real home folder before `mkdir` runs. That matters because the path must be absolute. A relative path such as `Books` points at a different folder for every working directory, which is the bug this lesson removes.

Start the app from two places and the library appears to vanish. The data is still on disk, in the folder you happened to start from.

### Step 2: `mkdir -p` is safe to repeat

`-p` means "make the parents, and do nothing if the folder is already there". Setup code that runs on every start must be safe to repeat. Without `-p`, the second start fails with `File exists` and the app stops before it draws anything.

Write setup that only works on a fresh machine and the second launch is the one that breaks.

### Step 3: `printf` writes the JSON with a real path inside

`printf` takes a format string and fills `%s` with `$libraryDir`. The single quotes stop the shell from touching the braces, so the file gets valid JSON. Drop them and the shell tries to expand `{...}`, the file loses its braces and `json.Unmarshal` fails on the first load.

The `version` field is the same idea as the store schema: a file written today can be read by a later version that knows how to migrate it.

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
