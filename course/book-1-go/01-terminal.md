# 1. The terminal

**Time:** 20 minutes.

## What you build

![01-terminal](../images/01-terminal.png)

A terminal is a text window. You type a command and press Enter. The computer runs the command and prints the answer in the same window. There are no buttons, no icons and no menus.

The whole course runs here. Go has no program you can double-click. It has commands, and you type them. A command is a short name such as `ls`. Some commands take one more word, called an argument, and some take a flag that starts with a dash.

When you finish this lesson, you have one folder, `~/code/yomu`, and four commands that move you around it. Every later lesson starts inside that folder.

## Type this

Four commands do most of the work:

| Command | What it does |
|---|---|
| `pwd` | prints the folder you are in |
| `ls` | lists the names inside that folder |
| `cd name` | moves you into a folder |
| `mkdir name` | makes a new folder |

Open the terminal for your system:

| System | How to open it |
|---|---|
| Windows | Start menu, type `PowerShell`, press Enter |
| macOS | Finder, Applications, Utilities, Terminal |
| Linux | `Ctrl` + `Alt` + `T`, or Terminal in the app menu |

The window shows a **prompt**. A prompt is a short text that ends in `>` or `$`. It means the terminal is ready for a command. The words before it are your user name and the folder you are in.

Every command reads one folder before it does anything. That folder is the **working directory**. Type `pwd` and the terminal answers with it. Point the terminal at the wrong folder and a correct command still fails, because the file it looks for is somewhere else. Two shortcuts save most of the typing: `cd ~` goes home, and `cd ..` goes up one level.

Now make the course folder. Type one line, press Enter, then type the next line:

```bash
cd ~
mkdir code
cd code
mkdir yomu
cd yomu
```

`~` is your home folder. `mkdir` makes a folder. `cd` moves you into a folder.

## Run this

```bash
pwd
```

## See this

```text
/home/you/code/yomu
```

On Windows the same command prints `C:\Users\you\code\yomu`. The last two parts are the same.

## How it works

### Step 1: the working directory

`pwd` means "print working directory". A **directory** is a folder. The working directory is the folder the terminal is inside right now.

The answer it prints is an **absolute path**. An absolute path starts at the top of the disk and lists every folder down to yours. `/home/you/code/yomu` means the folder `yomu`, inside `code`, inside `you`, inside `home`.

The terminal keeps one working directory for every command you type. A command that touches files looks in that folder unless you give it a full path. This is why the wrong folder causes most beginner errors.

### Step 2: list what is inside

```bash
ls
```

`ls` prints the names in the working directory. A fresh folder prints nothing at all. Empty output is not an error. It means the list has no entries.

Windows PowerShell also accepts `ls`. In the older `cmd` window the same command is `dir`.

When `ls` prints a name you did not expect, read it letter by letter before you type it. A typo in a path is the most common reason a later command fails, and the error names the path, not the typo.

### Step 3: move between folders

```bash
cd code
```

`cd` means "change directory". The command takes the folder name from your current folder and moves you into it.

Two shortcuts matter:

- `cd ..` moves up one level. `..` always means the folder above the current one.
- `cd ~` moves to your home folder from anywhere.

A path can join several steps at once. `cd code/yomu` moves two levels down in one command. The slash separates folder names.

A path that starts with `/` (or with `C:\` on Windows) is absolute: it works from any folder. A path without that start is **relative**: it counts from the working directory. `cd code` means the folder `code` inside the folder you are in now.

### Step 4: make a folder

```bash
mkdir notes
```

`mkdir` makes a new, empty folder in the working directory. When it works it prints nothing. Silence here is success.

If the folder is already there, the command prints an error and changes nothing:

```text
mkdir: cannot create directory 'notes': File exists
```

Folder names are case sensitive on macOS and Linux. `Notes` and `notes` are two different folders, so `cd notes` fails when the folder is `Notes`. Copy the name from `ls` output instead of retyping it.

### Step 5: names with a space

The terminal splits a command on spaces. A folder called `My Documents` looks like two folders to it, so you put the name in quotes:

```bash
cd "My Documents"
```

Leave the quotes off and the terminal splits the name in two. The command fails with `cd: too many arguments`, which is confusing until you remember that a space separates arguments. For The terminal, step Step 5: names with a space matters because without it the value is wrong and the program fails. ### Step 6: let the terminal finish the name

Type the first letters of a folder name and press the Tab key. The terminal completes the rest of the name for you.

Tab completion does two useful things. It saves typing, and it proves the name exists, because the terminal completes only real names. If Tab prints nothing, the name is wrong. Press Tab twice to see the names that start with those letters.

Use it from now on. Most typing errors in a terminal are spelling errors in a path.

Type `cd co` and press `Tab`. A real folder completes to `code`. When nothing happens, the name is wrong: run `ls` and read the spelling instead of guessing at it.

## Your turn

1. Go to your home folder and print the path. **Check:** `pwd` prints your home folder, for example `/home/you`.
2. List the home folder with `ls`. **Check:** the list includes `code`.
3. Move back to the course folder with `cd code/yomu`. **Check:** `pwd` ends in `code/yomu`.
4. Move up one level with `cd ..`. **Check:** `pwd` ends in `code` and no longer in `yomu`.
5. Make a folder called `scratch` inside `code`, then list `code`. **Check:** `ls` shows both `scratch` and `yomu`.
6. Go home, type `cd co` and press Tab before Enter. **Check:** the terminal completes the word to `code`, and `pwd` after Enter ends in `code`.

## Check your work

- [ ] `pwd` inside the course folder prints a path that ends in `code/yomu`.
- [ ] `ls` in your home folder shows `code`.
- [ ] `cd ..` and `cd code/yomu` both work without an error message.
- [ ] You can say which command prints the current path and which one makes a folder.

## If it fails

- **`cd: no such file or directory`:** the name is wrong or you are in another folder. Run `pwd` and `ls` to see the real names, then type the name exactly as it is listed.
- **`mkdir: cannot create directory 'code': File exists`:** the folder is already there. Run `cd code` and continue. Nothing is broken.
- **`cd code` works but `ls` shows nothing:** the folder is new and empty. That is the correct state.
- **`'pwd' is not recognized`:** you are in the Windows `cmd` window. Open PowerShell from the Start menu instead.
- **A folder with a space in its name will not open:** put the whole name in quotes, as in `cd "My Documents"`.

## Next

[Lesson 2 ,  Install Go](02-install-go.md)


## Try it

Change one value in the example and re-run. Notice what changes.
