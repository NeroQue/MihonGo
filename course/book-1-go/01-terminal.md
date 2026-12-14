# 1. The terminal

**Time:** 20 minutes.

A terminal is a text window. You type a command. The computer runs it and prints the answer. That is all.

You will use it for the whole course. It looks plain. It is the most direct way to run Go.

## Open it

| System | What to do |
|---|---|
| Windows | Open the Start menu. Type `PowerShell`. Press Enter. |
| macOS | Open Finder. Go to Applications → Utilities → Terminal. |
| Linux | Press `Ctrl` + `Alt` + `T`, or open Terminal from your app menu. |

A window opens with a **prompt**. It may look like `PS C:\Users\you>` or `you@machine:~$`. The prompt means the terminal is ready for a command.

## Find where you are

Type this and press Enter:

```bash
pwd
```

`pwd` means "print working directory". A **directory** is a folder. You should see a path like:

```text
/home/you
```

On Windows PowerShell, `pwd` also works. You may see `C:\Users\you`.

## List what is there

```bash
ls
```

`ls` lists the files and folders in the current folder. On Windows you can also use `dir`. You will see names such as `Desktop`, `Documents`, `Downloads`.

## Move to another folder

```bash
cd Downloads
```

`cd` means "change directory". The prompt changes to show that you are inside `Downloads`.

Two shortcuts matter:

```bash
cd ..
```

`..` means the folder above this one.

```bash
cd ~
```

`~` means your home folder. On Windows it is usually `C:\Users\yourname`. On macOS it is `/Users/yourname`. On Linux it is `/home/yourname`.

If a folder name has a space, put it in quotes:

```bash
cd "My Documents"
```

## Make a folder

Go to your home folder and make the folder for the course:

```bash
cd ~
mkdir code
cd code
mkdir yomu
cd yomu
```

`mkdir` means "make directory". The last `cd` puts you inside `yomu`. Run `pwd` to check:

```text
/home/you/code/yomu
```

If `mkdir` says the folder already exists, that is fine. Use `cd` to enter it.

## Why this matters

Every command in this course runs in a folder. `go run .` compiles the Go files in the folder you are in. If you are in the wrong folder, Go cannot find your code. When something says `cannot find main module` or `no Go files`, run `pwd` and `ls` first.

The app you will build starts at `cmd/yomu/main.go`; you will run it from this same terminal.

## Your turn

1. Go back to your home folder with `cd ~`. **Check:** `pwd` prints your home folder.
2. List the folders with `ls`. **Check:** `ls` shows `code`, or another folder you recognize.
3. Go to `code/yomu` with `cd code/yomu`. **Check:** `pwd` ends in `code/yomu`.
4. Run `pwd`. **Check:** the line is an absolute path ending in `code/yomu`.

If a check fails, run `cd` again before you move on.

## Check

Answer these without looking:

1. What does `pwd` print?
2. What does `..` mean in a path?
3. Which command makes a new folder?

If you can answer all three, you are ready for Lesson 2.

## Next

[Lesson 2 — Install Go](02-install-go.md)
