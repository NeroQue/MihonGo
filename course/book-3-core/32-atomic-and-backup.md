# 32. Atomic writes and backup

**Time:** 60 min
**Builds on:** [Lesson 31 — The store save and queries](31-store-save-and-query.md). You need: `New`, `fileV1`, `Save`, `Load`.

## What you build

The store has a path and a `Save()` method. A plain `os.WriteFile` opens the target and cuts it to zero bytes before the new bytes arrive. A crash in that window leaves an empty library.

The shipped `Save()` avoids that window. It marshals `s.data`, copies the old file to `<path>.bak`, writes `<path>.tmp`, syncs it, closes it and renames it over the target. `Load()` reads the main file. If the main file is missing or invalid, it decodes the backup. Both methods use the path stored by `New(path)`, so neither takes a path argument.

The lab below uses the shipped `internal/library` package. It saves one series, loads the file with a second store and prints what survived. Read each step as the reason for the next one: the temp name protects the target, `Sync` protects against a power cut, and the rename makes the swap visible all at once.

## Before you start

You need Go 1.23 or newer, Git and a terminal. The practice folder is outside this book's repository. It gets its own copy of the shipped module so `internal/library` and the other packages resolve. Run these commands once, from an empty folder:

```bash
mkdir -p "$HOME/yomu-book3"
cd "$HOME/yomu-book3"
git clone --depth 1 https://github.com/NeroQue/MihonGo starter
printf 'module example.com/yomu\n\ngo 1.23\n' > go.mod
ln -s starter/course/app/internal internal
```

The `go.mod` names the module `example.com/yomu`. The symlinked `internal` folder holds the packages this lesson imports; `starter` stays in place because it supplies them. Lessons 33 to 35 stay in `$HOME/yomu-book3` and reuse that module. Do not copy app files by hand later; each lesson replaces only `main.go`.

## Type this

`New(path)` stores the path once. Every later save and load uses it. A method that takes a path again lets two callers write different files through one store, and the backup then belongs to a different file than the main copy.

`Save()` marshals `s.data` under the read lock, releases the lock, then copies the old file to `.bak`. The copy is the previous good version. If the process stops after the temp write but before the rename, `Load()` still sees the old main file or the backup.

The temp file sits in the same folder as the target. A rename across two disks fails, and a temp file in another folder wastes the rename. `Sync` runs before the close because a rename of cached bytes is not durable.

`Load()` tries the main file first. A decode error moves to `.bak`. When both fail, the error names both attempts, so a reader knows which file to inspect. The app does not panic and does not replace the bad file.

Notice that saving belongs to the store. A beginner who keeps a free save helper ends up with two ways to save, and only one of them knows the backup rule.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/library"
)

