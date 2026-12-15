# 70. Capstone

**Time:** 2 weeks
**Builds on:** [Lesson 69 ,  Release and checksums](69-release-checksums.md). You need: the release build, the CI matrix, and every quality gate from Lessons 63–69.

This is the proof. You will freeze the scope, triage the bugs, measure the app against the eight principles, give a ten-minute demo, and write what you learned.

**Triage** means putting each bug in order: fix now, fix before release, or record as a known limit. **Coverage** is the share of code lines a test run executes. Neither number is useful without the method beside it.

The first scorecard row inspects `internal/ui`; in the reference app that is `internal/ui/library.go` and `internal/ui/router.go`. The data behind those screens comes from `internal/library/store.go`.

The capstone is not a new feature. It is the app you can defend.

## What you build

![70-capstone](../images/70-capstone.png)

The app works and the lessons are behind you. A capstone asks you to prove it to another person in ten minutes, without a tour of the code.

A **demo script** is seven stops with one sentence each. Each stop shows one promise the app makes: an empty library, a `.[cbz](../reference/glossary.md#cbz)`, right-to-left reading, a webtoon, a search, an offline chapter and a kill-and-resume. A **scope document** says what version 1 does not do, and a **scorecard** says how you know each promise holds.

The lab creates the four documents. The work is the demo, the person who watches it, and the first question you cannot answer. That question is the most valuable output of the lesson.

## Type this

The scorecard has four columns, and the second one carries the weight. `Principle` names a promise the app makes. `How I measured it` names the command or the action that tests the promise. `Target` is the number you chose before you ran it. `Result` is what happened.

A row with an empty method is a wish. `Fast` cannot be checked by another person. `0.84 s cold start with 500 series` can. Write the machine in the heading, because a time from one laptop means nothing on another.

The other three documents answer questions the demo cannot. The scope says what version 1 refuses to do, the QA file holds what a stranger asked, and the design notes say why a choice was made.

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

## How it works

### Step 1: seven stops, ten minutes

Seven stops at roughly eighty seconds each fills the time. A demo with fifteen stops runs long, and the last four get skipped by the person watching. `docs/DESIGN-NOTES.md` holds the seven promise sentences; each one is a promise the app keeps, not a feature it has. "Opens a local folder as covers" is a promise. "Has a grid" is a feature, and nobody can judge it.

### Step 2: a stranger watches

One person who did not write the app watches and writes one sentence per stop saying what it proved. Their sentence is the honest version of your intent. When they write "it opened a folder" for the stop you meant as "it remembers the folder", the demo is missing a restart, and the note in `docs/QA.md` is the evidence. A listener who cannot say what a stop proved has seen a feature, not a promise.

### Step 3: the first unanswered question is the gap

Write down the first question you could not answer, in the words it was asked. Do not answer it from memory after the demo; that answer is a guess with a confident tone. The question names a real gap, and the gap goes into `docs/v1-scope.md` or into a fix before the next demo. A guess written down later cannot be checked, and it looks like a decision the next demo repeats.

### Step 4: a limitation is a sentence, not a feature

If version 1 does not merge duplicate series, write that sentence in `docs/v1-scope.md`. Adding a half-built merge to hide the gap creates a second problem and hides the first. The scope document exists so a limitation is a decision a reader can find, not a surprise in the middle of the demo. For Capstone, step Step 4: a limitation is a sentence, not a feature matters because without it the value is wrong and the program fails. ### Step 5: the scorecard is the check

`docs/SCORECARD.md` lists each promise and the evidence for it: a test name, a command, the number it printed. `go test -race ./...` is evidence; "feels fast" is not. A promise with no evidence is a wish, and the scorecard turns the demo into a list you can run again after the next change. A reader who repeats the command gets the same answer, or finds the change that moved it. A row with no command cannot be repeated by anyone else, so it proves nothing.

## Your turn

The demo is the proof, not a feature tour.

1. Write a ten-minute script with seven stops: empty library, CBZ, right-to-left reading, webtoon, search, offline download and kill-and-resume. **Check:** the script fits the time when you read it aloud.
2. Give the demo to one person who did not write the app. **Check:** they write one sentence for each stop in `docs/QA.md`, saying what that stop proved.
3. Write down the first question you could not answer. Add it to `docs/QA.md`. **Check:** the note contains the question and what you checked.
4. Fix the gap or write the limitation, without adding a feature to hide it. **Check:** the next demo can answer the question or state the limit plainly.

## Check your work

- [ ] The demo has seven stops and a time limit.
- [ ] The listener saw an empty library before any data.
- [ ] The kill-and-resume stop used a real restart.
- [ ] The first unanswered question is in `docs/QA.md`.

## If it fails

- **The demo runs long:** cut a feature stop; do not rush the important one.
- **The app crashes during the demo:** stop, save the log and fix the crash before you add polish.
- **You cannot answer a question:** write it down. Do not improvise a design claim.
- **You want to add a feature before the demo:** freeze the scope first; a hidden gap is not a fix.

## Next

[Lesson 71 ,  The extension manifest](../book-7-extend/71-extension-manifest.md)
