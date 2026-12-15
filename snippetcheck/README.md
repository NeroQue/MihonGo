# Snippet compile harness

This directory is **not** part of the course and not part of the app. It proves
that the Go in `course/` builds.

## What it does

1. `tools/extract.py` pulls every fenced `go` block out of `course/**/*.md` and
   classifies it:
   - `file` — parses as a Go file (variadic `...` is allowed);
   - `fyne` — uses Fyne packages, so it cannot compile without the Fyne module;
   - `body` — a statement fragment, not a file;
   - `sketch` — contains an elided body (`{ ... }`) or a placeholder `...`.
2. `tools/gen.py` writes one package per `file` block into `gen/`. It adds the
   imports the snippet omits and, for each unqualified name the snippet names,
   a `support.go` declaration from a neighbouring file (`Store`, `fileV1`, ...).
   Every such declaration must be defined in a course Go fence or listed as a
   learner-written helper. `tools/enumerate.py` enforces that rule.
3. `go build ./...` compiles the scaffold packages, every generated snippet and
   the small `domain`, `errs`, `natural`, `httpclient`, `sources` and `mangadex`
   packages used by the snippets.
4. `course/tools/check_lessons.py` is the core course check: 56 main-path
   lessons, the nine teaching sections, the 260-line limit, prerequisites,
   three or more numbered tasks per lesson with a non-empty `**Check:**` after
   every task, a `## Check your work` section with at least three boxes, and a
   `## If it fails` section with at least three lesson-specific bullets. It also
   rejects a repeated help section, checks 47 typed Go programs built and run
   with output match, checks 9 command/config lessons for shell syntax and workflow structure (the check prints `workflow YAML 2/2 structure only, not a full parse`), checks 80 core rows in
   each document, and resolves every local link. It builds and tests the 58-file
   reference app in `course/app`, resolves its 173 lesson file references and
   compares the app demo output. Book 9 adds 25 rows; the separate feature check
   verifies them.
5. `course/tools/check_improvements.py` checks the optional Book 9 track: 25
   feature lessons, six sections, at least five ordered tasks with a check for
   each, four boxes, four failure bullets, a unique help section, and one Go
   lab built and output-matched per lesson. It also checks the Book 9 README,
   the course map and the checklist rows. It prints `25/25` for each rule.
6. The old `tools/check_course.py` is a legacy deep-dive checker. Run it with
   `--skip-scaffold`: it checks links, anchors, template sections and F-IDs in
   the legacy modules, and does not require them to be linked from the main
   README.

## Reproduce

Go 1.23 or newer is required. In this workspace it is installed at
`$HOME/toolchain/go`.

```sh
export PATH="$HOME/toolchain/go/bin:$PATH"
cd snippetcheck
python3 tools/extract.py
python3 tools/gen.py
gofmt -w gen
go build ./...
cd ..
python3 course/tools/check_lessons.py
python3 course/tools/check_improvements.py
python3 course/tools/test_voice_rules.py
python3 snippetcheck/tools/check_course.py --skip-scaffold
```

A silent `go build` means success; check `echo $?` is `0`.

## Coverage

| Class | Count | Compiled? |
|---|---:|---|
| `file` snippets | 149 | 147 generated and compiled; 1 is a bare `//go:build` excerpt and 1 is a two-file library test run in its lesson module |
| reference app files | 58 | Yes — `go build ./...`, `go test ./...` and the demo in `course/app/demo.txt` |
| Fyne snippets | 59 | No — they need the Fyne module; running them needs a display. Out of scope for the harness |
| statement fragments | 15 | No — they are lines inside a function, not a file |
| elided sketches | 3 | No — they contain `{ ... }` or `...` placeholders by design |

The total is 226 snippets: 149 file, 59 Fyne, 15 statement fragments and 3
elided sketches. Of the file snippets, 147 generate a package and compile; the two-file library test is run in its lesson module.
Two multi-file Book 1 labs import `example.com/yomu/library`; the fixture module under `snippetcheck/example.com/yomu` supplies that package. The `package library` test is run in its lesson module, not as a standalone snippet.

The optional Book 9 adds 25 complete Go labs; all 25 build and run in the
separate improvement check.

The 59 Fyne blocks are listed in `manifest.json` (`"kind": "fyne"`). The skipped
build-tag excerpt is reported by `tools/gen.py`. The core path has 47 typed
labs; Book 9 adds 25, for 72 checked Type labs in total.