func main() {
	dir, _ := os.MkdirTemp("", "yomu-save-")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "library.json")

	store, err := library.New(path)
	if err != nil {
		fmt.Println("new:", err)
		return
	}
	if err := store.PutSeries(domain.Series{ID: "local:blue", Title: "Blue Hour", Origin: domain.OriginLocal}); err != nil {
		fmt.Println("put:", err)
		return
	}
	if err := store.Save(); err != nil {
		fmt.Println("save:", err)
		return
	}
	info, _ := os.Stat(path)
	fmt.Println("saved:", info != nil && info.Size() > 0)

	again, err := library.New(path)
	if err != nil {
		fmt.Println("load:", err)
		return
	}
	fmt.Println("series:", len(again.Series()))
}
```

## Run this

```bash
go run main.go
```

## See this

```text
saved: true
series: 1
```

## How it works

### Step 1: New binds the path once

`library.New(path)` stores the path in the store and calls `Load()`. A path with no file is not an error: the store starts with an empty `fileV1`. The program prints `new` only indirectly through its first failure branch. If the folder cannot be read, `New` returns the error, and no later call should pretend the store is ready. A path that points at a directory fails the same way, so the message must name the file.

### Step 2: PutSeries then Save writes the file

`PutSeries` checks the title and writes the series into `s.data.Series`. `Save()` takes the read lock, marshals `s.data`, makes the parent folder, keeps the previous file as `.bak`, writes `.tmp`, calls `Sync`, closes it and renames it. The program prints `saved: true` only when the file exists and has bytes. A save error leaves the old file and the backup in place, so the library is not lost.

### Step 3: a second New loads the file

The program calls `library.New(path)` again, so `Load()` reads the main file, decodes it with `json.Unmarshal` and fills `s.data`. It prints `series: 1`. A truncated main file moves to the backup; if the backup is also bad, the error names both attempts. Neither `Save()` nor `Load()` takes a path argument, because `New` already bound it.

### Step 4: keep the old file as a backup

`Save` reads the current file before it writes. If a file exists, its bytes go to `<path>.bak` through the same atomic writer. Then the new bytes go to the main path.

The order matters. The backup is written first, so a crash during the backup leaves the main file untouched. A crash during the main write leaves a good backup and a temporary file.

One backup is enough for the failure this course cares about: a single bad save. A store that keeps the last five files needs a numbered name and a cleanup rule.

### Step 5: load prefers the main file

`Load` reads the main path, then `decode` calls `json.Unmarshal`. A truncated file fails there, and `Load` tries the backup.

When the main file is missing or invalid, the function tries the backup. If the two files are unusable, the message names both attempts: `library: main file is invalid and no backup: ...` or `library: main and backup are invalid: ...`. A message that says only `permission denied` hides which file failed.

The error uses `%v`, not `%w`. There are two errors, and only one can be wrapped. A caller that needs the original uses `errors.Is` on the first error alone, which is why the message spells out both.

### Step 6: the temporary folder is removed

The program makes a folder with `os.MkdirTemp` and defers `os.RemoveAll`. The defer runs when `main` returns, so a normal run leaves no library file behind. The folder name is never printed, because it changes on every run and the See this output would stop matching. A test that skips this cleanup fills the temp disk and makes a later run read an old file by mistake.

## Your turn

1. The store already takes its path in `New(path)`. Add `Save() error` with no path argument. Marshal `s.data` under the read lock, make the parent folder, keep the previous file as `.bak`, then write a temp file, sync it and rename it. **Check:** after a save, `library.json` exists and no `library.json.tmp` is left.
2. Extend `Load()` to read the `.bak` file when the main file cannot be decoded. Keep `New(path)` calling `Load()`. **Check:** a normal save loads back, and a truncated main file loads the backup.
3. Make the error name both files when the main file and the backup are unusable. **Check:** the message mentions `main` and `backup`, and the app does not panic.
4. Write a test with a good backup and a main file cut to one byte. **Check:** `go test ./internal/library` passes, and the test fails when you remove the backup read.
5. Print the file size after `Save()` returns. **Check:** the size is above zero, and a second save with the same data gives the same size.

## Check your work

- [ ] The temporary file is created in the same folder as the target.
- [ ] `Sync` and `Close` both run before `Rename`.
- [ ] A truncated main file loads the backup with no error.
- [ ] Two broken files produce a message that names both.
- [ ] A successful save leaves no `.tmp` file behind.

## If it fails

- **`rename ...: invalid cross-device link`:** the temporary file is in the system temp folder. Create it beside the target with `path + ".tmp"`.
- **The backup is ignored:** `json.Valid` runs on the main bytes but the result is not used. Return the bytes only when the check is true.
- **`open library.json.tmp: permission denied`:** the folder is read-only for the user, or the app writes into the install folder. Use the user config folder from Lesson 33.
- **The `.tmp` file stays after a save:** `os.Rename` failed, usually because the target is open on Windows. Close every reader before you save.
- **The test passes with no backup:** the main file is still valid JSON. Cut it to one byte, then assert the recovered content.

## Next

[Lesson 33 — Settings and paths](33-settings-and-paths.md)
