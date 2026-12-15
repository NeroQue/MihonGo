# 105. Backup rotation and verified restore

**Time:** 75 min
**Builds on:** [Lesson 32 ,  Atomic writes and backup](../book-3-core/32-atomic-and-backup.md) and [Lesson 61 ,  Export and import](../book-5-product/61-export-import.md). You need: the backup format, a checksum helper and a retention setting.

A backup you cannot restore is not a backup. A **rotation** keeps a fixed number of recent copies and removes the older ones. A **checksum** is a short fingerprint of the file contents. If one byte changes, the fingerprint changes.

Write the backup first, then write its checksum beside it. Use a temporary file and rename it into place, so a crash cannot leave half a backup with a valid-looking name. The checksum file is small and must describe the exact bytes that were written.

Before an import, verify the checksum. If it does not match, stop. Do not parse a damaged file and hope the JSON decoder catches the damage. A checksum failure is a clear message: the copy is corrupt.

A restore test is part of the feature. Read the newest backup into a temporary store, import it, and check a few known rows. Do this before you delete the old copies. A rotation that removes the only good copy is worse than no rotation.


## What you build


![105-backup-rotation](../images/105-backup-rotation.png)

A backup you cannot restore is not a backup. Two parts make the file trustworthy: a **checksum** that proves the bytes did not change, and a **rotation** that keeps the last few copies instead of every copy ever written.

The checksum is the SHA-256 of the backup bytes, stored beside the file. Verification recomputes it and compares. Rotation sorts by creation time, keeps the newest `keep` files and returns the rest for deletion.

The app file is `internal/backup/backup.go`. The lab verifies its newest backup, corrupts the copy it kept and rotates three copies down to two.


## Type this

One name carries the safety. `Backup` is one copy of the library: a name, the time it was made, the bytes and a checksum of those bytes. `Verify` recomputes the checksum and compares it with the stored value, so a file that changed on disk is caught before it is used.

The program holds three backups and verifies the newest. `Rotate` sorts by time, keeps the newest copies and returns the older ones as a list. It returns the list instead of deleting, so the caller decides when bytes leave the disk.

Without the checksum, a truncated file looks like a good backup until the day the reader needs it. Without rotation, the folder grows until the disk is full and the newest write fails.

```go
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"
)

type Backup struct {
	Name      string
	CreatedAt time.Time
	Data      []byte
	Sum       string
}

func Checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (b Backup) Verify() bool {
	return b.Sum != "" && b.Sum == Checksum(b.Data)
}

func Rotate(list []Backup, keep int) ([]Backup, []Backup) {
	if keep < 1 {
		keep = 1
	}
	ordered := append([]Backup(nil), list...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].CreatedAt.After(ordered[j].CreatedAt)
	})
	if len(ordered) <= keep {
		return ordered, nil
	}
	return ordered[:keep], ordered[keep:]
}

func Restore(list []Backup, name string) (Backup, error) {
	for _, backup := range list {
		if backup.Name != name {
			continue
		}
		if !backup.Verify() {
			return Backup{}, errors.New("backup: checksum mismatch")
		}
		return backup, nil
	}
	return Backup{}, errors.New("backup: not found")
}

func main() {
	base := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	items := []Backup{
		{Name: "backup-12:00", CreatedAt: base, Data: []byte("one")},
		{Name: "backup-12:01", CreatedAt: base.Add(time.Minute), Data: []byte("two")},
		{Name: "backup-12:02", CreatedAt: base.Add(2 * time.Minute), Data: []byte("three")},
	}
	for i := range items {
		items[i].Sum = Checksum(items[i].Data)
	}

newest := items[len(items)-1]
	fmt.Println("verify newest before rotate:", newest.Verify())
	if !newest.Verify() {
		fmt.Println("stop: newest backup is corrupt")
		return
	}

kept, removed := Rotate(items, 2)
	for _, backup := range kept {
		fmt.Println("kept:", backup.Name)
	}
	for _, backup := range removed {
		fmt.Println("removed:", backup.Name)
	}

kept[0].Data = []byte("three!")
	_, err := Restore(kept, kept[0].Name)
	fmt.Println("restore corrupt:", err)
	restored, err := Restore(kept, "backup-12:01")
	fmt.Println("restore ok:", restored.Name, err)
}
```

`Rotate` sorts a copy, so the caller's slice is not reordered. It keeps the newest `keep` items. A `keep` below one is treated as one; a policy that keeps zero backups is almost always a mistake.

The checksum covers only the data, not the name or time. If the name and time matter, write a small manifest inside the backup and checksum the whole file. Then the manifest cannot change without detection.

`Restore` checks the checksum before it returns data. The app should do the same before `json.Unmarshal`, then import into a temporary store. If the import fails, keep the current library.

The newest checksum is checked before `Rotate` runs. If that check failed, the program would stop before it removed an older copy. A rotation that deletes first and verifies later can destroy the only good backup.

The last line prints `restore ok: backup-12:01 <nil>`. The `%v` of a nil error is `<nil>`. If you print `err` with `%v`, that is the exact text; an empty string is not the same.


## Run this


```bash
go run main.go
```


## See this


```text
verify newest before rotate: true
kept: backup-12:02
kept: backup-12:01
removed: backup-12:00
restore corrupt: backup: checksum mismatch
restore ok: backup-12:01 <nil>
```


## How it works


### Step 1: the checksum covers the bytes, not the path

`Checksum(b.Data)` hashes the content. A path changes when the file moves, and a name changes when the reader renames it. The bytes are the thing that must arrive unchanged.

