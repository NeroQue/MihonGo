# NN. Lesson title

**Time:** 00 min
**Builds on:** the lesson before this one by number and title, with the two things this lesson uses.

## What you build

Three or four short paragraphs. Start from what the reader already has. Say
what is missing, what this lesson adds, and which app file grows. Use plain
words for the problem before you use the name of the solution.

## Type this

Explain the one new idea, in the order the reader will meet it. Then one
complete program. It must run as `go run main.go` and print exactly what
`## See this` shows. Use only Go that an earlier lesson taught.

```go
package main

import "fmt"

func main() {
	fmt.Println("one line")
}
```

## Run this

```bash
go run main.go
```

## See this

```text
one line
```

## How it works

Walk through the program in reading order. Break it into three to six named
steps with `###` headings. For each step: the lines, the reason they exist,
and the mistake a beginner makes there. Small `go` fragments are allowed, as
long as they are valid inside a function body.

### Step 1: what it does

### Step 2: the next piece

## Your turn

At least three numbered tasks, one change each. No code block. Name the type,
the field, the function and the app file. Every task ends with its own check.

1. One change in one app file. **Check:** an output or test result that proves it.
2. The next piece. **Check:** one exact count or line.
3. The edge case this lesson named. **Check:** the error or output you should see.

## Check your work

- [ ] One result the reader can see without reading the code again.
- [ ] One edge case that still behaves.
- [ ] One file in the right place with the right contents.

## If it fails

- **The real error text:** the cause and the exact fix.
- **A wrong number or blank line:** the field or tag that does not match.
- **A test that passes when it should not:** the assertion to tighten.

## Next

The next lesson, by number and title.
