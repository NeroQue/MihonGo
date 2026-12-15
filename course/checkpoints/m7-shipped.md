# M7 — Shipped (after Lesson 69)

## What works

Versioned release with changelog and checksums.

## Files you should have

- `CHANGELOG.md`.
- Version injected via `-ldflags`.
- Release script producing archives and checksums.

## Check

Build with version flag. Run `--version`. Output matches the tag. Checksums verify after download.