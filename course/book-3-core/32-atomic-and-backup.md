# 32. Atomic writes and backup

**Time:** 60 min
**Builds on:** [Lesson 31 — The store save and queries](31-store-save-and-query.md). You need: `Store.Save`, the JSON file, and the rule that a crash must not erase the library.

## Type this

`os.WriteFile` opens the target and truncates it before it writes. A crash between those steps leaves an empty file. An **atomic write** writes a temporary file, syncs it, closes it, then renames it over the target.

This program saves two versions, keeps one backup, then corrupts the main file and loads the backup. In the app, the writer goes in `internal/library/store.go`.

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

`Sync` asks the OS to put the bytes on disk. `Rename` is atomic on one filesystem: a reader sees the old file or the new file, never half. The backup is the previous good file.

The `defer os.RemoveAll(dir)` runs when `main` returns. Do not print the temporary path; it changes on every run.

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

## Your turn

1. Add `LoadFrom(path) ([]byte, error)`. Read the main file and return it when it is valid JSON. **Check:** a normal save loads from the main file.
2. If the main file is missing or invalid, read `path + ".bak"`. **Check:** after writing two versions and truncating the main file, the first version comes back.
3. If both files are unusable, return an error that names both failures. **Check:** the message contains `main` and `backup`, not only `permission denied`.
4. Add a test with a truncated main file and a good backup. **Check:** `go test` passes, and the test fails if you remove the backup read.
5. In the app, call `writeAtomic` from `Store.Save`. **Check:** after a successful save, no `library.json.tmp` file remains.

## Check your work

- [ ] The main file is tried first.
- [ ] A truncated main file falls back to `.bak`.
- [ ] Two bad files produce a clear error.
- [ ] A successful save leaves no `.tmp` file.

## If it fails

- **The backup is ignored:** check `json.Valid` on the main bytes before you return them.
- **A truncated file returns `nil` data:** fall through to the backup; do not return the parse error at once.
- **The `.tmp` file remains:** `os.Rename` failed or you skipped it; close and sync the file first.
- **The test passes with no backup:** make the main file invalid without touching the backup, then assert the recovered bytes.
