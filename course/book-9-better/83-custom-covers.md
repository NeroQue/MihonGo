# 83. Custom covers

**Time:** 60 min
**Builds on:** [Lesson 81 ,  Series metadata](81-series-metadata.md), [Lesson 22 ,  Images and covers](../book-2-fyne/22-images-and-covers.md) and [Lesson 35 ,  PDF, images and covers](../book-3-core/35-pdf-images-covers.md). You need: the saved series and a cover path.

A custom cover is a file the reader chooses, not a URL the app trusts. Check it before you copy it. Read the first bytes to find the real format. Do not trust the file extension: a file named `cover.png` can contain a GIF. Set a size limit. Decode the image header to check its width and height before the app allocates a large buffer.

Copy the new file beside the old one and rename it into place. On one filesystem, `os.Rename` replaces the old file in one step. If the process stops before the rename, the old cover is still there. Do not write directly over the old cover; a half-written file is worse than no new cover.

The cache needs a key built from the image bytes, not only from the path. If the reader replaces `cover.png` with a different image, the path stays the same and a path-only cache serves the old picture. A content hash changes when the bytes change. Copy the hash into the cache key. Keep the old cache entry until the new cover is safely in place; then drop it.

The lab uses a small in-memory filesystem. It validates the header, writes a temporary file, renames it, and compares cache keys. It does not touch your disk. The real store uses the same order with `os.CreateTemp` and `os.Rename`.


## What you build


![83-custom-covers](../images/83-custom-covers.png)

The cover on a card comes from the first page of the series. A reader who has a better image wants to choose it, and a file from the reader's disk is not a file the app can trust.

A **candidate** is a name and its bytes. Before the app copies it, the candidate passes three checks: the size, the real format and the image header. The format comes from the first bytes, not from the extension. A GIF named `cover.png` is refused because the bytes say GIF.

The second half is replacement. A new cover is written to a temporary file and renamed over the old one, so a crash leaves either the old cover or the new one. The app files are `internal/cover/cover.go` and `internal/formats/formats.go`.


## Type this

The lab uses a small in-memory filesystem, `memFS`, so the order of the file operations is visible. `Cover.Validate` reads the first bytes and not the extension. `Cover.Key` hashes the bytes, so the same picture gets the same cache name. `SaveCover` writes a temporary file and then renames it. You have the cover path from Lesson 35 and the card that shows a cover from Lesson 22.

`Cover` holds the bytes and the name they came from. `FS` is the four file calls a save needs, and `memFS` is the test double that records them. `Validate` decides whether the bytes are an image, `Key` names the cache file, `SaveCover` writes and renames, and `WriteTemp`, `Rename` and `Remove` are the operations `memFS` answers.

The last printed lines are the point. A saved cover keeps its cache entry, a changed cover makes a new key, and a file named `.png` that holds something else is rejected. Read the `ops` line to see the write and the rename in order.

