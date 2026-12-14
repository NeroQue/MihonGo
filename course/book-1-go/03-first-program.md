# 3. Your first program

**Time:** 30 minutes.

A Go program is one or more text files. The computer cannot run the text directly. The Go compiler turns it into a binary file first.

You will write the smallest program that prints a line.

The reference app's entry point is `cmd/yomu/main.go`; it has the same `package main` and `func main` shape.

## Type this

Open your editor. Make a file called `main.go` inside `~/code/yomu`. Type exactly this:

```go
package main

import "fmt"

func main() {
	fmt.Println("Yomu")
}
```

Save the file.

## Run it

In the terminal, go to the folder and run:

```bash
cd ~/code/yomu
go run .
```

The dot means "the package in this folder". You should see:

```text
Yomu
```

That is a real program. It ran on your computer, not in a browser.

## Build it

`go run` compiles and runs in one step. It does not leave a binary. To make a binary you can run again later:

```bash
go build -o yomu .
```

On Windows:

```bash
go build -o yomu.exe .
```

Run the binary:

```bash
./yomu
```

On Windows:

```powershell
.\yomu.exe
```

The output is the same. The file `yomu` (or `yomu.exe`) is your program.

## Why it works

```text
package main
```

Every Go file starts with a package name. `main` is special: it makes an executable program. Other package names make libraries.

```text
import "fmt"
```

`fmt` is a package in the standard library. It formats and prints text. You will use it in almost every lesson.

```text
func main() {
```

`func` starts a function. `main` is the function Go calls first. A program with `package main` must have exactly one `func main`.

```text
	fmt.Println("Yomu")
```

`Println` prints its arguments and moves to a new line. The dot means "the `Println` function inside the `fmt` package".

The braces `{` and `}` mark the start and end of the function body. The tab before `fmt.Println` is indentation. Go does not need it, but every Go programmer uses it. `gofmt` will fix it for you.

## Format the file

Run:

```bash
gofmt -w main.go
```

`gofmt` is the Go formatter. It changes spacing and indentation to the standard style. It does not change what the program does. Run it after every file you write.

## Your turn

1. Change `"Yomu"` to your own name. Run `go run .`. **Check:** the terminal prints your name.
2. Add a second `Println` call that prints `a manga reader`. **Check:** `main` now has two `Println` calls inside its braces.
3. Run it again. **Check:** the terminal prints two lines, and the second is `a manga reader`.

If you see `syntax error`, check the quotes and the braces. Every opening `{` needs a closing `}`. Every string needs two double quotes.

## Check

1. What does `package main` mean?
2. What is the difference between `go run .` and `go build`?
3. Which command formats a Go file?

## Next

[Lesson 4 — Variables and types](04-variables-and-types.md)
