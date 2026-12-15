# M2 — Sources (after Lesson 52)

## What works

Search two sources (MangaDex and Comick) behind one interface. Results merge. Downloads do not freeze the UI.

## Files you should have

- `internal/source/source.go` — `Source` interface.
- `internal/source/mangadex/`, `internal/source/comick/`
- `internal/source/manager.go` — registry and search aggregation.
- `internal/httpclient/` — retry, rate limit.

## Check

```
go test ./internal/source/...
go run ./cmd/yomu
```

Search "berserk". Results from both sources appear. The UI stays responsive during the search.