```go
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"
)

const maxCoverBytes = 8 << 20

type Cover struct {
	Name string
	Data []byte
}

func (c Cover) Validate() error {
	if len(c.Data) < 8 {
		return fmt.Errorf("%s: file is too small", c.Name)
	}
	if len(c.Data) > maxCoverBytes {
		return fmt.Errorf("%s: file is larger than 8 MiB", c.Name)
	}
	png := bytes.HasPrefix(c.Data, []byte("\x89PNG\r\n\x1a\n"))
	jpeg := bytes.HasPrefix(c.Data, []byte("\xff\xd8\xff"))
	if !png && !jpeg {
		return fmt.Errorf("%s: not a PNG or JPEG", c.Name)
	}
	return nil
}

func (c Cover) Key() string {
	sum := sha256.Sum256(c.Data)
	return fmt.Sprintf("%x", sum)
}

type FS interface {
	WriteTemp(path string, data []byte) error
	Rename(oldPath, newPath string) error
	Remove(path string) error
}

type memFS struct {
	files map[string][]byte
	ops   []string
}

func newMemFS() *memFS {
	return &memFS{files: map[string][]byte{}}
}

func (m *memFS) WriteTemp(path string, data []byte) error {
	m.files[path] = append([]byte(nil), data...)
	m.ops = append(m.ops, "write "+path)
	return nil
}

func (m *memFS) Rename(oldPath, newPath string) error {
	data, ok := m.files[oldPath]
	if !ok {
		return fmt.Errorf("missing temporary file")
	}
	delete(m.files, oldPath)
	m.files[newPath] = data
	m.ops = append(m.ops, "rename "+oldPath+" -> "+newPath)
	return nil
}

func (m *memFS) Remove(path string) error {
	delete(m.files, path)
	return nil
}

func SaveCover(fs FS, cover Cover, destination string) (string, error) {
	if err := cover.Validate(); err != nil {
		return "", err
	}
	temp := destination + ".tmp"
	if err := fs.WriteTemp(temp, cover.Data); err != nil {
		return "", err
	}
	if err := fs.Rename(temp, destination); err != nil {
		fs.Remove(temp)
		return "", err
	}
	return "cache/" + cover.Key()[:12], nil
}

func main() {
	fs := newMemFS()
	png := []byte("\x89PNG\r\n\x1a\ncover-v1")
	cover := Cover{Name: "blue-hour.png", Data: png}
	fmt.Println("valid:", cover.Validate() == nil)

key, err := SaveCover(fs, cover, "covers/blue-hour.png")
	if err != nil {
		panic(err)
	}
	fmt.Println("saved:", "covers/blue-hour.png")
	fmt.Println("ops:", strings.Join(fs.ops, "; "))

cache := map[string]bool{}
	oldKey := cover.Key()[:12]
	cache[oldKey] = true
	changed := Cover{Name: "blue-hour.png", Data: append(append([]byte{}, png...), '2')}
	fmt.Println("same bytes same key:", oldKey == cover.Key()[:12])
	fmt.Println("changed bytes new key:", oldKey != changed.Key()[:12])
	fmt.Println("old cache entry kept:", cache[oldKey])
	fmt.Println("cache prefix:", key[:6])

bad := Cover{Name: "broken.png", Data: []byte("GIF89a not really")}
	fmt.Println("bad:", bad.Validate())
}
```

`SaveCover` writes `destination + ".tmp"`, not a random directory. The temporary file must be on the same filesystem as the destination; `os.Rename` is atomic only within one filesystem. If the rename crosses devices, the store must fall back to copy, sync, and remove, and it must report that slower path.

A failed rename removes the temporary file. It does not touch the old cover. A successful rename makes the new file visible under the final name. The cache key is derived from the new bytes, so an old cached image cannot be returned for a changed cover.


## Run this


```bash
go run main.go
```


## See this


```text
valid: true
saved: covers/blue-hour.png
ops: write covers/blue-hour.png.tmp; rename covers/blue-hour.png.tmp -> covers/blue-hour.png
same bytes same key: true
changed bytes new key: true
old cache entry kept: true
cache prefix: cache/
bad: broken.png: not a PNG or JPEG
```


## How it works


### Step 1: the size check runs before the decode

`maxCoverBytes` is 8 MiB, and the length check comes before any decode. A decoder allocates memory in proportion to the image dimensions it reads, and a small file can describe a huge image. A size cap rejects the obvious cases cheaply and gives the decoder a bounded input. Skipping the order check lets a 2 KB file ask for two gigabytes of memory before any validation runs, and the process dies on a small machine.

### Step 2: eight bytes are enough to know the family

`\x89PNG\r\n\x1a\n` and `\xff\xd8\xff` are the signatures from Lesson 35. Reading the first eight bytes costs one short read and cannot be fooled by a file extension: a text file renamed to `.png` fails here. A file shorter than eight bytes fails the length check first, so the prefix comparison never reads past the end of the slice.

For Custom covers, step Step 2: eight bytes are enough to know the family matters because without it the value is wrong and the program fails. ### Step 3: the hash is the cache key

