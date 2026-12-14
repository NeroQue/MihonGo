# 70. Capstone

**Time:** 2 weeks
**Builds on:** [Lesson 69 — Release and checksums](69-release-checksums.md). You need: the release build, the CI matrix, and every quality gate from Lessons 63–69.

This is the proof. You will freeze the scope, triage the bugs, measure the app against the eight principles, give a ten-minute demo, and write what you learned.

**Triage** means putting each bug in order: fix now, fix before release, or record as a known limit. **Coverage** is the share of code lines a test run executes. Neither number is useful without the method beside it.

The first scorecard row inspects `internal/ui`; in the reference app that is `internal/ui/library.go` and `internal/ui/router.go`. The data behind those screens comes from `internal/library/store.go`.

The capstone is not a new feature. It is the app you can defend.

## Type this

Create the folder first with `mkdir -p docs`. Write this scorecard in `docs/SCORECARD.md`. Fill every result with a number and the machine you used.

```markdown
# Yomu v1 scorecard

Machine: <CPU, RAM, OS>

| Principle | How I measured it | Target | Result |
|---|---|---|---|
| Correct domain model | `if local != nil` branches in `internal/ui` | 0 | |
| Crash safety | `kill -9` during save, 20 times | 20/20 | |
| Thread correctness | `go test -race ./...` | clean | |
| Explicit wiring | `init()` calls in the app | 0 | |
| Responsive UI | cold start with 500 series | < 1 s | |
| Product depth | M5 checklist, one line each | all | |
| Testability | coverage per package | targets met | |
| Licence hygiene | `go list -m all` vs notices | 0 unexpected AGPL | |
```

A result without a method is not a result. "Fast" is a claim. "0.84 s cold start with 500 series on a 2020 laptop" is a measurement.

## Run this

These are your four capstone deliverables. If you have not written them yet, create the paths now; `touch` does not replace a file that already exists.

```bash
mkdir -p docs
touch docs/v1-scope.md docs/SCORECARD.md docs/QA.md docs/DESIGN-NOTES.md
ls docs/v1-scope.md docs/SCORECARD.md docs/QA.md docs/DESIGN-NOTES.md
```

An empty file passes this check but does not finish the capstone. Fill each file before the demo.

## See this

```text
docs/DESIGN-NOTES.md
docs/QA.md
docs/SCORECARD.md
docs/v1-scope.md
```

## Your turn

The demo is the proof, not a feature tour.

1. Write a ten-minute script with seven stops: empty library, CBZ, right-to-left reading, webtoon, search, offline download and kill-and-resume. **Check:** the script fits the time when you read it aloud.
2. Give the demo to one person who did not write the app. **Check:** they write one sentence for each stop in `docs/FAQ.md`, saying what that stop proved.
3. Write down the first question you could not answer. Add it to `docs/FAQ.md`. **Check:** the note contains the question and what you checked.
4. Fix the gap or write the limitation, without adding a feature to hide it. **Check:** the next demo can answer the question or state the limit plainly.

## Check your work

- [ ] The demo has seven stops and a time limit.
- [ ] The listener saw an empty library before any data.
- [ ] The kill-and-resume stop used a real restart.
- [ ] The first unanswered question is in `docs/FAQ.md`.

## If it fails

- **The demo runs long:** cut a feature stop; do not rush the important one.
- **The app crashes during the demo:** stop, save the log and fix the crash before you add polish.
- **You cannot answer a question:** write it down. Do not improvise a design claim.
- **You want to add a feature before the demo:** freeze the scope first; a hidden gap is not a fix.
