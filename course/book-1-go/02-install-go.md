# 2. Install Go

**Time:** 30 minutes.
**Builds on:** [Lesson 1 ,  The terminal](01-terminal.md). You need: a terminal and the folder `~/code/yomu`.

## What you build

![02-install-go](../images/02-install-go.png)

Go is a language and a set of tools. One command, `go`, compiles your files, runs them, formats them and tests them.

The tools are not on your computer yet. You install them once. After that the terminal finds `go` by name, from any folder.

You end this lesson with `go version` printing 1.23 or newer, and with one file, `go.mod`, that marks `~/code/yomu` as a Go **module**. A module is a folder of Go code with a name.

## Type this

An installer puts two things on your disk: the `go` program and the standard library. A **package** is a folder of Go code with a name, and the standard library is the set that ships with Go. You do not download a package to print a line.

The installer also edits `PATH`, the list of folders the terminal searches when you type a command. That edit is why `go version` works in a new terminal and fails in one that was already open. Close the old terminal, open a new one, and type the command again.

Download Go from [go.dev/dl](https://go.dev/dl/). Pick the file for your system:

| System | File | What to do |
|---|---|---|
| Windows | `.msi` | Run it and keep the default options |
| macOS | `.pkg` | Run it and keep the default options |
| Linux | `.tar.gz` | Use the commands below |

The Windows `.msi` adds the Go folder to your `PATH` by itself. `PATH` is the list of folders the terminal searches when you type a command name.

On Linux, unpack the archive into `/usr/local` and add that folder to `PATH`:

```bash
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf ~/Downloads/go1.*.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile
```

`sudo` runs one command as the administrator. It may ask for your password. The characters stay invisible while you type, and that is normal.

Close the terminal and open a new one. A new window reads the new `PATH`.

Then turn the course folder into a module:

```bash
cd ~/code/yomu
go mod init example.com/yomu
```

## Run this

```bash
cd ~/code/yomu
go version
go list -m
```

## See this

```text
go version go1.23.9 linux/amd64
example.com/yomu
```

Your first line shows your system and your Go release. The numbers will differ. 1.23 or newer is enough.

## How it works

### Step 1: the version line

```text
go version go1.23.9 linux/amd64
```

Three parts, separated by spaces. `go` is the command. `go1.23.9` is the release: major version 1, minor version 23, patch 9. `linux/amd64` is the system and the processor type.

A patch release fixes bugs and keeps every language rule the same. A minor release can add syntax. That is why a lesson asks for a minimum minor version and never for one exact patch number.

The patch number changes often. The minor number says what the compiler can do. This course needs 1.23 or newer, because earlier releases cannot build the reader's dependencies.

### Step 2: what `go mod init` wrote

The command made one file in the folder. Open `go.mod` in your editor:

```text
module example.com/yomu

go 1.23.9
```

The first line is the **module path**. It is the name other Go code uses to import this module. The second line is the Go release that made the file.

The empty line between them is part of the format. Keep it.

If the file holds only the module line, or the Go line names an older release, the command did not finish. Delete the file with `rm go.mod` and run `go mod init` again, because a half-written module file breaks every later command in this folder.

### Step 3: why `example.com`

`example.com` is a placeholder. The Go tool never downloads it. It only needs a name that nobody else uses.

If you later publish the code, change the first line to a path you own, such as `github.com/yourname/yomu`. Do it before you import your own packages, because every import uses the module path.

The domain is a name, not a web address. Go never looks it up, so `example.com` works offline. A real domain is only needed when other people import the module through the network, and that is not a beginner step.

### Step 4: what `go list -m` proves

`go list -m` prints the module of the folder you are in. It reads `go.mod`, so it also proves that you are standing in the right folder.

Outside a module the same command fails:

```text
go: cannot find main module, but found .git/config in /home/you
```

That error means the working directory has no `go.mod`. Run `pwd`, then `cd` back to `~/code/yomu`.

The answer comes from the nearest `go.mod`, not from the folder you think you are in. If it prints a path you did not choose, an older module file sits in a parent folder and `go mod init` fails with `go.mod already exists`.

### Step 5: `command not found`

The terminal looks for `go` in the folders on `PATH`. The installer adds that folder for you on Windows and macOS.

On Linux the `export` line in `~/.profile` does it. `~/.profile` is a text file your shell reads when it starts. `source ~/.profile` reads it now, in the current window, so you do not have to log out.

`go env` prints the settings the Go tool uses. `go env GOROOT` shows the folder that holds the Go tools, and `go env GOPATH` shows the folder where downloaded code goes. Both come from the install, so you never type them by hand.

### Step 6: the old version problem

If `go version` prints something older than 1.23, another copy of Go is earlier on `PATH` or installed in the same folder.

Remove the old folder with the first `sudo rm -rf` line above, install the current archive, and open a new terminal. `go version` must show the new number before you continue.

Two copies on one machine is the usual cause. The version number is the proof: if it did not change after the install, the terminal is still finding the old copy, and every later lesson breaks in a way that looks unrelated.

## Your turn

1. Open a new terminal and run `go version`. **Check:** it prints `go1.23` or a newer minor version.
2. Run `go env GOVERSION`. **Check:** it prints a value that starts with `go1`, such as `go1.23.9`.
3. Go to `~/code/yomu` and run `go list -m`. **Check:** it prints `example.com/yomu`, or the module path you chose.
4. Run `go env GOROOT`. **Check:** it prints one existing folder path, and `go version` still works in that same window.
5. Run `go mod init example.com/yomu` a second time. **Check:** it fails with `go.mod already exists`, which proves the file is there.
6. Print the file with `cat go.mod`, or `type go.mod` in PowerShell. **Check:** two lines, the module path and a Go version.

## Check your work

- [ ] `go version` works in a new terminal window, not only the one you installed in.
- [ ] `~/code/yomu/go.mod` exists and its first line starts with `module`.
- [ ] `go list -m` prints the same path that `go.mod` holds.
- [ ] You can say why `example.com` does not need to be a real website.

## If it fails

- **`go: command not found`:** `PATH` does not list the Go folder. Windows: run the installer again and keep the option that adds Go to `PATH`. macOS: add `export PATH=$PATH:/usr/local/go/bin` to `~/.zshrc`, then run `source ~/.zshrc`. Linux: repeat the install commands, then start a fresh terminal window.
- **`go.mod already exists`:** nothing is broken. The file is there from an earlier run. Open it and read the first line.
- **`command-line-arguments` instead of your module path:** you are not inside the module folder. Run `pwd` and `cd ~/code/yomu`.
- **The version is below 1.23:** an older Go is still installed. Remove `/usr/local/go`, unpack the current archive again, and start a fresh terminal window.
- **`tar: Cannot open: No such file or directory`:** the archive name in `~/Downloads` differs from the pattern. Run `ls ~/Downloads` and type the real file name.

## Next

[Lesson 3 ,  Your first program](03-first-program.md)


## Try it

Change one value in the example and re-run. Notice what changes.