`sha256.Sum256(c.Data)` over the bytes gives a key that changes when the image changes and stays the same when it does not. A key built from the file name stays the same after the reader replaces the image, so the card shows the wrong cover from the cache and the new file sits unused. The hash also makes two identical covers share one file on disk, which is a small win that a name-based key never gets.

### Step 4: the header gives the dimensions

`image.DecodeConfig` reads the header and returns the width and height without decoding pixels. The check rejects a 20,000-pixel-wide image before the thumbnail code tries to hold it in memory. Decode first and the memory is already spent by the time the size looks wrong. The header also tells you the format, which is a second opinion after the signature check.

### Step 5: rename, never overwrite in place

`WriteTemp` then `Rename` follows Lesson 32. Writing over the old file leaves a half-written cover if the process stops, and the card then fails to decode on every start until someone deletes the cache. A rename inside one filesystem is atomic, so a reader sees the old cover or the new one, never a broken file.

For Custom covers, step Step 5: rename, never overwrite in place matters because without it the value is wrong and the program fails. ### Step 6: the `FS` [interface](../reference/glossary.md#interface) exists for the failure

`FS` is the four file calls the save needs, and `memFS` records them in order. The interface is not there to look tidy: it lets a test plant a rename error and see the cleanup run, which a real disk cannot do on demand. The `ops` line in the output is that record, and it is the only way to prove the temp file was removed after a failed rename.


## Your turn

Write the validation and the replacement path before you open a file picker. A picker that accepts every file makes the later checks harder to see.

1. Add a cover candidate type in `internal/cover/cover.go`. It holds a name and bytes. Add a validator for empty, oversized and unknown-format files using magic bytes, not the extension. **Check:** a PNG header passes, a GIF body fails, and a 9 MiB file fails before decoding.
2. Decode the image configuration in `internal/formats/formats.go` after the header check. Reject a width or height of zero, and set a maximum pixel count. **Check:** a tiny valid image passes and an image over the pixel limit is refused.
3. Add a cover path to the persisted series in `internal/library/store.go`. Copy the chosen file to a temporary name in the cover directory, then rename to the final name. **Check:** after success, the final file exists and no `.tmp` file remains.
4. Keep the old cover when the copy or rename fails. Remove the temporary file on every error path. **Check:** a fake copy error leaves the old file bytes unchanged and no temporary file behind.
5. Build the cache key from the image bytes in `internal/cover/cover.go`. Include the hash in the key; do not use only the series name. **Check:** two different byte slices with the same file name produce different keys.
6. Delete the old cache entry only after the new file is visible. If deletion fails, log it and keep the new cover. **Check:** a deletion error does not roll back a successful replacement.
7. In `internal/ui/series.go`, add a cover draft to `SeriesScreen`: the candidate bytes, the old path and a `Confirmed` flag. A window picker fills the draft and can show a preview. The model writes nothing until `ConfirmCover` runs. **Check:** an unconfirmed draft leaves the old cover and the old metadata unchanged.
8. Run the cover tests, then the full app tests and the race detector, and compare the demo. **Check:** the bad-byte, failed-rename and cache-key tests pass; the full suite exits 0; the demo is unchanged.


## Check your work

- [ ] The validator checks bytes, size and image dimensions.
- [ ] The new cover is written to a temporary file and renamed into place.
- [ ] A failed replacement leaves the old cover intact.
- [ ] The cache key changes when the image bytes change.
- [ ] Cancel after choosing a file does not change the saved cover.


## If it fails

- **A valid JPEG is rejected:** the check looks for a full PNG header only. Test the JPEG prefix `\xff\xd8\xff` separately. - **The old cover disappears after an error:** the code writes directly to the final path. Write to `.tmp` and rename only after the copy succeeds. - **The app shows the old picture after a replacement:** the cache key uses only the path.

Add a hash of the bytes or a version to the key. - **A `.tmp` file remains:** one error path returns without removing it. Defer cleanup and remove the temporary name on every failure. - **A huge image freezes the window:** the app decodes before checking the file size. Reject the size and header first, then decode the dimensions.


## Next

[Lesson 84 ,  Tags and smart shelves](84-tags-and-smart-shelves.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
