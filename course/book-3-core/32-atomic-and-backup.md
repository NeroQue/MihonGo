# 32. Atomic writes and backup

**Time:** 60 min
**Builds on:** [Lesson 31 ,  The store save and queries](31-store-save-and-query.md). You need: `Store.Save`, the JSON file, and the rule that a crash must not erase the library.

## What you build

![32-atomic-and-backup](../images/32-atomic-and-backup.png)

Lesson 31 gave the store a `Save` method that returns the bytes of `fileV1`. The next step writes those bytes to a path, and the obvious way is wrong.

`os.WriteFile(path, data, 0o644)` opens the target and cuts it to zero length before it writes anything. For a few milliseconds the file on disk is empty. If the power goes off, the app crashes or the user kills the process in that window, the library is gone. The old contents are already destroyed, and the new contents never arrived.

An **atomic write** removes that window. The program writes a temporary file next to the target, asks the operating system to put the bytes on disk, closes the file, and then renames the temporary file over the target. A rename inside one folder either has happened or has not. A reader sees the old file or the new one, never half of each.

A second copy covers the other failure: a file that is complete but wrong, because a bug wrote bad JSON. The backup is the previous good version, kept as `<path>.bak`.

The writer goes in `internal/library/store.go`. The paths come from Lesson 33.

## Type this

Keep the crash window in view. The unsafe sequence is:

1. Open the target and cut it to zero bytes.
2. Write the new bytes.
3. Close the file.

A crash between step 1 and step 2 leaves an empty file. A crash inside step 2 leaves a file that ends in the middle of a JSON object.

The safe sequence writes to a name nobody reads, then swaps names:

1. Create `library.json.tmp`.
2. Write all the bytes.
3. Call `Sync` so the bytes reach the disk, not only the cache.
4. Close the file.
5. Rename `library.json.tmp` to `library.json`.

Three details make the swap work. The temporary file sits in the same folder as the target, because a rename across two filesystems can fail with `invalid cross-device link`. The file is closed before the rename, because Windows refuses to rename an open file. And `Sync` runs before the rename, because a rename that points at bytes still in a cache is not durable.

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func save(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil {
		if err := writeAtomic(path+".bak", old); err != nil {
			return err
		}
	}
	return writeAtomic(path, data)
}

func load(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil && json.Valid(data) {
		return data, nil
	}
	mainErr := err
	if mainErr == nil {
		mainErr = fmt.Errorf("invalid JSON")
	}
	backup, bakErr := os.ReadFile(path + ".bak")
	if bakErr == nil && json.Valid(backup) {
		return backup, nil
	}
	if bakErr == nil {
		bakErr = fmt.Errorf("invalid JSON")
	}
	return nil, fmt.Errorf("main: %v; backup: %v", mainErr, bakErr)
}

func main() {
	dir, _ := os.MkdirTemp("", "yomu-atomic-")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "library.json")

	_ = save(path, []byte(`{"version":1}`))
	_ = save(path, []byte(`{"version":2}`))

	mainData, _ := os.ReadFile(path)
	backupData, _ := os.ReadFile(path + ".bak")
	fmt.Println("main:", string(mainData))
	fmt.Println("backup:", string(backupData))

	_ = os.WriteFile(path, []byte(`{`), 0o644)
	recovered, err := load(path)
	fmt.Println("after corrupt:", string(recovered), "error:", err)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
main: {"version":2}
backup: {"version":1}
after corrupt: {"version":1} error: <nil>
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

`save` reads the current file before it writes. If a file exists, its bytes go to `<path>.bak` through the same atomic writer. Then the new bytes go to the main path.

The order matters. The backup is written first, so a crash during the backup leaves the main file untouched. A crash during the main write leaves a good backup and a temporary file.

One backup is enough for the failure this course cares about: a single bad save. A store that keeps the last five files needs a numbered name and a cleanup rule.

### Step 5: load prefers the main file

`load` reads the main path and checks `json.Valid`. That function parses the bytes and returns `true` or `false` without building a value. It catches a truncated file in one call.

When the main file is missing or invalid, the function tries the backup. When both fail, the error names both attempts: `main: ...; backup: ...`. A message that says only `permission denied` hides which file failed.

The error uses `%v`, not `%w`. There are two errors, and only one can be wrapped. A caller that needs the original uses `errors.Is` on the first error alone, which is why the message spells out both.

### Step 6: the demo cleans up after itself

`os.MkdirTemp("", "yomu-atomic-")` makes a new folder under the system temp folder. The name is different on every run.

`defer os.RemoveAll(dir)` deletes the folder when `main` returns. That is why the program leaves no test files behind. The path is never printed, because it changes on every run and the output would stop matching.

`os.WriteFile(path, []byte("{"), 0o644)` writes one broken brace on purpose. It plays the part of a crash that left half a JSON object. The next call recovers the backup.

## Your turn

1. Copy `writeAtomic` from your lab into `internal/library/store.go`, then add `Store.SaveTo(path string) error` to the same file. It encodes the store and calls `writeAtomic`. **Check:** `go build ./...` compiles, and after a save `library.json` exists with no `library.json.tmp` left.
2. Add `Store.LoadFrom(path string) error` that reads through `load` and decodes the result. **Check:** a normal save loads back, and a truncated main file loads the backup.
3. Make `LoadFrom` return an error that names both files when the main file and the backup are unusable. **Check:** the message contains `main:` and `backup:`, and the app does not panic.
4. Write a test with a good backup and a main file cut to one byte. **Check:** `go test ./internal/library` passes, and the same test fails when you remove the backup read.
5. Print the file size after `SaveTo` returns in `internal/library/store.go`. **Check:** the size is above zero, and a second save with the same data gives the same size.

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

[Lesson 33 ,  Settings and paths](33-settings-and-paths.md)


## What can go wrong

- A wrong value gives a wrong result. Print the value before you use it.
- A missing check hides a bug. Add a test for the edge case.
- A typo stops the build. Read the error message top to bottom.
