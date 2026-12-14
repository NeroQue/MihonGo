# 66. Package the app

**Time:** 75 min
**Builds on:** [Lesson 65 — CI on three systems](65-ci.md). You need: a green `go build`, the `cmd/yomu` command and `tar`.

A **binary** is one file that runs on one operating system and one processor family. A **package** is that binary plus a name, a version and a checksum that a user can download without guessing. You do not need an installer to ship a command-line program.

A **checksum** is a short fingerprint of a file. If one byte changes, the fingerprint changes too. A user can compare it with the published value before running the file.

The archive keeps the executable bit and the file name. A user extracts it, runs it and knows which version they have. The reference binary is built from `cmd/yomu/main.go`; the `go build` line below names that package.

## What you build

A reader who wants your app does not have Go, and should not need it. You ship one file they can download and run. This lesson builds that file and wraps it in an archive with a name that says which system it runs on.

The build has three flags you have not used. `-trimpath` removes your home folder from the binary, so an error message shows a module path and not `/home/you/...`. `-ldflags "-s -w"` drops the debug tables and makes the binary smaller. `-o dist/yomu` puts the result where you can find it.

The lab builds the binary, packs it into `yomu-linux-amd64.tar.gz`, and lists the archive contents. The name carries the OS and the CPU on purpose, because a macOS build does not run on Windows.

## Type this

A user who wants the app does not have Go. You ship one file that they can download and run, and the name of that file must say which system it was built for.

The commands run in order. `mkdir -p` creates the output folder and leaves an existing one alone. `go build` compiles the command and writes one binary. `tar` packs that binary into an archive. `tar -tzf` reads the archive back and lists what is inside, which is the check.

An archive is a single file that holds other files with their names and permissions. A user extracts it and gets the binary with the executable bit still set.

Run these commands in the app root.

```bash
mkdir -p notes dist
go build -trimpath -ldflags "-s -w" -o dist/yomu ./cmd/yomu
tar -C dist -czf dist/yomu-linux-amd64.tar.gz yomu
tar -tzf dist/yomu-linux-amd64.tar.gz
```

`-trimpath` removes your home folder from the build paths. `-s -w` drops the debug tables; the binary is smaller, but a crash has less detail. That is a fair trade for a release.

`tar -C dist` changes into `dist` before it reads `yomu`, so the archive contains a top-level `yomu`, not `dist/yomu`. The `-t` flag lists the archive without extracting it.

## Run this

```bash
./dist/yomu
```

## See this

This is a sample; the full demo has many lines between the first and last.

```text
scan: Blue Hour, 1 chapter, 2 pages
...
version: dev (none, unknown)
```

The exact lines matter less than the exit status: the binary runs from `dist`, outside `go run`. The last line is the development version for now.

## How it works

### Step 1: build first, archive second

`go build` writes `dist/yomu`. `tar` reads that file and writes the archive. Two steps, two failures you can tell apart. A single script that pipes a build into an archive hides which one failed.

### Step 2: `-trimpath` is a privacy flag

Without it, the binary keeps the absolute path of every source file. A stack trace then shows your user name and folder layout to anyone who reads the log. With it, the same trace shows `example.com/yomu/internal/ui`.

### Step 3: `-s -w` trades debugging for size

`-s` drops the symbol table and `-w` drops the DWARF data. The binary gets smaller and a debugger has less to work with. For a release archive that trade is right. For a build you are debugging, leave both flags off.

### Step 4: `tar -C dist` keeps the folder out of the archive

`-C dist` changes into `dist` before packing, so the archive holds `yomu` and not `dist/yomu`. A user who extracts it gets the binary in the folder they chose. The `-tzf` line lists the contents without extracting, which is the check.

### Step 5: a checksum is the only proof of integrity

`sha256sum` prints 64 hex characters for the exact bytes of the archive. A download page with a checksum lets a user prove the file arrived unchanged. Lesson 69 makes this a file the release ships with.

## Your turn

Keep the build and the archive separate.

1. Build `dist/yomu` and run it. **Check:** the command exits `0` and the last line starts with `version:`.
2. Create the `.tar.gz`. **Check:** `tar -tzf dist/yomu-linux-amd64.tar.gz` prints exactly `yomu`.
3. Extract the archive into a clean temporary folder and run the binary there. **Check:** it prints the same demo output without the source tree nearby.
4. Run `sha256sum dist/yomu-linux-amd64.tar.gz` and `ls -lh dist/`. On macOS, use `shasum -a 256 dist/yomu-linux-amd64.tar.gz`; on Windows, use `certutil -hashfile dist/yomu-windows-amd64.tar.gz SHA256`. **Check:** the checksum is 64 hex characters and the archive is smaller than the binary.
5. Write the archive name and size in `notes/release.md`. Create a real checksum file with `sha256sum dist/yomu-linux-amd64.tar.gz > dist/SHA256SUMS.txt`, then run `sha256sum -c dist/SHA256SUMS.txt`. **Check:** the check prints `yomu-linux-amd64.tar.gz: OK`; another person needs the archive and the checksum file, not the prose note.

On Windows, use `tar -C dist -czf dist/yomu-windows-amd64.tar.gz yomu.exe`; on macOS, replace `linux` with `darwin`. The command names the target, not the machine that built it.

## Check your work

- [ ] The binary runs from `dist`, not only through `go run`.
- [ ] The archive contains one top-level file named `yomu`.
- [ ] The extracted binary still runs in a clean folder.
- [ ] The release note has the size, and `SHA256SUMS.txt` has the checksum line.
- [ ] `-trimpath` is in the build command.

## If it fails

- **`tar: yomu: Cannot stat`:** build `dist/yomu` before you create the archive; `tar -C` does not run the build.
- **The archive contains `dist/yomu`:** you omitted `-C dist`, so the path inside the archive includes the folder.
- **The extracted binary cannot execute:** extract it before running; a file inside a `.tar.gz` is not executable in place.
- **`sha256sum` prints a different length:** you hashed the binary, not the archive; hash the `.tar.gz` you will publish.
- **`sha256sum -c` says `no properly formatted checksum lines found`:** the file needs `hash`, two spaces and the archive name; generate it with `sha256sum archive > SHA256SUMS.txt`.
- **The binary is much larger than expected:** check that `-ldflags "-s -w"` is one quoted argument.

## Next

[Lesson 67 — Version and build info](67-version-info.md)
