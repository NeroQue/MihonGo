# 67. Version and build info

**Time:** 45 min
**Builds on:** [Lesson 66 ,  Package the app](66-package-app.md). You need: a working package, `cmd/yomu`, and the package path from `go.mod`.

A **version** is a promise. `MAJOR.MINOR.PATCH` tells a user what changed. A **build info** value tells you which commit and date produced the binary. Put both in one place, not in three files.

The **linker** is the last build step: it joins compiled packages into the binary. It can write a string into a package variable at build time with `-X`. The variable must be a `var`, not a `const`.

## What you build

![67-version-info](../images/67-version-info.png)

A bug report that says `latest version` cannot be checked. The binary has to say which build it is, and the answer must come from the build, not from a hand edit.

This lesson gives the app three package variables that a release can stamp: the version, the commit, the build date. About and the log at startup read them.

The app file is `internal/buildinfo/buildinfo.go`. The lab below is a short program that prints the three defaults.

## Type this

A program built from source has no version yet. Three package variables carry one. `Version` is the release name, `Commit` is the short hash of the code, and `Date` is the day the build ran. They start as `dev`, `none` and `unknown`, so a build with no stamp still says something true.

These three are `var`, not `const`, for one reason. The linker flag `-X` writes a string into a package variable after the code is compiled. A `const` is folded into the code before that step, so `-X` cannot reach it. This is one of the few places in the course where `var` is required.

Without a stamp, About says `dev` forever and a crash report cannot be tied to a commit. With a stamp, the value travels inside the binary, so a copy of the file carries its own version to any machine.

The program prints all three defaults. A second command after the output shows the release build that replaces them.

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

The default values are honest: this is a development build. A lab build replaces them with the lab's `main` variables:

```bash
go build -trimpath \
  -ldflags "-s -w \
    -X main.Version=1.0.0 \
    -X main.Commit=abc1234 \
    -X main.Date=2026-12-13" \
  -o dist/yomu main.go
```

In the app, build the real command with the full import path:

```bash
go build -trimpath -ldflags "-s -w \
  -X example.com/yomu/internal/buildinfo.Version=1.0.0 \
  -X example.com/yomu/internal/buildinfo.Commit=abc1234 \
  -X example.com/yomu/internal/buildinfo.Date=2026-12-13" \
  -o dist/yomu ./cmd/yomu
```

Run `./dist/yomu`; it must print `1.0.0`, not `dev`.

## How it works

### Step 1: package variables, not constants

`-X` can only set a string variable. A `const` is folded into the code at compile time, before the linker runs, so the flag is ignored and no error appears. If you change `var Version` to `const Version`, the release build prints `dev` and every test still passes. The build then has no way to tell a release from a working copy. The declaration is the whole feature here.

### Step 2: the default is a real value

`dev` is true for a build with no stamp. An empty string would leave the About screen blank, and a reader cannot tell a blank field from a broken screen. `none` for the commit says "this build is not from a commit" without a special case in the screen. Without those defaults, every reader of the value needs a nil check.

### Step 3: the flag needs the full import path

The flag is `-X example.com/yomu/internal/buildinfo.Version=1.2.0`. The path must match the module path in `go.mod` exactly. A short name such as `buildinfo.Version` is ignored without an error, and the binary quietly keeps `dev`. That silence is the cost: a wrong path looks like a successful release until someone reads the About screen. One typo cannot be seen until a user reads that screen, and by then the release is public.

### Step 4: one value, two readers

About and the log at startup read the same three variables. If the log says `dev` while About says `1.2.0`, one of the two was built or stamped separately. Two readers, one source: if the copies drift, the log is wrong and the report names a build nobody can find. A user with that report cannot get help, and the support thread starts with a version question instead of the bug.

### Step 5: the unstamped build is the control

Build again without the flags, and the binary must say `dev`. If it still shows the old version, `dist/yomu` was not replaced or a shell variable held the old flags. The failure looks like success, which is why the default value is part of the check. Run the plain build after every stamped one, and the two lines cannot both be stale. The number the program prints is the only proof either way.

### Step 6: the stamp travels with the binary

The `Version` value is written into the binary, not into a file the app reads at startup. The linker flag runs inside the build, so no file beside `dist/yomu` can disagree with it. A copy of the file therefore carries its version to any machine. A version read from a file beside the binary can be edited, lost or left behind, and the user then reports a version that never existed. The two files separate on the first copy, and support cannot match the report to a commit. The stamp in the binary also ties a crash report to a commit you can check out.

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

[Lesson 68 ,  Licences and changelog](68-licences-changelog.md)
