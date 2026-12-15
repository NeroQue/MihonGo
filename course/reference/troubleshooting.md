# Troubleshooting

Errors grouped by phase. Find the message you saw, read the cause, apply the fix. If your error is not here, check the `## If it fails` section of the lesson you are on.

## Installing Go

- `go: command not found`: Go is not on `PATH`. Re-run the installer and restart the terminal. On Linux, add `/usr/local/go/bin` to `PATH` in `~/.profile`.
- `go version` prints an old version: two Go installs exist. Remove the old one or put the new one first in `PATH`.

## Installing Fyne dependencies

- `gcc: command not found` (Windows): install MSYS2 and add `C:\msys64\mingw64\bin` to `PATH`.
- `cannot find -lGL` (Linux): install `libgl1-mesa-dev` and `xorg-dev`.
- `xcode-select: error` (macOS): run `xcode-select --install`.

## Building

- `undefined: X`: you used a name that does not exist in this package. Check spelling and imports.
- `imported and not used`: remove the import or use it.
- `cannot use X as type Y`: a function expected a different type. Read the signature.
- `go.mod: go 1.23 requires go >= 1.23`: upgrade Go or lower the directive.

## Running

- Window opens and closes instantly: `main` returned before `ShowAndRun`. Keep `w.ShowAndRun()` as the last call.
- `panic: runtime error: invalid memory address`: a nil pointer. Find the line in the stack trace.
- `fatal error: concurrent map writes`: two goroutines wrote a map without a lock. Add a mutex.
- `all goroutines are asleep - deadlock`: a lock was taken twice on the same mutex.

## Files and paths

- `open ...: no such file or directory`: the path is relative to the working directory. Print `os.Getwd()` to see it.
- `permission denied`: writing into the install folder or a read-only dir. Use `os.UserConfigDir`.
- `invalid cross-device link`: a rename crossed filesystems. Create the temp file beside the target.

## Network

- `context deadline exceeded`: the request took too long. Increase the timeout or check the connection.
- `429 Too Many Requests`: you hit a rate limit. Back off and retry.
- `TLS handshake timeout`: network or proxy issue. Try again later.

## GUI

- Blank window: content is nil or the container is empty. Check `SetContent`.
- Widget not updating: you changed state off the UI thread. Wrap the change in `fyne.Do`.
- Images not showing: wrong path or unsupported format. Print the path and check the extension.

## Tests

- `no test files`: the file name does not end in `_test.go`.
- Race detector reports a data race: protect the shared variable with a mutex or use a channel.
- Fuzz finds a crash: read the failing input in `testdata/fuzz`. Add a regression test.