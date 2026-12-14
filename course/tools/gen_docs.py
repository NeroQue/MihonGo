#!/usr/bin/env python3
"""Generate every lesson table from course/lessons.json.

The manifest is the only place that owns a lesson number or a time estimate.
Run this after editing the manifest. The checker then proves the documents and
the lessons agree.
"""
import json
import math
import os
import re

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
L = json.load(open(os.path.join(COURSE, "lessons.json"), encoding="utf-8"))
BOOKS = {
    1: ("book-1-go", "Go from zero",
        "You start at the terminal. You end with a tested Go program that saves a library."),
    2: ("book-2-fyne", "Fyne from zero",
        "You build the shell of the reader: a window, a sidebar and a cover grid."),
    3: ("book-3-core", "The reader's core",
        "You replace the practice programs with the real data model, store and files."),
    4: ("book-4-sources", "Sources and speed",
        "You add two online sources behind one small interface, without freezing the app."),
    5: ("book-5-product", "The product",
        "You add the screens, search, reader, progress, downloads and backup."),
    6: ("book-6-ship", "Ship it",
        "You test, package and release the app, then defend the design."),
    7: ("book-7-extend", "Extend it",
        "You add a repository of declarative source extensions and a theme pass."),
    8: ("book-8-measure", "Measure it",
        "You add reading statistics, source health, and wire the manager and theme into the screens."),
}
MILESTONES = [
    ("M0 Skeleton", 24, "A window with a sidebar and a cover grid."),
    ("M1 Library", 36, "Your folders appear as covers; a click opens the chapter list."),
    ("M2 Sources", 52, "Search two sources and open a chapter."),
    ("M3 Reader", 57, "Paged, RTL and webtoon reading, with zoom and keys."),
    ("M4 Offline", 59, "Download a chapter, turn off the network, read it."),
    ("M5 Product", 62, "History, continue reading, filters and live settings."),
    ("M6 Hardened", 65, "Tests, race detector, fuzz targets and CI on three systems."),
    ("M7 Shipped", 69, "A versioned release with a changelog and checksums."),
    ("M8 Extendable", 75, "Install an extension from a repository and switch the theme."),
    ("M9 Measured", 80, "Show reading statistics and a source-health report."),
]

def by_book(b):
    return [x for x in L if x[1] == b]

def table(b, full=False):
    out = ["| # | Lesson | Time |", "|---|---|---|"]
    for n, _, title, rel, time, _, _ in by_book(b):
        link = rel if full else os.path.basename(rel)
        out.append("| %d | [%s](%s) | %s |" % (n, title, link, time))
    return "\n".join(out)

def book_readme(b):
    folder, name, blurb = BOOKS[b]
    rows = by_book(b)
    first = rows[0]
    return """# Book %d — %s

%s

## The lessons

%s

## How to work

- One lesson in one sitting.
- Type the code. Do not copy and paste.
- Run it before you change it again.
- Do the **Your turn** task alone. That is the part that makes the lesson yours.
- If a lesson says **Builds on**, open that lesson again when a name is not clear.

## Start

Open [Lesson %d — %s](%s).
""" % (b, name, blurb, table(b), first[0], first[2], os.path.basename(first[3]))

def curriculum():
    out = ["""# The course map

80 lessons. One idea per lesson. You type it, run it, see the output, then change it alone.

Every main-path lesson has the same four parts:

1. **Type this** — one small program or command.
2. **Run this** — the exact command.
3. **See this** — the output you should get.
4. **Your turn** — one change you write without a solution.

The time in this table is the same time in the book README and the lesson.
"""]
    for b in range(1, 9):
        folder, name, blurb = BOOKS[b]
        rows = by_book(b)
        out.append("## Book %d — %s\n\n%s\n\n%s\n" % (b, name, blurb, table(b, full=True)))
    return "\n".join(out)

