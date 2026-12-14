# 2. Install Go

**Time:** 30 minutes.

Go is a programming language and a set of tools. The main tool is called `go`. It compiles your code, runs it and tests it.

## Download it

Open [go.dev/dl](https://go.dev/dl/) in a browser. Pick the file for your system:

- **Windows:** the `.msi` file. Run it. Keep the default options. The installer adds Go to your `PATH`.
- **macOS:** the `.pkg` file. Run it. Keep the default options.
- **Linux:** the `.tar.gz` file. Do not use your package manager unless it has Go 1.23 or newer.

### Linux install

Use the file name you downloaded. This example matches any `go1.*.linux-amd64.tar.gz`:

```bash
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf ~/Downloads/go1.*.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile
```

`sudo` runs one command as the administrator. It may ask for your password. You will not see the password as you type.

If you use `zsh`, write the `export` line to `~/.zshrc` instead of `~/.profile`.

Close the terminal. Open it again. This lets the terminal find the new `go` command.

## Check the install

```bash
go version
```

You should see a line like:

```text
go version go1.23.9 linux/amd64
```

The exact number and system can differ. The course needs **Go 1.23 or newer**.

If the terminal says `go: command not found` or `'go' is not recognized`, the Go folder is not on your `PATH`.

- **Windows:** run the installer again and choose the option that adds Go to `PATH`.
- **macOS:** run `echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc` and `source ~/.zshrc`.
- **Linux:** run the command from the install section again, then open a new terminal.

Check again. If the version is below 1.23, remove that Go and install the current one from the download page.

## Make a Go module

A **module** is a folder of Go code with a name. The name is a path that other code can import. It does not need to be a real website.

Go to your project folder:

```bash
cd ~/code/yomu
go mod init example.com/yomu
```

You should see:

```text
go: creating new go.mod: module example.com/yomu
```

The command made one file, `go.mod`. Open it in your editor. It looks like this:

```text
module example.com/yomu

go 1.23.9
```

The first line is the module path. The second line is the Go version that made the file. If you use your own name, `github.com/yourname/yomu` is fine too. Use the same path everywhere.

Check that Go sees the module:

```bash
go list -m
```

You should see your module path:

```text
example.com/yomu
```

## Why `example.com`?

It is a placeholder. The Go tool does not download it. It only needs a unique name. If you later publish the code, use a path you own, such as `github.com/yourname/yomu`.

The Go toolchain you install builds the reference app at `cmd/yomu/main.go`.

## Your turn

1. Run `go version` in a new terminal. **Check:** it prints `go version go1.23` or newer.
2. Run `go env GOVERSION`. **Check:** it prints a version such as `go1.23.9`; the `go` prefix is part of the value.
3. Run `go list -m` inside `~/code/yomu`. **Check:** it prints `example.com/yomu`, or the module path you chose.

`go version` and `go env GOVERSION` work in any folder. `go list -m` needs the folder with `go.mod`. If it says `command-line-arguments`, run `pwd` and `cd` back to `~/code/yomu`.

## Check

1. Which command prints the Go version?
2. What file does `go mod init` create?
3. Why does the module name not need to be a real website?

## Next

[Lesson 3 — Your first program](03-first-program.md)