The eight Book 2 windows are not compiled by this harness. A separate check
confirmed that they type-check against Fyne 2.8.4 with `test.NewApp` and
`CGO_ENABLED=0`. The full window still needs a C toolchain, graphics headers and
a display, which this machine does not have. This is why the 59 Fyne blocks are
not in the compile count.

## Scaffold enumeration

`tools/enumerate.py` is the gate for the old deep-dive snippets. It does not apply to the new main-path labs: each lab is a complete `package main` with every type and helper in the same file. The archived deep dives live in `course/archive/deep-dives` and are not part of the course check. Regenerate this table with `python3 tools/enumerate.py --json`.

### Declarations added to snippet packages (`support.go`)

| Name | Kind | Packages | Course definition |
|---|---|---:|---|
| `Add.Registry` | method | 3 | course/archive/deep-dives/07-network-and-sources.md:243 |
| `All.Registry` | method | 3 | course/archive/deep-dives/07-network-and-sources.md:243 |
| `Chapter` | type | 4 | course/archive/deep-dives/03-architecture.md:60 |
| `ChapterID` | type | 12 | course/archive/deep-dives/03-architecture.md:60 |
| `Client` | type | 1 | course/archive/deep-dives/07-network-and-sources.md:48 |
| `Compare` | func | 1 | course/reference/fyne-cookbook.md:220 |
| `Config` | type | 1 | course/archive/deep-dives/05-storage-and-config.md:217 |
| `CoverRef` | type | 13 | course/archive/deep-dives/03-architecture.md:60 |
| `Direction` | type | 3 | course/archive/deep-dives/10-reader-engine.md:50 |
| `Downloads` | type | 1 | course/archive/deep-dives/05-storage-and-config.md:217 |
| `Emit.Events` | method | 1 | course/archive/deep-dives/03-architecture.md:279 |
| `Error.HTTPError` | method | 1 | course/archive/deep-dives/01-go-foundations.md:92, course/archive/deep-dives/07-network-and-sources.md:138 |
| `Events` | type | 1 | course/archive/deep-dives/03-architecture.md:279 |
| `Fit` | type | 4 | course/archive/deep-dives/10-reader-engine.md:50 |
| `FitCustom` | const | 4 | course/archive/deep-dives/10-reader-engine.md:50 |
| `FitHeight` | const | 4 | course/archive/deep-dives/10-reader-engine.md:50 |
| `FitOriginal` | const | 4 | course/archive/deep-dives/10-reader-engine.md:50 |
| `FitWidth` | const | 4 | course/archive/deep-dives/10-reader-engine.md:50 |
| `Flush.Store` | method | 2 | course/archive/deep-dives/05-storage-and-config.md:158 |
| `Get.Registry` | method | 3 | course/archive/deep-dives/07-network-and-sources.md:243 |
| `HTTPError` | type | 1 | course/archive/deep-dives/01-go-foundations.md:92, course/archive/deep-dives/07-network-and-sources.md:138 |
| `Kind` | type | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindCBZ` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindFolder` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindImage` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindPDF` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindRAR` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `KindUnknown` | const | 4 | course/archive/deep-dives/06-files-and-images.md:43 |
| `LTR` | const | 3 | course/archive/deep-dives/10-reader-engine.md:50 |
| `Next` | func | 1 | course/archive/deep-dives/10-reader-engine.md |
| `Origin` | type | 13 | course/archive/deep-dives/03-architecture.md:60 |
| `OriginLocal` | const | 13 | course/archive/deep-dives/03-architecture.md:60 |
| `OriginRemote` | const | 13 | course/archive/deep-dives/03-architecture.md:60 |
| `RTL` | const | 3 | course/archive/deep-dives/10-reader-engine.md:50 |
| `Reading` | type | 1 | course/archive/deep-dives/05-storage-and-config.md:217 |
| `Registry` | type | 3 | course/archive/deep-dives/07-network-and-sources.md:243 |
| `Repository` | type | 1 | course/archive/deep-dives/03-architecture.md:164 |
| `Search` | type | 3 | course/archive/deep-dives/07-network-and-sources.md:293 |
| `Series` | type | 14 | course/archive/deep-dives/03-architecture.md:60 |
| `SeriesID` | type | 18 | course/archive/deep-dives/03-architecture.md:60 |
| `Source` | type | 3 | course/archive/deep-dives/07-network-and-sources.md:25 |
| `State` | type | 1 | course/archive/deep-dives/10-reader-engine.md:50 |
| `Status` | type | 16 | course/archive/deep-dives/03-architecture.md:60 |
| `Store` | type | 5 | course/archive/deep-dives/05-storage-and-config.md:126 |
| `Subscribe.Events` | method | 1 | course/archive/deep-dives/03-architecture.md:279 |
| `Theme` | type | 1 | course/archive/deep-dives/05-storage-and-config.md:217, course/reference/fyne-cookbook.md:434 |
| `Webtoon` | const | 3 | course/archive/deep-dives/10-reader-engine.md:50 |
| `WriteAtomic` | func | 1 | course/reference/fyne-cookbook.md:282 |
| `ZoomAt` | func | 1 | course/archive/deep-dives/10-reader-engine.md |
| `backoff.Client` | method | 1 | course/archive/deep-dives/07-network-and-sources.md:48 |
| `chapterV1` | type | 6 | course/archive/deep-dives/05-storage-and-config.md:39 |
| `fileV1` | type | 6 | course/archive/deep-dives/01-go-foundations.md:241, course/archive/deep-dives/05-storage-and-config.md:39 |
| `fromV1` | func | 1 | course/archive/deep-dives/05-storage-and-config.md:39 |
| `imageKind` | func | 1 | course/archive/deep-dives/06-files-and-images.md:43 |
| `isImageName` | func | 1 | course/archive/deep-dives/06-files-and-images.md:43 |
| `isJunk` | func | 1 | course/archive/deep-dives/06-files-and-images.md:43 |
| `progressV1` | type | 6 | course/archive/deep-dives/05-storage-and-config.md:39 |
| `retryAfter` | func | 1 | course/archive/deep-dives/07-network-and-sources.md:138 |
| `retryable` | func | 1 | course/archive/deep-dives/07-network-and-sources.md:138 |
| `seriesV1` | type | 6 | course/archive/deep-dives/01-go-foundations.md:241, course/archive/deep-dives/05-storage-and-config.md:39 |
| `sniffZip` | func | 1 | course/archive/deep-dives/06-files-and-images.md:43 |

### Scaffold package exports used by snippets

| Name | Course definition |
|---|---|
| `domain.Chapter` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.ChapterID` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.Event` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.Page` | course/archive/deep-dives/03-architecture.md:143 |
| `domain.PageRef` | course/archive/deep-dives/04-domain-model.md:115 |
| `domain.ParseChapterNumber` | course/archive/deep-dives/04-domain-model.md:101 |
| `domain.Progress` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.Series` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.SeriesID` | course/archive/deep-dives/03-architecture.md:60 |
| `domain.SourceInfo` | course/archive/deep-dives/03-architecture.md:143 |
| `errs.ErrNotFound` | course/archive/deep-dives/01-go-foundations.md:109 |
| `errs.ErrUnsupported` | course/archive/deep-dives/01-go-foundations.md:109 |
| `httpclient.New` | course/archive/deep-dives/07-network-and-sources.md:48 |
| `mangadex.New` | course/archive/deep-dives/07-network-and-sources.md |
| `natural.Compare` | course/reference/fyne-cookbook.md:220 |
| `natural.Less` | course/reference/fyne-cookbook.md:270 |

