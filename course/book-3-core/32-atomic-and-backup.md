# 32. Atomic writes and backup

**Time:** 60 min
**Builds on:** [Lesson 31 — The store save and queries](31-store-save-and-query.md). You need: `New`, `fileV1`, `Save`, `Load`.

## What you build

The store has a path and a `Save()` method. A plain `os.WriteFile` opens the target and cuts it to zero bytes before the new bytes arrive. A crash in that window leaves an empty library.

The shipped `Save()` avoids that window. It marshals `s.data`, copies the old file to `<path>.bak`, writes `<path>.tmp`, syncs it, closes it and renames it over the target. `Load()` reads the main file. If the main file is missing or invalid, it decodes the backup. Both methods use the path stored by `New(path)`, so neither takes a path argument.

The lab below uses the shipped `internal/library` package. It saves one series, loads the file with a second store and prints what survived. Read each step as the reason for the next one: the temp name protects the target, `Sync` protects against a power cut, and the rename makes the swap visible all at once.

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

### Step 1: create the temporary file

`os.Create(tmp)` makes an empty file or cuts an existing one to zero, and opens it for writing. It returns a file handle and an error. Every later call uses the handle, so an error here means nothing else can run.

The name `library.json.tmp` is built from the target path. The two files always sit in the same folder. That is what makes the rename cheap and safe.

### Step 2: write, sync, close

`f.Write(data)` writes the bytes and reports how many it wrote. A short write with no error is possible on some devices, which is why the count is worth checking in a real store. For a file on disk, an error from `Write` is the case to handle.

`f.Sync()` asks the operating system to flush the file to the device. Without it, the rename can finish while the bytes are still only in memory. A power cut then leaves a correctly named file with wrong or missing contents.

`f.Close()` releases the handle. Its error is checked because a full disk can report the failure at close time, not at write time.

Each failure path closes the file before it returns. That keeps the handle from leaking. The temporary file stays behind on purpose, and the next save overwrites it.

### Step 3: rename over the target

`os.Rename(tmp, path)` replaces the target in one step on the same filesystem. This is the moment the new library becomes visible. Before it, readers see the old file. After it, they see the new one.

On Windows the rename fails if the target is open by another process. A retry loop or a short pause fixes it. The lesson keeps the single attempt so the failure is visible.

### Step 4: keep the old file as a backup

`Save` reads the current file before it writes. If a file exists, its bytes go to `<path>.bak` through the same atomic writer. Then the new bytes go to the main path.

The order matters. The backup is written first, so a crash during the backup leaves the main file untouched. A crash during the main write leaves a good backup and a temporary file.

One backup is enough for the failure this course cares about: a single bad save. A store that keeps the last five files needs a numbered name and a cleanup rule.

### Step 5: load prefers the main file

`Load` reads the main path, then `decode` calls `json.Unmarshal`. A truncated file fails there, and `Load` tries the backup.

When the main file is missing or invalid, the function tries the backup. When both fail, the error names both attempts: `library: main file is invalid and no backup: ...` or `library: main and backup are invalid: ...`. A message that says only `permission denied` hides which file failed.

The error uses `%v`, not `%w`. There are two errors, and only one can be wrapped. A caller that needs the original uses `errors.Is` on the first error alone, which is why the message spells out both.

### Step 6: the demo cleans up after itself

`os.MkdirTemp("", "yomu-save-")` makes a new folder under the system temp folder. The name is different on every run.

`defer os.RemoveAll(dir)` deletes the folder when `main` returns. That is why the program leaves no test files behind. The path is never printed, because it changes on every run and the output would stop matching.

`os.WriteFile(path, []byte("{"), 0o644)` writes one broken brace on purpose. It plays the part of a crash that left half a JSON object. The next call recovers the backup.

## The shipped calls

The app uses these exact names. Read each line as a promise: the left side is the function type, and the right side is the shipped symbol. The lesson gate compiles this block against `course/app`.

```go api
var _ func(string) (*library.Store, error) = library.New
var _ func(*library.Store) error = (*library.Store).Save
var _ func(*library.Store) error = (*library.Store).Load
```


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
