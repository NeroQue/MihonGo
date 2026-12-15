# Build a manga reader — the beginner course

![roadmap](images/roadmap.png)

80 lessons in the core path, plus 25 optional improvement labs. You start at the terminal. You end with a desktop app you built yourself, then a feature pass that makes it yours.

You write every line of the app. The lessons give one small step at a time. They do not paste a finished app into your folder.

The app has a working name: **Yomu** ("to read"). Rename it if you like.

## Start here

New to the course? Read [START-HERE.md](START-HERE.md) first.

Open [Book 1 — Go from zero](book-1-go/README.md). It starts with the terminal.

The full path is in [the course map](CURRICULUM.md).

The old intermediate module pages are in [the archive](archive/README.md). They are background, not lessons. Do not read them first.

## How a lesson works

Every main-path lesson has four parts: **Type this**, **Run this**, **See this** and **Your turn**.

The Type this program is a small lab that runs alone. It may define a small local type so it compiles by itself. The lesson names the real app file, and the reference app under `course/app` builds that file. The lab is the proof of the idea; the app file is the real owner. Do not copy the reference app.

## The books

| Book | Lessons | What you build | Status |
|---|---|---|---|
| [1. Go from zero](book-1-go/README.md) | 1–16 | You start at the terminal. You end with a tested Go program that saves a library. | **written** |
| [2. Fyne from zero](book-2-fyne/README.md) | 17–24 | You build the shell of the reader: a window, a sidebar and a cover grid. | **written** |
| [3. The reader's core](book-3-core/README.md) | 25–36 | You replace the practice programs with the real data model, store and files. | **written** |
| [4. Sources and speed](book-4-sources/README.md) | 37–46 | You add two online sources behind one small interface, without freezing the app. | **written** |
| [5. The product](book-5-product/README.md) | 47–62 | You add the screens, search, reader, progress, downloads and backup. | **written** |
| [6. Ship it](book-6-ship/README.md) | 63–70 | You test, package and release the app, then defend the design. | **written** |
| [7. Extend it](book-7-extend/README.md) | 71–75 | You add real Mihon extensions through an engine, then a theme pass. | **written** |
| [8. Measure it](book-8-measure/README.md) | 76–80 | You add reading statistics, source health, and wire the manager and theme into the screens. | **written** |
| [9. Make it better](book-9-better/README.md) | 81–105 | You add 25 product features: metadata, library actions, progress, reader tools, downloads, sources and release safety. | **optional** |

## Milestones

| Milestone | After lesson | You can show |
|---|---|---|
| **M0 Skeleton** | 24 | A window with a sidebar and a cover grid. |
| **M1 Library** | 36 | Your folders appear as covers; a click opens the chapter list. |
| **M2 Sources** | 52 | Search two sources and open a chapter. |
| **M3 Reader** | 57 | Paged, RTL and webtoon reading, with zoom and keys. |
| **M4 Offline** | 59 | Download a chapter, turn off the network, read it. |
| **M5 Product** | 62 | History, continue reading, filters and live settings. |
| **M6 Hardened** | 65 | Tests, race detector, fuzz targets and CI on three systems. |
| **M7 Shipped** | 69 | A versioned release with a changelog and checksums. |
| **M8 Extendable** | 75 | Install an extension from a repository and switch the theme. |
| **M9 Measured** | 80 | Show reading statistics and a source-health report. |
| **M10 Product+** | 105 | Show one feature from Book 9 and a test that breaks its edge case. |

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
- Git for Book 3. Run `git --version`; Lesson 25 shows the first clone.
- A C compiler and graphics headers for Book 2. Lesson 17 installs them.

## Ground rules

1. **Type every line.** Reading and writing are different skills.
2. **Run the code after every change.** Small steps make small errors.
3. **Keep one folder.** `~/code/yomu`.
4. **Write three lines after each session.** What you tried, what broke, what you understood.
5. **Do the Your turn task.** That is where the lesson becomes yours.
6. **Stop after 45 minutes on one error.** Write it down, take a break, come back.