Hashing the name would pass for a file that was replaced by an empty one with the same name. That is exactly the failure a backup exists to survive, and the check would report success. It breaks when this part is missing in Backup rotation and verified restore, so the check exists for a reason. ### Step 2: verification needs a stored value

`b.Sum != ""` comes first. A missing checksum is not a pass, because a file written before the feature existed has nothing to compare. Treating an empty checksum as valid turns the check off for the oldest files, which are the most likely to be damaged.

An old backup without a checksum should be reported as unverified, not as bad. The reader may still want it, and the message must not claim the bytes are wrong.

### Step 3: rotation sorts before it cuts

`sort.SliceStable` by `CreatedAt.After` puts the newest first, and the cut keeps a prefix. Cutting before sorting deletes files by name order, which is unrelated to age. The newest backup is then removed and the reader cannot restore the library they still had.

The timestamp comes from the file, not from the loop. A rotation that stamps every copy with the current time makes them all equal, and the stable sort then keeps whichever came first in the folder listing. The reader sees three files that look the same age, and cannot tell which one is complete.

### Step 4: the newest copy is never removed

`if keep < 1 { keep = 1 }` guarantees at least one survivor. A setting of zero from a bad config otherwise deletes every backup, and the reader learns about it when they need one.

`Rotate` returning a list instead of deleting is the second guard. The caller can verify the survivors, write a log line, and only then remove the files. For Backup rotation and verified restore, step Step 4: the newest copy is never removed matters because without it the value is wrong and the program fails. ### Step 5: a restore is the test

Task 4 imports a `Rotate` result into an empty library and compares the counts. A `Backup` that only passes a checksum has proved its bytes, not its usefulness. Restoring proves the format, the merge and the counts together.

A rotation tested only by listing files proves the wrong thing. The list can be perfect while every copy fails to load, and nobody finds out until the library is gone.


## Your turn

Add one safety layer at a time.

1. `internal/backup/backup.go`: add a checksum function with SHA-256 and a `Verify` method. A checksum is a short fingerprint; two different byte slices should not share one in normal use. Keep the existing `File` format. **Check:** `go build ./internal/backup` passes and a known byte slice produces a 64-character hex string.
2. Change `Export` to write the data to a temporary file, sync or close it, rename it, then write `path + ".sha256"` with the checksum. The sidecar is a small file that holds the checksum for the backup beside it. **Check:** a completed export has both files, and the checksum file matches the backup bytes.
3. Change `Import` to read the sidecar checksum and verify before decoding JSON. Return a clear checksum error. **Check:** one changed byte in a copy makes import fail before any store method runs.
4. Add a restore test through a temporary store. Import the verified backup, read two known series, then remove the temporary copy. **Check:** the restored store has the expected two rows and the real store was not changed.
5. Add `Rotate` with a retention count. Before it runs, verify the newest backup; if that check fails, return an error and remove nothing. Then sort newest first, keep the count and return the removed list. **Check:** four verified backups with a keep of two leave the two newest names and remove the two oldest; a corrupt newest copy leaves all four names in place.
6. `internal/config/config.go`: add a backup retention value with a safe default. Do not let a zero or negative value delete every backup. **Check:** the zero value keeps at least one backup.
7. Add tests for no rotation, partial rotation, corrupt checksum, missing sidecar and a missing file. Test that rotation does not run when the newest checksum fails. **Check:** `go test ./internal/backup ./internal/config` passes.
8. Run the backup path twice in the app's test folder. Verify the newest copy, then remove the oldest and keep the newest sidecar valid. **Check:** the second run keeps the newest copy, removes the oldest and leaves the newest checksum valid.

Do not store the checksum inside the same file you are checking unless the manifest covers the whole file. A file cannot contain its own unchanged checksum and still detect a change to that checksum.


## Check your work

- [ ] The newest backup is verified before rotation starts. - [ ] The newest backups are the ones kept. - [ ] The checksum matches the exact bytes written. - [ ] A changed byte fails verification before import. - [ ] The real store is unchanged by a failed restore.

- [ ] A zero retention value keeps at least one backup. - [ ] A restore test reads real rows from a temporary copy. - [ ] The oldest backup is removed only after the newest one is verified.


## If it fails

- **The checksum never matches:** one side hashes the JSON text and the other hashes the file with a trailing newline. Hash the exact bytes you write, or write the same normalized bytes on both sides. - **Rotation deletes before it verifies:** the call to `Rotate` comes before `Verify`. Verify the newest file, return on failure, and only then call the function that removes old names.

- **Rotation removes the newest backup:** the sort is oldest first and the keep slice takes the head. Sort newest first before slicing. - **A zero keep deletes everything:** `keep` is used directly as a slice bound. Treat values below one as one. - **Import parses a corrupt file:** the checksum check is after `json.Unmarshal`, or the sidecar is not read.

Verify before decoding. - **The old data is gone after a failed restore:** the test imported into the real store. Restore into a temporary store and swap only after the import and checks pass. - **The sidecar is missing:** a backup without a checksum cannot be verified. Do not treat it as valid; report the missing file and keep the current data.

- **The restore says `%!v(MISSING)`:** the print has the wrong number of arguments. Print the name and the error as separate values.


## Next

The course ends here. Every lesson is listed in [the curriculum](../CURRICULUM.md), and the optional deep dives are in [the archive](../archive/README.md). Go back to the checklist in [progress/checklist.md](../progress/checklist.md) and mark what you can demo without notes.

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
