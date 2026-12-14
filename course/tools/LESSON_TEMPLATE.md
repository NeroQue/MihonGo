# NN. Lesson title

**Time:** 00 min
**Builds on:** [Lesson 1 — The terminal](../book-1-go/01-terminal.md). You need: `Type`, `helper`, and the idea from that lesson.

## Type this

Explain the one idea before the code. Say what the program does and what the reader should notice. This is a complete lab program. In the app, the same code goes in `internal/...`.

```go
package main

import "fmt"

func main() {
	fmt.Println("one deterministic line")
}
```

## Run this

```bash
go run main.go
```

## See this

```text
one deterministic line
```

## Your turn

Make one small change at a time. Stop at each check before you start the next task.

1. Name one small change and the app file it belongs in. **Check:** a command or visible result proves the change happened.
2. Add the next piece and run it. **Check:** one exact output or test result.
3. Try the edge case the lesson named. **Check:** the error or output you should see.

Do not put a solution here. Name the API, the shape and the failure to watch for.

## Check your work

- [ ] One result you can see without reading the code again.
- [ ] One edge case that still behaves.
- [ ] One file or command is in the right place.

## If it fails

- **A specific error or blank result:** the exact line, flag or field to fix.
- **A second specific failure:** the beginner mistake and the fix.
- **A third specific failure:** the check to repeat after the fix.
