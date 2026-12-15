# 3. Your first program

**Time:** 30 minutes.
**Builds on:** [Lesson 2 ,  Install Go](02-install-go.md). You need: the `go` command and a module in `~/code/yomu`.

## What you build

![03-first-program](../images/03-first-program.png)

A Go program is a text file with a `.go` name. The computer cannot run that text. It needs a binary: a file of machine instructions the processor understands.

The `go` command does both jobs. `go run` compiles the text into a temporary binary and starts it. You see the output and nothing else.

You write the smallest program that prints a word. Then you build a binary you can keep and run again. The file is `main.go`. The reference app starts at `cmd/yomu/main.go` and uses the same three parts.

## Type this

Three parts make this program work, and each part has one job. `package main` tells Go that this file builds a program you can run. The `import` line asks for `fmt`, the formatting package that holds `Println`. `func main` is the entry point Go calls first, and its body holds the one action.

Type every character, including the braces. Go is strict about the shape of a file. A missing brace is a compile error, and the compiler names the line where the expectation broke.

Mind the tab before `fmt.Println`. `gofmt`, the formatter that ships with Go, indents with tabs, so an editor that inserts spaces will not match what the lesson shows.

Open your editor and make a new file called `main.go` inside `~/code/yomu`. Type exactly this, including the tab before `fmt`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Yomu")
}
```

Every Go file has the same order. The package name comes first. Imports come next. Then the declarations, which in this file means one function.

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
Yomu
```

## How it works

### Step 1: the package name

```text
package main
```

A **package** is a group of files that compile together. The name `main` is special. It tells Go to make an executable program instead of a library. A program without it cannot start.

Write any other name, such as `package yomu`, and `go run .` stops with `package command-line-arguments is not a main package`. The word `main` is the switch that turns a file into a program.

### Step 2: the import

```text
import "fmt"
```

`fmt` is a package from the Go standard library. The standard library ships with Go, so you did not install it. `fmt` formats text and writes it to the terminal. The name is short for format.

The quotes are part of the syntax. They say "this is a package path, not a name in this file". For Your first program, step Step 2: the import matters because without it the value is wrong and the program fails. ### Step 3: the function Go calls first

```go
func main() {
```

`func` starts a function. A **function** is a named block of code that does one job, and other code can run it by name.

`main` is the name Go looks for. A program with `package main` needs exactly one `func main`. Go runs it when the program starts and exits when it ends.

The empty parentheses mean the function takes no inputs. The brace `{` opens the body, and the matching `}` closes it.

### Step 4: the print

```go
fmt.Println("Yomu")
```

Read it from the dot outwards. `fmt` is the package. `Println` is a function inside it. The dot reaches into the package to use that function.

`"Yomu"` is an **argument**: a value you give to a function. The quotes make it a **string**, which is text. `Println` writes the text and moves to a new line.

The brackets belong to `Println`. Drop one and the compiler stops with `syntax error: unexpected newline, expecting comma or )`. That message points at the line after the mistake, so read the line above it too.

### Step 5: the dot on the command line

```bash
go run .
```

The dot means "the package in the current folder". Go reads every `.go` file there, compiles them, and runs the result.

Without the dot, `go run` expects a file name: `go run main.go`. Both work here. The dot keeps working when the folder grows to several files.

Run it from another folder and the dot means that folder instead. `go run .` then fails with `no Go files in ...`, because the current folder holds no `.go` file.

### Step 6: a binary you can keep

`go run` throws its binary away. To keep one:

```bash
go build -o yomu .
```

The `-o yomu` part names the output file. Run it with `./yomu` on macOS and Linux, or `.\yomu.exe` on Windows if you built with `-o yomu.exe`.

The binary does not need Go installed to run. It is the program.

`go run` and `go build` both need the folder to hold a `go.mod` file. That file comes from Lesson 2. Without it the tool answers `go: go.mod file not found in current directory or any parent directory`.

### Step 7: comments

A line that starts with `//` is a **comment**. Go ignores it. Use a comment to say why a line exists, not what it does. The code already says what it does.

A comment that explains what the line already says goes stale when the line changes. A comment that explains why, such as `// names the file the reader opens first`, stays true.

A stale comment is worse than no comment. It sends the next reader looking for behaviour that is gone, and nothing in the build can catch that mistake.

A stale comment costs the next reader time. The compiler cannot catch it, so it survives every build.

### Step 8: formatting

```bash
gofmt -w main.go
```

`gofmt` is the Go formatter. It fixes spaces, tabs and alignment to one standard. It does not change what the program does. Go programmers run it on every file, so every Go file in the world looks similar.

`-w` means "write the file". Without it, `gofmt` prints the fixed text and leaves the file alone. `gofmt -l main.go` prints the name only when the file needs a change.

## Your turn

1. Replace `"Yomu"` with your own name and run the program. **Check:** the terminal prints your name and no error.
2. Add a second `fmt.Println` that prints `a manga reader`, on its own line inside `main`. **Check:** the program prints two lines, the second one exactly `a manga reader`.
3. Run `gofmt -l main.go`. **Check:** it prints nothing, which means the file is already in the standard format.
4. Build a binary with `go build -o yomu .` and run it. **Check:** `./yomu` prints the same two lines as `go run .`.
5. Delete one closing quote in the second `Println` and run again. **Check:** the error names `main.go` and a line number; put the quote back.
6. Add a comment line above `fmt.Println` that starts with `//` and run the program. **Check:** the output does not change, because Go ignores the comment.

## Check your work

- [ ] `go run .` prints your name and then `a manga reader`.
- [ ] `./yomu` prints the same two lines as `go run .`.
- [ ] `gofmt -l main.go` prints nothing.
- [ ] You can name the entry point Go calls first, and the package that prints.

## If it fails

- **`syntax error: unexpected newline, expecting comma or )`:** a string is missing its closing quote, or a call is missing its closing parenthesis. Count the quotes on the line.
- **`expected declaration, found fmt`:** a statement sits outside `func main`. Every `fmt.Println` line goes between the braces of `main`.
- **`"fmt" imported and not used`:** the import is there but no code uses `fmt`. Add the `Println` call back or delete the import line.
- **`go: no Go files in /home/you/code/yomu`:** you are in the wrong folder or the file has another name. Run `pwd` and `ls`, then rename the file to `main.go`.
- **`permission denied` when you run `./yomu`:** the binary is not marked as runnable. Run `chmod +x yomu` and try again.
- **`'.' is not recognized` in PowerShell:** use `.\yomu.exe` instead of `./yomu`.

## Next

[Lesson 4 ,  Variables and types](04-variables-and-types.md)


## Try it

Change one value in the example and re-run. Notice what changes.
