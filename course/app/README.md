# Yomu reference app

This folder is a small, working reference for the course check. It has no external dependencies.

It is **not** the learner's app and not a solution to copy. The learner writes their own app lesson by lesson. Use this tree to compare behavior when a lesson is unclear.

Run these from this folder:

```bash
cd course/app
go build ./...
go test ./...
go run ./cmd/yomu
```

The tree includes a GraphQL client for a Mihon extension engine, a source adapter, a headless theme/card model, reading statistics and an engine status probe. The command prints a short offline demo: scan, load, stats, search, extension, health, theme, backup, download and version. `demo.txt` is the exact expected output; both the course check and `cmd/yomu` test compare it.