def readme():
    ms = "\n".join("| **%s** | %d | %s |" % (name, n, show) for name, n, show in MILESTONES)
    books = "\n".join("| [%d. %s](%s/README.md) | %d–%d | %s | **written** |" %
                      (b, BOOKS[b][1], BOOKS[b][0], by_book(b)[0][0], by_book(b)[-1][0],
                       BOOKS[b][2]) for b in range(1, 9))
    return """# Build a manga reader — the beginner course

80 lessons. You start at the terminal. You end with a desktop app you built yourself.

You write every line of the app. The lessons give one small step at a time. They do not paste a finished app into your folder.

The app has a working name: **Yomu** ("to read"). Rename it if you like.

## Start here

New to the course? Read [START-HERE.md](START-HERE.md) first.

Open [Book 1 — Go from zero](book-1-go/README.md). It starts with the terminal.

The full path is in [the course map](CURRICULUM.md).

## How a lesson works

Every main-path lesson has four parts: **Type this**, **Run this**, **See this** and **Your turn**.

The Type this program is a small lab that runs alone. It may define a small local type so it compiles by itself. The lesson names the real app file, and the reference app under `course/app` builds that file. The lab is the proof of the idea; the app file is the real owner. Do not copy the reference app.

## The books

| Book | Lessons | What you build | Status |
|---|---|---|---|
%s

## Milestones

| Milestone | After lesson | You can show |
|---|---|---|
%s

## What "better" means

The original `MihonGo` works, mostly. It also has problems you will not copy:

- one type does the job of a series and a chapter;
- the network layer is written twice;
- a crash during a save can erase the library;
- two goroutines touch the UI without `fyne.Do`;
- a PDF page count is guessed from the file size;
- a dependency needs an AGPL or paid licence, and no decision was written down;
- about ten files of code are never called.

The course fixes these in the design, not with patches. You score yourself at the end of each book.

## The course test app

The folder [course/app](app/) is a small working reference used by the checker. It builds and tests with no external dependencies. It is not your app and not a solution to copy. Use it to compare behavior when a lesson is unclear.

## What you need

- A computer with Windows, macOS or Linux.
- Permission to install software.
- An editor. VS Code is free.
- Go 1.23 or newer. Lesson 2 installs it.
- A C compiler and graphics headers for Book 2. Lesson 17 installs them.

## Ground rules

1. **Type every line.** Reading and writing are different skills.
2. **Run the code after every change.** Small steps make small errors.
3. **Keep one folder.** `~/code/yomu`.
4. **Write three lines after each session.** What you tried, what broke, what you understood.
5. **Do the Your turn task.** That is where the lesson becomes yours.
6. **Stop after 45 minutes on one error.** Write it down, take a break, come back.
""" % (books, ms)

def minutes(text):
    m = re.match(r"(\d+)\s*min", text)
    return int(m.group(1)) if m else 0

def start_page():
    total = sum(minutes(x[4]) for x in L)
    weeks = math.ceil(total / (3 * 75))
    rows = []
    for b in range(1, 9):
        rows_ = by_book(b)
        mins = sum(minutes(x[4]) for x in rows_)
        extra = " + 2 weeks" if b == 6 else ""
        rows.append("| %d. %s | %d–%d | %.1f h%s |" %
                    (b, BOOKS[b][1], rows_[0][0], rows_[-1][0], math.floor(mins / 6 + 0.5) / 10, extra))
    books = "\n".join(rows)
    return """# Start here

This course has %d lessons. You write every line of Yomu. The lessons do not paste a finished app into your folder.

## The first hour

1. Read [Lesson 1 — The terminal](book-1-go/01-terminal.md).
2. Install Go with [Lesson 2](book-1-go/02-install-go.md).
3. Type the first program and run it. Do not read ahead.

## How to read a lesson

1. Read the whole lesson once without typing.
2. Open the app file the lesson names. Read it; do not copy it.
3. Type the **Type this** program in a scratch folder. Run it and compare **See this**.
4. Do **Your turn** alone. If you are stuck for 45 minutes, open the **Builds on** lesson again.
5. Put the change in your app. Run the app. Tick one line in the [checklist](progress/checklist.md).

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
%s

The typed lessons total %.1f hours. The capstone adds two weeks. At three 75-minute sessions a week, the lessons take about %d weeks, plus the capstone.

Books 7 and 8 are the after-capstone product pass. Book 7 adds a repository of declarative source extensions and a theme pass. Book 8 adds reading statistics, source health, and the wiring that makes the manager and theme drive the screens. Do them after you can defend the app.

## What to keep

- One folder: `~/code/yomu`.
- The [checklist](progress/checklist.md), ticked after each lesson.
- `docs/DESIGN-NOTES.md`, with the decisions you made and why.
- Three lines after each session: what you tried, what broke, what you understood.

## After each book

Open the milestone in [the course map](CURRICULUM.md). Show the result to one person. If you cannot explain a choice, re-read the lesson that made it before you add the next feature.
""" % (len(L), books, total / 60, weeks)

def checklist():
    out = ["# Progress checklist\n",
           "One line per lesson. Tick it only after the program runs and you finish **Your turn**.\n"]
    for b in range(1, 9):
        out.append("## Book %d — %s\n" % (b, BOOKS[b][1]))
        for n, _, title, rel, time, _, _ in by_book(b):
            out.append("- [ ] Lesson %d — %s (%s)" % (n, title, time))
        out.append("")
    return "\n".join(out)

for b in range(1, 9):
    folder = BOOKS[b][0]
    open(os.path.join(COURSE, folder, "README.md"), "w", encoding="utf-8").write(book_readme(b))
open(os.path.join(COURSE, "CURRICULUM.md"), "w", encoding="utf-8").write(curriculum())
open(os.path.join(COURSE, "README.md"), "w", encoding="utf-8").write(readme())
open(os.path.join(COURSE, "progress", "checklist.md"), "w", encoding="utf-8").write(checklist())
open(os.path.join(COURSE, "START-HERE.md"), "w", encoding="utf-8").write(start_page())
print("wrote 8 book READMEs, CURRICULUM.md, START-HERE.md, README.md and progress/checklist.md")
