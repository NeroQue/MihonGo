# 11. Files

**Time:** 40 minutes.
**Builds on:** [Lesson 10 ,  Packages](10-packages.md). You need: the `library` package with `Chapter` and `Series`, and a `main.go` that imports it.

## What you build

![11-files](../images/11-files.png)

Close the program and everything it held is gone. A reader who adds a series, closes the window and opens it again must find the series there.

Memory cannot do that. A **file** can. A file is a named block of bytes on the disk, and it survives the program that wrote it.

This lesson writes one line of text to a file and reads it back. Book 3 stores the whole library the same way, in `internal/library/store.go`, which calls `os.WriteFile` and `os.ReadFile` on a path from Lesson 33.

## Type this

`os.WriteFile` takes three arguments: the path, the bytes and the permission. The bytes come from `[]byte(text)`, a conversion from text to the raw bytes a file holds. `0o644` gives the owner read and write, and everyone else read.

A bare name like `chapter.txt` means the folder you ran the command from, so the file appears next to `main.go`. Change directory and the same program writes somewhere else.

Every file call can fail, and each one returns an error you must check. `os.ReadFile` on a missing file hands back the error instead of crashing, so the program can print a message and keep going.

A file also outlives the program. That makes it the only place a library can live between runs, and it makes the path, the permission and the error the three things worth getting right now.

Replace `main.go` with this program:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	path := "chapter.txt"
	text := "Chapter 1: Arrival\n"

	err := os.WriteFile(path, []byte(text), 0o644)
	if err != nil {
		fmt.Println("write:", err)
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	fmt.Print(string(data))
}
```

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
Chapter 1: Arrival
```

A new file called `chapter.txt` sits next to `main.go`. Open it in your editor. It holds the same line.

## How it works

### Step 1: the path is where you stand

```text
path := "chapter.txt"
```

This is a **relative path**: a file in the folder where you started the program. It is not the folder that holds `main.go`.

Go looks for the file in the **working directory**, the folder your terminal is in when you type `go run .`. Keep the terminal in `~/code/yomu`. Run the program from your home folder and `chapter.txt` appears there instead, with no error to warn you.

An **absolute path** names the whole way from the disk root, such as `/home/you/code/yomu/chapter.txt`. The store uses one of those, built from your settings folder, because a user runs the app from a shortcut with no useful working directory.

### Step 2: a file holds bytes, not text

`os.WriteFile` wants bytes. `[]byte(text)` converts the string into a slice of bytes, one per character for plain ASCII. `string(data)` converts the other way.

The types force the step and that is useful. A file has no idea whether its bytes are text, JSON or a PNG image. `os.ReadFile` returns `[]byte` every time, and the program decides what the bytes mean. Lesson 12 decides they are JSON.

Pass the string straight in and the program does not compile: `cannot use text (variable of type string) as []byte value`. The conversion is the compiler asking you to say that this text is the content of the file.

### Step 3: the third argument is a permission

```text
os.WriteFile(path, []byte(text), 0o644)
```

`0o644` is an **octal** number, a base-8 way to write three permission groups: owner, group, everyone. `6` is read and write. `4` is read only. So the owner can read and write this file, and other users can read it.

Folders use `0o755`, where the `5` adds the right to enter the folder. Windows ignores most of these bits; the call still works. Use `0o644` for files and stop thinking about it until Book 6 packages the app.

### Step 4: every write can fail

```text
if err != nil {
	fmt.Println("write:", err)
	return
}
```

A write fails when the folder is read-only, the disk is full, or the path points at a folder that does not exist. Go does not panic. It returns an `error` value, and the program keeps going unless you stop it.

`return` inside `main` ends the program. That is the point: without it, the next line reads a file that was never written and the terminal shows a second, confusing error.

The `"write:"` prefix is a label for the reader of the output. Without it, two different errors look alike.

### Step 5: reading it back

```text
data, err := os.ReadFile(path)
```

`ReadFile` returns the bytes and an error. It reads the whole file into memory in one call. That is fine for a library file of a few megabytes and wrong for a video.

`fmt.Print(string(data))` writes the text with no extra newline. The file already ends with `\n` from the string you wrote. `fmt.Println` would add a second newline and leave a blank line at the end.

### Step 6: a missing file is a value, not a crash

Add these two lines at the end of `main` and run it once:

```text
missing, err := os.ReadFile("missing.txt")
fmt.Println(len(missing), err)
```

```text
0 open missing.txt: no such file or directory
```

The length is `0` and the error says the file is not there. On Windows the tail of the message reads `The system cannot find the file specified.`; the shape is the same.

This matters for the first run of the reader. There is no library file yet, and that is normal, not an error to show the user. The store in Book 3 checks `errors.Is(err, os.ErrNotExist)` and starts with an empty library when it is true.

## Your turn

1. Change the text to two chapters, each ending in `\n`. **Check:** the terminal prints two lines and no blank line after them.
2. Write the file twice in one run, the second time with different text. **Check:** `chapter.txt` holds the second text, because a write replaces the whole file.
3. Point the read at `missing.txt` instead of `path`. **Check:** the program prints `read: open missing.txt: no such file or directory` and does not crash.
4. Write to `data/chapter.txt` when the folder `data` does not exist. **Check:** the program prints `write: open data/chapter.txt: no such file or directory` and never reaches the read.

## Check your work

- [ ] `chapter.txt` exists, and its content matches the string in the program byte for byte.
- [ ] The terminal shows one line, not two.
- [ ] Both writes and reads check `err` before they use the result.
- [ ] The failed write stops the program before the read runs.

## If it fails

- **`write: open chapter.txt: permission denied`:** the folder is read-only, or another program holds the file. Write to your home folder to prove the code is fine.
- **A blank line after the text:** the string and `fmt.Println` both add a newline. Use `fmt.Print` or drop `\n` from the string.
- **`data/chapter.txt` not found:** `os.WriteFile` does not make folders. Create them with `os.MkdirAll` first.
- **`no new variables on left side of :=`:** both names on the left already exist in this function. Use `=` for the second assignment, or a new name.
- **The file appears somewhere else:** the path is relative to the working directory. Run `pwd` in the terminal and check where you are.

## Next

[Lesson 12 ,  JSON](12-json.md)


## Try it

Change one value in the example and re-run. Notice what changes.
