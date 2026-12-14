# 33. Settings and paths

**Time:** 60 min
**Builds on:** [Lesson 30 — The store schema and load](30-store-schema.md). You need: JSON, a version field, and the idea that the app owns config and library folders.

## Type this

Config and data do not belong in the folder where you started the program. On Linux, config goes under `~/.config/yomu`. The library is a folder you choose; this example uses `~/Books`, and downloads live below it. macOS and Windows use different config roots, but the rule is the same: ask the OS, then join a name.

This command creates the config folder and the library folder, then writes one config file. Run it in a terminal.

```bash
libraryDir="$HOME/Books"
mkdir -p "$libraryDir" ~/.config/yomu
printf '{"version":1,"theme":"dark","libraryDir":"%s"}\n' "$libraryDir" > ~/.config/yomu/config.json
```

`$HOME` is your real home folder. `mkdir -p` makes the folders and does nothing if they already exist. `printf` writes one line. The JSON has a `version`, so a future change can migrate the file instead of guessing.

## Run this

```bash
cat ~/.config/yomu/config.json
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

## Your turn

1. Add `ConfigDir()`, `DataDir()` and `LibraryDir()` to `internal/config/config.go`. Each returns `(string, error)`. **Check:** each path is absolute and starts with your home or config root.
2. Add `Config{Version, Theme, LibraryDir}` and `Load(path)`. **Check:** a missing file returns the default config and `nil`; it is not an error.
3. Print the three paths and the loaded theme from `main`. **Check:** the theme is `dark` from the file you wrote, not a hard-coded value.
4. Keep the library outside the config folder. **Check:** `LibraryDir()` does not sit below `ConfigDir()`.
5. Run the app once after deleting the config file. **Check:** it starts with the default theme and does not crash.

## Check your work

- [ ] All three path functions return an error value.
- [ ] A missing config returns defaults and `nil`.
- [ ] The loaded theme comes from the file.
- [ ] Config and library folders are different.

## If it fails

- **A path is `""`:** check the error from `os.UserConfigDir` or `os.UserHomeDir`; do not ignore it.
- **A first run fails:** return the default config when `errors.Is(err, os.ErrNotExist)`.
- **The theme is always `light`:** pass the real config path to `Load` and decode the `theme` field.
- **The JSON has `<your-home>` in it:** that is a placeholder from the book. Run the corrected shell block; it expands `$HOME`.
