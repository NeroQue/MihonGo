# 59. Downloads: offline and resume

**Time:** 60 min
**Builds on:** [Lesson 58 — Downloads: queue and pages](58-download-queue.md). You need: the page list and the download folder.

## Type this

A killed download leaves some pages. The next run skips them. The chapter is complete only when every page is there. A **folder source** reads pages from the download folder; it is the offline path, not a network request.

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
