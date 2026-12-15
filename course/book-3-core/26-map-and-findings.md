# 26. Map the original and write findings

**Time:** 60 min
**Builds on:** [Lesson 25 ,  Build and run the original](25-read-the-original.md). You need: the cloned repository, a terminal in its folder, and `notes/build.md`.

## What you build

![26-map-and-findings](../images/26-map-and-findings.png)

You have a working reader on your machine and no idea how it is organised. That is normal. This lesson turns it into a list you can use: one line for each package, saying the one job it owns.

A **package** is a folder of Go files that compile together. The package name is the last part of its import path, so `internal/library` is the package `library`. A **map** here means a written list of packages, not the Go map type you will meet in Lesson 30.

You also write three findings. A **finding** is one sentence about a real problem in the original, tied to a file and a line. Findings are not complaints. They are the reasons your version will differ, and you will use them at the design review in Book 6.

The work happens in `~/code/mihongo-original`. Nothing in `course/app` changes. The reference app keeps its own layers under `internal/`, and you will compare jobs, not code.

Without this list, the next twelve lessons are a pile of files with no owners. A finding you cannot point at is a feeling, and a feeling fails at the design review in Book 6.

## Type this

The lab is two commands. `go list` answers which packages exist. `find` answers how much code each one holds. Run both before you open a file, or the folder names decide your map.

Two commands answer two questions. `go list ./...` asks the Go tool for the import path of every package under the current folder. The three dots mean this folder and every folder below it, so you do not name each one by hand. `find internal pkg -name '*.go'` lists the files instead, which shows how much code each folder holds.

Run both from `~/code/mihongo-original`, the clone from Lesson 25. They read the disk and nothing else, so they work with the network off. Copy the output into `notes/build.md` before you start the next step. That list becomes your map for the rest of Book 3.

```bash
cd ~/code/mihongo-original
go list ./...
find internal pkg -name '*.go' | sort
```

`go list ./...` prints the import path of every package. `find internal pkg -name '*.go'` lists the Go files in the two source folders, sorted, so the output is stable.

Read the package list as layers:

- `internal/library` loads folders and saves state.
- `internal/sources` talks to MangaDex and Comick.
- `internal/ui` draws the screens.
- `pkg/archive` and `pkg/image` read pages and covers.
- `cmd/mihongo` connects the parts. It has a Windows build tag, so `go list ./...` on Linux or macOS leaves it out.

## Run this

```bash
go list ./... | sed 's#github.com/NeroQue/MihonGo/##'
```

`sed` replaces text in a stream. Here it removes the module prefix, so the list fits on screen and you see only the package paths.

## See this

This is a sample. Your clone can list a few more packages.

```text
cmd/mihongo
internal/app
internal/config
internal/library
internal/reader
internal/sources
internal/sources/comick
internal/sources/core
internal/sources/mangadex
internal/ui
pkg/archive
pkg/file
pkg/image
```

The shape is what matters: one command, one UI, one library, three source packages and three helper packages.

## How it works

### Step 1: one import path per package

`go list ./...` reads `go.mod` for the module name, then walks the folders. Every folder with a `.go` file becomes a line. The prefix `github.com/NeroQue/MihonGo` is the module path, and `internal/app` is the package inside it.

The three dots are not a path. `./...` means the current folder and everything below it, so run it from the clone. Run it one folder up and Go answers `no Go files` or lists your own module, which looks like a broken clone and is only a wrong working folder.

### Step 2: `internal` is a fence

Go refuses an import of an `internal` package from outside the module. The original uses that fence on purpose: `internal/library` is not a public API, so it can change without breaking other people. `pkg` has no fence, which means those packages are meant to be reused.

The fence only works if you keep it. Copy a type out of `internal/` into your own code and you have frozen one version of it; import it from outside the module and Go stops with `use of internal package ... is not allowed`. That error means the fence did its job.

### Step 3: names tell you the job, files tell you the cost

A package name is a claim. `internal/library` claims to own the library. Open one file there and test the claim. If a file named `store.go` also draws widgets, the package has two jobs, and that is a finding, not a style opinion.

Test the claim with an import list, not with the folder name. A package whose files import `fyne` and also open files has a mixed job, whatever it is called. Write that in the map. The cost of a mixed package is a test that needs a window, and a window cannot run on the build machine.

### Step 4: the map is finished when every package has one line

Count the lines from `go list ./...` and count the lines in `notes/map.md`. The two numbers must match. A package you skipped is the one you will not understand when it fails, and the count is the only cheap proof that nothing is missing.

Read the map once from top to bottom. If two lines claim the same job, one package is misnamed or one job is split. That is the second finding, and it matters as much as a broken save.

### Step 5: a finding needs a file and a line

A finding has the form `F-01: internal/library/store.go:88: the save truncates the file before the write. Severity: high.` The file and line let another person check you. The severity says what breaks if nobody fixes it: data loss is high, a slow screen is low.

A line number that does not exist is worse than no line number, because the reader trusts it and finds nothing. Open the file before you write the number. `various` and `messy` are not findings: they cannot be fixed, so nobody can act on them.

## Your turn

Work in the clone. Do not edit the original code.

1. Run `pwd` and `git status`. **Check:** the path ends in `mihongo-original`, and Git reports a clean working tree.
2. Run `go list ./...` and `find internal pkg -name '*.go' | sort`. **Check:** you have one line per package, written down before you open any file.
3. Open three files from the list. In each, find one concrete fact: a type with two jobs, a save that can truncate, or an `init` that registers something. **Check:** each fact names a file and a line number you can point to.
4. Make `notes` and write `notes/map.md`, one line per package: its name and its one job. **Check:** every package from `go list ./...` has exactly one line.
5. Write `notes/audit.md` with three findings in the form `F-01: file:line: behavior. Severity: high.` **Check:** each finding names a file, a line and a severity, and none says "various" or "messy".

## Check your work

- [ ] `notes/map.md` has one line for every package in `go list ./...`.
- [ ] Each map line names one job, not a list of guesses.
- [ ] `notes/audit.md` has three findings, each with a file, a line and a severity.
- [ ] Both notes live in `~/code/mihongo-original/notes`, not in Yomu.

## If it fails

- **`go list` says `no Go files`:** you are in the wrong folder. Run `pwd`, then `cd ~/code/mihongo-original`.
- **A map line says `various`:** open the package and name its one main job. `various` is not a map.
- **A finding has no line number:** quote the function that proves it, then find the line. A feeling is not a finding.
- **The notes are in `~/code/yomu`:** move them into `notes/` inside the clone. Keep the two projects apart.

## Next

[Lesson 27 ,  Series and Chapter](27-series-and-chapter.md)
