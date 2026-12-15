# Start here

This course has 80 lessons in the core path, plus 25 optional improvement labs. You write every line of Yomu. The lessons do not paste a finished app into your folder.

## The first hour

1. Read [Lesson 1 — The terminal](book-1-go/01-terminal.md).
2. Install Go with [Lesson 2](book-1-go/02-install-go.md).
3. Type the first program and run it. Do not read ahead.

## Get the course files

The lessons and the reference app live in one repository. Clone it before Lesson 1:

```bash
git clone https://github.com/NeroQue/MihonGo.git
cd MihonGo
```

The repository is private. Sign in to GitHub if the command asks for a username. The app needs Go 1.23 or newer; Lesson 2 installs Go and checks the version.

Check the reference app builds and shows its demo:

```bash
cd course/app
go build ./...
go test ./...
go run ./cmd/yomu
```

The last command prints the demo. Compare it with `demo.txt` in that folder; every line must match. This output uses a fake engine, so you need no Java yet. Book 7 adds the real engine.

Everything you write yourself still goes in `~/code/yomu`, as Lesson 1 says. `course/app` is the reference copy you read when a lesson is unclear.

## How to read a lesson

1. Read the whole lesson once without typing.
2. Open the app file the lesson names. Read it; do not copy it.
3. Type the **Type this** program in a scratch folder. Run it and compare **See this**.
4. Work through **Your turn** in order. If a task names a file under a new `internal/` folder, make that folder first with `mkdir -p`. The task names the file, says which package line it starts with, and says which lab code to move into it. Stop at each `**Check:**` before you start the next task. If a check fails, use **If it fails** for that task.
5. Put the change in your app. Run it. Tick the **Check your work** boxes and one line in the [checklist](progress/checklist.md).

The Type this program is a lab. It runs alone. The app file is the real owner. The reference app in `course/app` is not your solution; use it only when a lesson is unclear.

## When you are stuck

1. Read the last line of the error first.
2. Print the value just before the line that failed.
3. Make the smallest program that still shows the problem.
4. Change one thing, then run again.
5. After 45 minutes, write three lines: what you tried, what you expected, what happened. Take a break.
6. Ask for help with those three lines, the exact error and the code.

## The map

| Book | Lessons | Lesson time |
|---|---|---|
| 1. Go from zero | 1–16 | 9.9 h |
| 2. Fyne from zero | 17–24 | 5.8 h |
| 3. The reader's core | 25–36 | 13.5 h |
| 4. Sources and speed | 37–46 | 11.0 h |
| 5. The product | 47–62 | 16.5 h |
| 6. Ship it | 63–70 | 7.3 h + 2 weeks |
| 7. Extend it | 71–75 | 5.3 h |
| 8. Measure it | 76–80 | 5.5 h |
| 9. Make it better (optional) | 81–105 | 28.8 h |

The typed core lessons total 74.7 hours. The optional Book 9 adds 28.8 hours. The capstone adds two weeks. At three 75-minute sessions a week, the core takes about 20 weeks, plus the capstone.

Books 7 and 8 are the after-capstone product pass. Book 7 adds real Mihon extensions through a Java engine, then a theme pass. Book 8 adds reading statistics, source health, and the wiring that makes the manager and theme drive the screens. Do them after you can defend the app.

Book 9 is optional. It adds 25 product features, one lesson each. Start it only after Book 8 or the capstone, and keep each feature in its own commit.

## What to keep

- One folder: `~/code/yomu`.
- Git for Book 3. Check it with `git --version` before Lesson 25.
- The [checklist](progress/checklist.md), ticked after each lesson.
- `docs/DESIGN-NOTES.md`, with the decisions you made and why.
- Three lines after each session: what you tried, what broke, what you understood.

## After each book

Open the milestone in [the course map](CURRICULUM.md). Show the result to one person. If you cannot explain a choice, re-read the lesson that made it before you add the next feature.
