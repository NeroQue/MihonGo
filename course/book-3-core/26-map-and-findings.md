# 26. Map the original and write findings

**Time:** 60 min
**Builds on:** [Lesson 25 — Build and run the original](25-read-the-original.md). You need: the cloned repo, a terminal in its folder, and your `notes/build.md`.

## Type this

A map is a list of packages and what each one owns. Start with the package list and the files. Run this in the clone from Lesson 25; the clone needs the network.

```bash
cd ~/code/mihongo-original
go list ./...
find internal pkg -name '*.go' | sort
```

Read the output as layers:

- `internal/library` loads folders and saves state.
- `internal/sources` talks to MangaDex and Comick.
- `internal/ui` draws the screens.
- `pkg/archive` and `pkg/image` read pages and covers.
- `cmd/mihongo` connects the parts.

The course app keeps the same library layer in `internal/library/store.go`. When your map reaches that layer, compare the jobs, not the code: the original loads folders and saves state; the reference app does the same behind its store type.

## Run this

```bash
go list ./... | sed 's#github.com/NeroQue/MihonGo/##'
```

`sed` removes the module prefix so the list fits on screen. The names are the map.

## See this

This is a sample; your clone can list a few more packages.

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

Your list can have a few more packages. The shape is what matters: a command, a UI, a library, sources and two helper folders.

## Your turn

Work in the cloned folder. Do not edit the original code.

1. Run `pwd` and `git status`. **Check:** the path ends in `mihongo-original` and Git reports the repository.
2. Run `go list ./...` and `find internal pkg -name '*.go' | sort`. **Check:** the package names match the layers above; write them down before you read files.
3. Open three files from the list. Find one fact in each: a type with two jobs, a write that can truncate, or an `init` registration. **Check:** each finding names a file and a line you can point to.
4. Run `mkdir -p notes`, then write `notes/map.md` with one line per package: its name and one job. Write `notes/audit.md` with three findings in the form `F-01: file: behavior. Severity: high.` **Check:** every package in `go list ./...` has one map line, and every finding has a severity.

## Check your work

- [ ] `notes/map.md` has one line for every package in `go list ./...`.
- [ ] Each map line says one job, not a list of guesses.
- [ ] `notes/audit.md` has three findings, each with a file and a severity.
- [ ] The notes are in `~/code/mihongo-original/notes`, not in Yomu.

## If it fails

- **`go list` says `no Go files`:** you are in the wrong folder. Run `pwd` and `cd ~/code/mihongo-original`.
- **A map line says `various`:** open the package and name its one main job. `various` is not a map.
- **A finding has no file:** quote the function or line that proves it. A feeling is not a finding.
- **The notes are in `~/code/yomu`:** move them into `notes/` inside the cloned original folder. Keep the two projects separate.
