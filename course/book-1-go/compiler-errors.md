# Reading Go compiler errors

**Time:** 30 min

This is an extra lesson for Book 1. Read it the first time `go build` prints an error. You will meet these errors again, so learn the shape now.

## What you build

A small habit: read the first error, fix one thing, rebuild.

## Type this

Go reports an error with a file, a line, a column and a message:

```
./main.go:8:14: undefined: total
```

The first number is the line. The second is the column, counting from 1. The message names the problem. Read them in that order: file, line, column, message.

This program has four common errors. Read each one, fix it, and rebuild.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("notes.txt")
	if err != nil {
		fmt.Println("read failed:", err)
		return
	}
	total := len(data)
	fmt.Println("bytes:", total)
	fmt.Println("half:", total/2)
}
```

Run it once. It builds and prints the byte count. Now introduce one error at a time and watch the message.

## Run this

```
printf 'hello' > notes.txt
go run main.go
```

## See this

```
bytes: 5
half: 2
```

## How it works

### Error 1: `undefined: X`

```
./main.go:10:2: undefined: totl
```

The name `totl` does not exist in this scope. Check spelling first. Capitalization matters: `Total` and `total` are different names. If the name is in another package, you forgot the import or the package prefix.

Fix: rename to `total`.

### Error 2: `cannot use X as type Y`

```
./main.go:11:20: cannot use "5" (untyped string constant) as int value in argument to fmt.Println
```

The function expected an `int` and got a string. Go does not convert types for you, not even between `int` and `int64`.

Fix: convert with `strconv.Atoi`, or change the value to an integer.

### Error 3: `imported and not used`

```
./main.go:4:2: "os" imported and not used
```

You imported a package and did not use it. Go treats an unused import as an error, not a warning.

Fix: remove the import, or use it.

### Error 4: `missing return at end of function`

```
./main.go:9:1: missing return at end of function
```

The function promised a return value and one path does not return. Go checks every path, including the error path.

Fix: add the missing `return`, or change the return type.

### Error 5: `declared and not used`

```
./main.go:8:2: declared and not used: data
```

A local variable was created and never read. Go refuses to compile it. This catches typos where you meant to use a value.

Fix: use the variable, or remove it. If you need to keep it for debugging, assign to `_`.

### Reading order

1. Fix the first error only.
2. Rebuild. Many later errors are cascades of the first.
3. Repeat until `go build` prints nothing.

Do not fix three errors at once. The second fix may be wrong once the first is fixed.

## Your turn

1. Delete the `return` after the error print. **Check:** `go build` reports `missing return at end of function`.
2. Add an unused import, `strconv`. **Check:** the build reports `imported and not used`.
3. Rename `total` to `totl` in one place. **Check:** the build reports `undefined: totl`.
4. Fix all three. **Check:** `go build` prints nothing and `go run main.go` prints the byte count.

## Check your work

- [ ] You can name the file and line of the last error you fixed.
- [ ] You fixed one error per rebuild.
- [ ] `go vet ./...` prints nothing after the fix.

## If it fails

- **The error points at the wrong line:** Go reports where it noticed the problem. Look a few lines above.
- **Too many errors at once:** fix the first one and rebuild. The rest often vanish.
- **`undefined: X` but X exists:** check the package prefix. `fmt.Println` needs `fmt`, not `Println`.
- **The column is 1 and the message is vague:** the error is at the start of the line. Check the keyword, such as `func` or `package`.

## Next

[Lesson 4 — Variables and types](04-variables-and-types.md)