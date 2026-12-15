# M6 — Hardened (after Lesson 65)

## What works

Tests, race detector, fuzz targets, CI on three systems.

## Files you should have

- `_test.go` files for store, formats, natural sort, http client.
- Fuzz targets for parsers.
- `.github/workflows/ci.yml`.

## Check

```
go test -race ./...
go vet ./...
```

Both pass on Linux, macOS and Windows runners.