# 25. Build and run the original

**Time:** 45 min
**Builds on:** [Lesson 16 ,  Context and HTTP](../book-1-go/16-context-and-http.md). You need: a Go module you can build, `go run`, and the habit of reading the first error.

## What you build

![25-read-the-original](../images/25-read-the-original.png)

Every program you have written so far fits on one screen. A reader app does not. It has a window, a library, two online sources and a store, and the parts talk to each other. You need a picture of the whole before you add to it.

The course repository you cloned in [Start here](../START-HERE.md) also holds the original MihonGo app. A **repository** is a project folder plus its full history. You clone it, build it, run it, and use it for ten minutes. You do not copy its code.

Nothing in `course/app` changes today. The app you are building keeps its own entry point at `cmd/yomu/main.go`. The original starts at `cmd/mihongo`. Two commands, one idea: a small `main` hands the work to packages.

Reading a working program before you write your own is not cheating. You cannot judge a design you have never used. A reader that saves a chapter offline, then opens it with the network off, teaches you what the store must do long before you write one.

Skip this hour and the next twelve lessons are guesswork: a store, a source and a screen that never meet. Without one working build, a missing graphics header looks like your own bug.

## Type this

The lab is five short commands, not a program. Each one answers a question: is Git installed, is the clone on disk, do the packages build, does the window open, and what did the app do when you used it?

Git is a version-control tool. It stores the history of a project and copies a project from one place to another. This is the first lesson that uses it, so check it first.

1. Run `git --version` in the terminal.
2. If the terminal says `command not found`, install Git from [git-scm.com](https://git-scm.com/downloads), then open a new terminal.
3. Run `git --version` again. You need a version number, not an error.

`git clone` copies the files and their history into the folder you name, and it leaves the original alone. Put the copy outside `code/yomu` so your own project stays clean.

```bash
git clone path/to/MihonGo ~/code/mihongo-original
cd ~/code/mihongo-original
go mod download
go build ./...
```

`path/to/MihonGo` is the folder you cloned in Start here. That repository is private: if Git asks for a username, you typed the GitHub address instead of your local copy.

## Run this

`cmd/mihongo` is built for Windows. On Windows, run the next command. On Linux or macOS, open main.go in the original's cmd/mihongo folder and read it instead; the window does not build there.

```bash
go run ./cmd/mihongo
```

The first run creates a library folder and opens a window. Close the window to stop the program.

## See this

This describes the result. It is not a literal transcript, because a window is not terminal output.

```text
no output from go build
a window titled MihonGo opens
```

The terminal may print log lines. The window is the proof. If no window opens, read the first red line in the terminal. It names the missing library or the bad path.

## How it works

### Step 1: `git clone` copies a folder and its history

The URL is the source. `~/code/mihongo-original` is the destination. Git creates that folder, downloads every file at the latest commit, and keeps the history inside a hidden `.git` folder. If the destination already exists, Git stops with `destination path already exists`. That is a safe failure: nothing is overwritten, and you pick another folder. Do not clone inside `code/yomu`, or your own project will look like part of the original.

The clone also carries the project history. `git log --oneline` shows the commits, and the newest one is the code you just built.

### Step 2: `go mod download` fills the module cache

Open `go.mod` in the clone. It names the module and its dependencies, such as the window toolkit. The course module does the same thing. `go mod download` fetches those packages into one shared cache on your machine, so the next build does not need the network. If the download stops halfway, run it again: it keeps what it already has and fetches the rest.

### Step 3: `go build ./...` compiles every package

The three dots mean "this package and all packages below it". A build prints nothing when it succeeds. Silence is the pass signal. This step catches a missing C compiler or a missing graphics header before you try to open a window. If it prints a line and stops, read the first line: it names the package and the missing piece. Do not edit the clone to make a setup error go away. The call is `main`.

### Step 4: `go run ./cmd/mihongo` starts the app

`go run` builds the named package and runs it. `main` in `cmd/mihongo` creates the library folder, then hands control to the window code. Everything after that is an event: a click, a scroll, a key press. Lesson 17 showed the same shape on a small scale.

If no window appears, the chain stops before the event loop, and the terminal names the missing piece. A window that stays open proves all three: the compiler, the graphics driver and the event loop.

### Step 5: use the app for ten minutes, then write down what you saw

Add one folder of images. Open a chapter. Close the app, turn off the network, and open the saved chapter again. Each action answers a question your own build must answer later: where the library lives, how a chapter is opened, and what offline means.

Write the three answers in `notes/build.md` while the window is still open. A note written from memory an hour later loses the detail that matters, and that detail becomes the finding in Lesson 26.

If the window opens and closes at once, the terminal holds the reason: read the first red line. The app exits when its window is gone, so a crash and a clean close look the same from the desktop. If the build stops at `Package gl was not found` or `X11/Xlib.h: No such file`, the graphics headers are missing. Install the packages from [Lesson 17](../book-2-fyne/17-install-and-window.md). Do not edit the original to work around a setup problem.

## Your turn

1. Run `git --version`. Clone your course repository copy into `~/code/mihongo-original`, then run `ls` there. **Check:** `go.mod` and `cmd/mihongo` are both in the folder.
2. Run `go mod download`, then `go build ./...`. **Check:** the build exits with no error and prints nothing.
3. Run `go run ./cmd/mihongo`. Add one manga folder in the app and open a chapter. **Check:** the folder appears as a cover, and the chapter opens.
4. Close the app and open it again. **Check:** the folder is still in the library after the restart.
5. Make `notes` and write `notes/build.md` with three lines: the time the build took, what the first window showed, and one thing that surprised you. **Check:** the file has three lines and the folder copy is still outside `code/yomu`.

## Check your work

- [ ] `git --version` prints a version number.
- [ ] `go build ./...` finishes silently inside the clone.
- [ ] The window opens and accepts one manga folder.
- [ ] The folder survives a restart, and `notes/build.md` has three lines.

## If it fails

- **`git: command not found`:** install Git, open a new terminal, and run `git --version` again. The old terminal keeps the old `PATH`.
- **`cannot find main module`:** run `pwd`. You are outside the clone. `cd ~/code/mihongo-original` and run the command again.
- **`Package gl was not found` or `X11/Xlib.h: No such file`:** install the graphics packages from Lesson 17. This is a setup error, not an app bug.
- **`destination path already exists`:** pick a new folder for the clone. Do not clone into `~/code/yomu`.
- **The window opens but stays empty:** the library folder is empty. Add a folder with images in it, then restart the app.

## Next

[Lesson 26 ,  Map the original and write findings](26-map-and-findings.md)
