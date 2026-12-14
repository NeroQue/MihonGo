# 67. Version and build info

**Time:** 45 min
**Builds on:** [Lesson 66 — Package the app](66-package-app.md). You need: a working package, `cmd/yomu`, and the package path from `go.mod`.

A **version** is a promise. `MAJOR.MINOR.PATCH` tells a user what changed. A **build info** value tells you which commit and date produced the binary. Put both in one place, not in three files.

The **linker** is the last build step: it joins compiled packages into the binary. It can write a string into a package variable at build time with `-X`. The variable must be a `var`, not a `const`.

## Type this

This is a complete program. In the app, the same variables go in `internal/buildinfo/buildinfo.go`.

```go
package main

import "fmt"

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	fmt.Printf("version=%s commit=%s date=%s\n", Version, Commit, Date)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
version=dev commit=none date=unknown
```

The default values are honest: this is a development build. A release build replaces them:

```bash
go build -trimpath \
  -ldflags "-s -w \
    -X main.Version=1.0.0 \
    -X main.Commit=abc1234 \
    -X main.Date=2026-12-13" \
  -o dist/yomu main.go
```

In the app, use the full import path: `-X example.com/yomu/internal/buildinfo.Version=1.0.0`. Run `./dist/yomu`; it must print `1.0.0`, not `dev`.

## Your turn

Test the default build before the stamped build.

1. Add `internal/buildinfo` with `Version`, `Commit` and `Date`. Run the app without flags. **Check:** About and the startup log say `dev`.
2. Build with the three `-X` flags and run that binary. **Check:** About shows the version, commit and date you passed.
3. Build again without flags. **Check:** About returns to `dev`; a stale value means the flags were cached or copied.
4. Add the same three values to the startup log. **Check:** the log line matches About.

## Check your work

- [ ] The unstamped build says `dev`, not an empty string.
- [ ] The stamped build changes all three values.
- [ ] The stamp uses the full import path.
- [ ] About and the startup log agree.

## If it fails

- **The stamped build still says `dev`:** the `-X` path is wrong. It must be `module/internal/buildinfo.Version`.
- **Only one value changes:** check the other two `-X` flags for typos and spacing.
- **The date is empty:** pass a real string such as `2026-01-15`; an empty `-X` value is easy to miss.
- **A rebuild keeps the old version:** check the output path and run the new binary, not the old one.
