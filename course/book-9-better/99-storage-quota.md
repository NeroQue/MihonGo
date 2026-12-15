# 99. Storage quota

**Time:** 75 min
**Builds on:** [Lesson 58 ,  Downloads: the queue](../book-5-product/58-download-queue.md) and [Lesson 98 ,  Download pause and retry](98-download-pause-retry.md). You need: downloaded file sizes, a last-used time and a download state.

A disk fills one chapter at a time. A quota rule must answer three questions before it deletes anything: how much space is used, what may be removed, and what must be kept. The answer cannot be "delete the oldest file" if that file is a chapter the reader is downloading now, or the chapter the reader has open.

This lesson uses a simple policy. Sum the bytes. If the total is over the quota, remove unprotected items with the oldest last-used time until the total fits. If the protected items alone are over quota, remove nothing and report that the quota cannot be met.

A **dry run** computes what would be removed without deleting it. The reader can read the list and the freed bytes before the real cleanup. The dry run and the real run must use the same snapshot; otherwise the list can describe a different disk state.


## What you build


![99-storage-quota](../images/99-storage-quota.png)

A disk fills one chapter at a time. A **quota** is a byte limit for the download folder, and the app must reach it without deleting a chapter the reader is reading or downloading.

The rule has three parts. `usage` sums the bytes on disk. `evict` picks the least recently used file that is not protected. `evict` stops when the total is under the quota or when nothing is left to remove.

The app file is `internal/downloads/manager.go`. The lab evicts from three files and prints the names it removed and the bytes left.


## Type this

One type carries the rule. `Item` is a file the reader can delete: an ID, a size in bytes, the time it was last used, and a `Protected` flag that keeps the open chapter and a running download out of the sweep. `usage` adds the sizes of the counted files, and `evict` chooses the next file to remove.

The program holds three items of 200, 300 and 400 bytes under a quota of 500. `blue-hour` is open in the reader, so it is protected. `evict` removes `night-post` and `paper-moon`, frees 700 bytes and leaves 200, which is under the quota.

Without the protected flag, the sweep deletes the chapter on screen and the reader watches the page fail to load. Without the last-used time, it deletes whichever file the map visits first.

```go
package main

import (
	"fmt"
	"sort"
)

type Item struct {
	ID        string
	Bytes     int64
	Used      int64
	Protected bool
}

func usage(items []Item) int64 {
	var total int64
	for _, item := range items {
		total += item.Bytes
	}
	return total
}

func evict(items []Item, quota int64) ([]string, []Item) {
	remaining := append([]Item(nil), items...)
	var removed []string
	for usage(remaining) > quota {
		candidate := -1
		for i, item := range remaining {
			if item.Protected {
				continue
			}
			if candidate == -1 || item.Used < remaining[candidate].Used ||
				(item.Used == remaining[candidate].Used && item.ID < remaining[candidate].ID) {
				candidate = i
			}
		}
		if candidate == -1 {
			break
		}
		removed = append(removed, remaining[candidate].ID)
		remaining = append(remaining[:candidate], remaining[candidate+1:]...)
	}
	sort.Strings(removed)
	return removed, remaining
}

func main() {
	items := []Item{
		{ID: "blue-hour", Bytes: 200, Used: 3, Protected: true},
		{ID: "night-post", Bytes: 300, Used: 1},
		{ID: "paper-moon", Bytes: 400, Used: 2},
	}
	before := usage(items)
	removed, remaining := evict(items, 500)
	fmt.Printf("usage: %d/500\n", before)
	fmt.Printf("evict: %v\n", removed)
	fmt.Printf("remaining: %v\n", remaining)
	fmt.Printf("freed: %d\n", before-usage(remaining))
}
```

The loop recalculates usage after each removal. That is slower than subtracting, but the rule is easier to check and harder to get wrong. The tie-break on ID makes the result repeatable when two items have the same last-used time.


## Run this


```bash
go run main.go
```


## See this


```text
usage: 900/500
evict: [night-post paper-moon]
remaining: [{blue-hour 200 3 true}]
freed: 700
```


## How it works


### Step 1: usage counts regular files only

`usage` walks the items and adds the size of each regular file. A directory has a size on disk and no page in it, and a temporary file is a download in progress. Counting either makes the total higher than the space the reader can free, so the quota deletes chapters and still reports a full disk.

The number in the report must be the number the sweep uses. A second estimate inside `evict` drifts the first time a rule changes, and the screen then promises space that the sweep cannot find.

