# 59. Downloads: offline and resume

**Time:** 60 min
**Builds on:** [Lesson 58 ,  Downloads: queue and pages](58-download-queue.md). You need: the page list and the download folder.

## What you build

![59-download-offline](../images/59-download-offline.png)

The queue fetches pages. A fetch can stop halfway: the laptop sleeps, the network drops, the user closes the window. The next start must fetch only the pages that are missing, and the reader must know whether a chapter is complete before it opens from the download folder.

"Missing" needs a real definition. A file that exists but is empty is not a page. A file that is still being written is not a page either. So a page counts as present only when `os.Stat` finds it and its size is greater than zero.

The lab compares a page list against a set of files already on disk, prints the missing names and asks whether the chapter is complete. The app files are `internal/downloads/manager.go` and the reader that chooses a source.

## Type this

A killed download leaves some pages. The next run skips them. The chapter is complete only when every page is there. A **folder source** reads pages from the download folder; it is the offline path, not a network request.

One page has three states, and they must not be confused. It is on disk and whole, it is missing, or it is there and half written. A resume that trusts the file name alone opens a page of zero bytes and shows a blank screen.

`os.Stat` answers both parts: the file exists and its size is known. A page counts as present only when the call succeeds and `Size()` is greater than zero.

The lab keeps that answer in a set. `map[string]bool` answers `is this name here?` with one lookup, and a chapter of two hundred pages makes that difference visible.

The same set answers two questions. Which pages are missing, and is the whole chapter here? One rule for both, or a resume and the offline check start to disagree.

In the app, this is `internal/downloads/manager.go`.

```go
package main

import "fmt"

func fetchMissing(pages []string, have map[string]bool) []string {
	var out []string
	for _, page := range pages {
		if !have[page] {
			out = append(out, page)
		}
	}
	return out
}

func complete(pages []string, have map[string]bool) bool {
	for _, page := range pages {
		if !have[page] {
			return false
		}
	}
	return true
}

func main() {
	pages := []string{"001.jpg", "002.jpg", "003.jpg"}
	have := map[string]bool{"001.jpg": true, "002.jpg": true}

	fmt.Println("have:", len(have))
	fmt.Println("missing:", fetchMissing(pages, have))
	fmt.Println("complete before:", complete(pages, have))

	have["003.jpg"] = true
	fmt.Println("complete after:", complete(pages, have))
}
```

## Run this

```bash
go run main.go
```

## See this

```text
have: 2
missing: [003.jpg]
complete before: false
complete after: true
```

## How it works

### Step 1: the set answers one question

`have map[string]bool` is a set: the value is ignored and the key is the answer. Checking a page costs one map lookup instead of a folder read per page.

A slice of 200 names with a linear search per page is 20,000 comparisons and one visible delay. Worse, a slice built with `append` and never cleared keeps names of pages the reader deleted, so a resume reports a chapter complete that is not there.

### Step 2: `fetchMissing` keeps the input order

The loop walks `pages` and appends what is missing, so the result is in page order. Ranging over `have` would give a random order, and a download would write pages in a different order on every run, which makes a failed run hard to compare with a good one. The order also matters to the reader: page 10 must not arrive before page 9 when the first pages are the ones on screen.

### Step 3: `complete` checks the whole chapter

`complete` returns `false` at the first missing page. One absent page is enough to break a reader: page 12 shows a blank screen and the reader cannot go back. Without the gate, the reader chooses the folder source for a chapter that is still half downloaded, and the failure looks like a broken archive, not a missing file. The function is the check the reader runs before it chooses a source.

### Step 4: the same rule runs on resume

Task 1 builds the `have` map from `os.Stat`, and task 2 feeds it to `fetchMissing`. One rule, two uses: resume and the completeness gate. Two implementations would drift, and the drift would show up as a chapter that opens but cannot page past 11.

The reverse is just as bad. A file the resume counts as missing gets fetched again on every launch, so the disk fills with copies the app then ignores.

### Step 5: the print shows the three states

The lab prints `have`, the list from `fetchMissing` and the answer from `complete`, before and after one page appears. Those three lines are the whole feature: what you have, what you need, and whether the chapter opens offline.

If the count and the completeness answer came from two different rules, one line could say two pages are present while the answer says the chapter is complete. The lab prints both so a reader can see they agree.

### Step 6: the reader asks before it opens

The check runs when the reader opens a chapter, not when the page turns. Choosing the source once means every page in that chapter comes from the same place. A per-page choice would mix a downloaded page with a remote one, and the reader would see the page jump in quality halfway through.

A wrong choice here costs more than one page. A chapter opened from the wrong source downloads nothing, so the reader waits on the network for a chapter already on disk. `complete` is the only function that decides, and it returns one boolean for the whole chapter.

## Your turn

Test each decision with a temporary folder before you touch the reader.

1. Add a page check with `os.Stat` and run `go test ./internal/downloads`. A file is complete only when it exists and its size is greater than zero. **Check:** a missing file and an empty file both count as missing; a non-empty file counts as present.
2. Build the missing-page list from that check and run `go test ./internal/downloads`. Skip every complete page on resume. **Check:** after deleting page 2 from a three-page folder, the resume fetches only page 2.
3. Add `chapterComplete` and test it with `go test ./internal/downloads`. Use the folder source only when it returns true; otherwise use the remote source. **Check:** a chapter with one missing page does not open from the download folder.
4. Turn off the network and open a finished chapter. **Check:** every page appears and the app does not make a request for a page that is already on disk.

## Check your work

- [ ] A zero-byte file is treated as missing.
- [ ] Resume fetches only missing or empty pages.
- [ ] The folder source is used only for a complete chapter.
- [ ] Offline reading does not fail because a remote URL is unavailable.

## If it fails

- **A zero-byte page is skipped:** check `info.Size() > 0`, not just `err == nil`.
- **Resume downloads every page:** build the present set once from the chapter folder.
- **A partial chapter opens offline:** call `chapterComplete` before you choose the folder source.
- **Offline reading still calls the network:** the page loader must check the local path before the remote fetcher.

## Next

[Lesson 60 ,  Library updates](60-library-updates.md)
