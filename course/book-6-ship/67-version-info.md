# 67. Version and build info

**Time:** 45 min
**Builds on:** [Lesson 66 — Package the app](66-package-app.md). You need: a working package, `cmd/yomu`, and the package path from `go.mod`.

A **version** is a promise. `MAJOR.MINOR.PATCH` tells a user what changed. A **build info** value tells you which commit and date produced the binary. Put both in one place, not in three files.

The **linker** is the last build step: it joins compiled packages into the binary. It can write a string into a package variable at build time with `-X`. The variable must be a `var`, not a `const`.

## What you build

A bug report that says "latest version" cannot be checked. The app needs to say which build it is, and that value must change with the build, not with a hand edit.

Three package variables hold the answer: `Version`, `Commit` and `Date`. They start as `dev`, `none` and `unknown`, so a build from source still says something true. The release build sets them with `-ldflags -X`, which writes a string into a package variable at link time.

The lab prints the three defaults. The app shows the same values in About and in the startup log. The app file is `internal/buildinfo/buildinfo.go`.

## Type this

A bug report that says `latest version` cannot be checked. The binary has to say which build it is, and that answer must come from the build, not from a hand edit.

Three variables carry the answer. `Version` is the release name, `Commit` is the short hash of the code, and `Date` is the day the build was made. They start as `dev`, `none` and `unknown`, so a build straight from source still says something true.

`-X` writes a string into a package variable while the linker runs. A `const` is folded into the code before that step, so `-X` cannot touch it. This is one of the few places where `var` is required rather than chosen.

The lab prints the three defaults.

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

## How it works

### Step 1: package variables, not constants

`-X` can only set a `string` variable. A `const` is folded into the code at compile time and cannot be replaced by the linker. This is the one place in the course where `var` is required rather than chosen.

### Step 2: the default is a real value

`"dev"` is true for a build that has no stamp. An empty string would show a blank line in About, and a reader cannot tell a blank from a broken screen. `"none"` for the commit says "this build is not from a commit" without a special case in the screen.

### Step 3: `-X` needs the full import path

The flag is `-X example.com/yomu/internal/buildinfo.Version=1.2.0`. The path must match the module path in `go.mod` exactly. A short name such as `buildinfo.Version` is ignored without an error, and the binary quietly keeps `dev`.

### Step 4: the same values feed two places

About and the startup log read the same three variables. A release where About says `1.2.0` and the log says `dev` means one of them was built or stamped separately. One source, two readers.

### Step 5: an unstamped build is the test

Building again without the flags must return `dev`. If it still shows the old version, the command was cached in a shell variable or the binary in `dist/` was not rebuilt. Task 3 is the check that keeps a release honest.

### Step 6: the version travels with the build

The stamp is not a file the app reads at startup. It is written into the binary, so a copy of the file carries its own version to any machine. That is why the release workflow in Lesson 69 passes the tag name and the commit hash at build time. A version read from a file next to the binary can be edited, lost or left behind, and the user then reports a version that never existed. The stamp is also the one value that ties a crash report to a commit you can check out, and a commit to the release notes that describe it.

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

## Next

[Lesson 68 — Licences and changelog](68-licences-changelog.md)