### Learner-written helpers

These are not defined in the course by design. The course says "You write this" and gives the contract; the harness stub only lets the test compile.

| Name | Where the course asks for it |
|---|---|
| `Next` | course/archive/deep-dives/10-reader-engine.md |
| `ZoomAt` | course/archive/deep-dives/10-reader-engine.md |
| `mangadex.New` | course/archive/deep-dives/07-network-and-sources.md |

Support names: **61**; qualified scaffold exports used: **16**; missing: **0**; support.go mismatches: **0**.

### Guardrails

The legacy deep-dive checker had four deliberate failure cases in an earlier pass. It is not part of the current course check. The single check in `course/tools/check_lessons.py` fails, with the lesson named, on a missing section, an out-of-order section, fewer than three ordered tasks, a task without a non-empty `**Check:**`, a missing or duplicated `## Check your work` or `## If it fails`, fewer than three checkboxes or failure bullets, a repeated help section, a lesson over 260 lines, a wrong output, a missing app file, or a document row that disagrees with the manifest.

## Notes

- `golang.org/x/image` is required by the image-decoder registration snippet.
- The generated `gen/`, `blocks/` and `manifest.json` are evidence, not source.
- If a course snippet changes, rerun the four commands above. A compile failure
  names the block id and the course file; fix the course, not the harness.