### Step 2: protected means protected

`if item.Protected { continue }` skips the open chapter and the running download. Evicting the chapter on screen creates a page that fails to load while the reader looks at it, which is a worse bug than a full disk.

The flag belongs on the item, not in the caller. If the sweep asks the UI whether a file is in use, the store now depends on the screen, and the same rule has to be written again in the export and backup paths.

### Step 3: the least recently used goes first

The comparison uses `Used` and breaks a tie with `ID`. Without the tie-breaker, two files with the same time evict in map order, and the name in the report changes between runs. A stable rule makes the test possible and the behaviour explainable.

The alternative, deleting the largest file first, frees space faster and deletes the chapter the reader was saving for the weekend. Recency matches what the reader expects: the thing not touched for a month goes first.

### Step 4: the loop can end with nothing removed

`candidate == -1` exits when every remaining file is protected. The quota is not reached, and the caller must say so. An unbounded loop on a protected set spins until the app is killed.

A silent exit is the trap. The sweep returns without an error, the download starts, and the disk fills. Return a value that says how much space was freed, and let the caller compare it with the room it needed.

### Step 5: measure, then delete

Task 1 measures first, and the deletion follows. A version that deletes while it measures reports a total that is already falling, and the reader cannot tell what was there before the cleanup. One measurement, one visible number, then one pass.

Recomputing `usage` after each removal costs a second walk over a short list. Subtracting the removed size is faster and wrong the first time a size was counted twice, so the simple version earns its cost here.


## Your turn

Measure first. Delete only after the measurement is visible.

1. In `internal/downloads/manager.go`, add a usage method that walks the download directory and sums regular files. Do not count directories, temporary files or a file that is still being written. **Check:** a temp directory with two files and one subdirectory reports the sum of the two files only.
2. Add a last-used timestamp to each downloaded chapter. Use the last page read, then the download time as a fallback. **Check:** two chapters with different read times sort in the expected order.
3. Add a quota setting in `internal/config/config.go`. Reject a negative value and a value below a small safety floor. **Check:** save, reload and confirm the number; an invalid value leaves the old config in place.
4. Protect two things from eviction: the chapter being downloaded and the chapter open in the reader. The lab carries a `Protected` flag so that one type can show the rule. In the app, protection is a fact about this moment, not about the file: pass a set of protected IDs into the eviction function and do not mark the files themselves. **Check:** both protected items survive even when one is the oldest.
5. Add a dry-run command in `internal/downloads/manager.go` that returns the list of files it would remove and the bytes freed. The UI must show this list before a real cleanup. **Check:** the dry run does not delete a file, and the real run removes exactly the same list.
6. If protected items alone exceed the quota, return an error with the required and available bytes. Do not delete a protected item to make the error go away. **Check:** the error names both numbers and the files remain.
7. In `internal/ui/settings.go`, show used bytes, quota and the three largest items. Refresh after a download completes or a chapter is removed. **Check:** the numbers change after a real cleanup and match the disk.
8. Run `go test ./...`, `go test -race ./internal/downloads`, and a dry run against a copied download folder. **Check:** both commands exit 0, the real run frees at least the reported bytes, and every protected file still exists.


## Check your work

- [ ] Usage counts files, not folders or temporary files.
- [ ] The oldest unprotected item is removed first.
- [ ] Protected items survive every pass.
- [ ] A dry run matches the real removal list.
- [ ] A quota that cannot be met returns an error and deletes nothing.
- [ ] The settings screen shows used, quota and the largest items.


## If it fails

- **Usage is much larger than the folder:** the walk adds directory sizes or counts the same file twice. Count only regular files and skip the temp suffix. - **A protected file disappears:** protection is stored on the file or checked after the choice. Build a protected ID set and check it while choosing the candidate.

- **The dry run removes a different file:** the two paths sort differently, or the dry run sees a changing disk. Take one snapshot of sizes and times, then use it for both. - **Cleanup frees space but the quota is still exceeded:** the loop removes one item and stops.

Recompute usage until it fits or no candidate remains. - **The app deletes a chapter that is open:** the open chapter ID is not passed to the manager. Add it to the protected set before cleanup starts. - **The displayed number is stale:** the settings screen caches the total. Recompute after each download or removal, or invalidate the cached value.


## Next

[Lesson 100 ,  Offline conflicts](100-offline-conflicts.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
