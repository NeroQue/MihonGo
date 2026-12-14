# 25. Build and run the original

**Time:** 45 min
**Builds on:** [Lesson 16 — Context and HTTP](../book-1-go/16-context-and-http.md). You need: a Go module, `go run`, and the habit of reading the first error.

## Type this

You will not copy its code into Yomu. You will read it. Put it in a separate folder so your `yomu` folder stays clean.

## Before you clone

Git is a version-control tool. It stores the history of a project and copies a project from one place to another. This is the first lesson that uses it, so check it now.

1. Run `git --version` in the terminal.
2. If the command is not found, install Git from [git-scm.com](https://git-scm.com/downloads), then open a new terminal.
3. Run `git --version` again. You need a version number, not the word `command not found`.

A public repository does not need an account. `git clone` copies the files and their history into the folder you name. It does not change the original. This is a network step. If the destination already exists, Git refuses; choose a new folder or remove the old copy yourself.

```bash
git clone https://github.com/NeroQue/MihonGo.git ~/code/mihongo-original
cd ~/code/mihongo-original
go mod download
go build ./...
```

`git clone` copies the repository. `go mod download` fetches its dependencies. `go build ./...` compiles every package. A silent build is a pass. If `git clone` asks for a username, check the URL; a public repository should not ask. If it asks for a password, stop and check that you typed the public URL, not a private one.

If the build stops at a graphics header, install the Fyne requirements from [Lesson 17](../book-2-fyne/17-install-and-window.md). The original uses the same window toolkit.

## Run this

```bash
go run ./cmd/mihongo
```

The first run creates a library folder and opens a window. Close the window to stop the program.

## See this

This describes the result; it is not a literal terminal transcript. The build is silent, then the window opens.

```text
no output from go build
a window titled MihonGo opens
```

The terminal may print log lines. The window is the proof. If the window does not open, read the first red line in the terminal; it names the missing library or the bad path.

The course app has its own entry point in `cmd/yomu/main.go`. After the clone builds, compare the two commands: each starts the program and hands the work to packages. The original's command is `cmd/mihongo`; the reference app's entry point is `cmd/yomu/main.go`.

## Your turn

Stop after each check before you move on.

1. Check Git with `git --version`. Clone the public repository into `~/code/mihongo-original`, then run `ls` there. **Check:** `go.mod` and `cmd/mihongo` are in the folder.
2. Run `go mod download`, then `go build ./...`. **Check:** the build exits without an error. If it stops at a graphics header, install the Lesson 17 packages; do not edit the original.
3. Run `go run ./cmd/mihongo`. **Check:** a window titled `MihonGo` opens. Add one manga folder in the app.
4. Close the app and open it again. **Check:** the folder is still in the library. Run `mkdir -p notes`, then write the three lines in `notes/build.md`: time, first window, one surprise.

## Check your work

- [ ] `git --version` prints a version number.
- [ ] `go build ./...` finishes silently in the cloned folder.
- [ ] The window opens and accepts one manga folder.
- [ ] The folder is still there after a restart, and `notes/build.md` has three lines.

## If it fails

- **`git: command not found`:** install Git, open a new terminal and run `git --version` again.
- **`cannot find main module`:** run `pwd`; you are outside the cloned folder. `cd ~/code/mihongo-original` first.
- **`Package gl was not found` or `X11/Xlib.h: No such file`:** install the Lesson 17 graphics packages. This is a setup error, not an app bug.
- **`destination path already exists`:** choose a new folder for the clone. Do not clone into `~/code/yomu`.
