# 11. Files

**Time:** 40 minutes.

A program that forgets everything when it stops is a demo. A reader must remember your library. The first step is a file: write text, read it back.

The app writes and reads its library file in `internal/library/store.go`.

## Type this

Replace `main.go` with this:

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

Run it:

```bash
go run .
```

You should see:

```text
Chapter 1: Arrival
```

A new file, `chapter.txt`, is now in `~/code/yomu`. Open it in your editor. It holds the same text.

## Why it works

```text
path := "chapter.txt"
```

A path is text. `"chapter.txt"` is a **relative path**: the file in the folder where you run the program. It is not the folder of `main.go`; it is the folder of the running process. Keep the terminal in `~/code/yomu`.

```text
os.WriteFile(path, []byte(text), 0o644)
```

`os.WriteFile` takes three things:

1. The path.
2. The **bytes** to write.
3. The permission bits.

A file holds bytes, not text. `[]byte(text)` converts the string to bytes. `string(data)` converts bytes back to text.

`0o644` is an **octal** number. It means: the owner can read and write; other users can read. `0o755` is for folders: the owner can read, write and enter. Windows ignores most of these bits, but the code still works. Use `0o644` for files.

```text
if err != nil {
	fmt.Println("write:", err)
	return
}
```

Writing can fail: a read-only folder, a full disk, a bad path. Go returns an error. Check it before you continue. `return` in `main` stops the program.

```text
data, err := os.ReadFile(path)
```

`ReadFile` returns the bytes and an error. Read the bytes into `data`. The program does not know the file is text; it only knows bytes.

`fmt.Print(string(data))` prints the text without adding another new line. The file already ends in `\n`.

## A missing file is not always an error

This experiment is meant to fail. Add these two lines for one run:

```text
data, err := os.ReadFile("missing.txt")
fmt.Println(len(data), err)
```

You should see `0 open missing.txt: no such file or directory`. **Check:** the length is `0` and the error says the file does not exist. A new reader has no library file yet, so the program must treat a missing file as "start empty," not as a crash. Lesson 12 checks the error with `os.IsNotExist` / `errors.Is`.

## Your turn

1. Change the text to two chapters, each on its own line. **Check:** the source string has two `\n` separators.
2. Write the file again. **Check:** the program exits `0` and `chapter.txt` exists.
3. Read it and print it. **Check:** the terminal prints both chapter lines and no extra blank line.

The `\n` is the new line. A second line is `"Chapter 1: Arrival\nChapter 2: The Long Road\n"`.

## Check

1. What is the difference between a string and a byte slice?
2. What does `0o644` mean?
3. Why must you check the error from `os.WriteFile`?

## Next

[Lesson 12 — JSON](12-json.md)
