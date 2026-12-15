# M0 — Skeleton (after Lesson 24)

## What works

A desktop window opens. It has a sidebar on the left and a cover grid on the right. The grid is empty because there is no library yet. The window can be resized and closed without a crash.

## Files you should have

- `cmd/yomu/main.go` — entry point, calls `app.New` and `app.Run`.
- `internal/app/app.go` — builds the window, sidebar and grid; holds config and library.
- `internal/ui/sidebar.go` — sidebar widget.
- `internal/ui/library_view.go` — cover grid using `widget.NewGridWrap` or `container.NewGridWrap`.
- `go.mod` with module `github.com/you/yomu` and Go 1.23.

## Check

```
go run ./cmd/yomu
```

The window opens. Closing it exits with code 0. `go vet ./...` prints nothing.

## Common gap

If the grid does not scroll, you built a `VBox` instead of a scroll container. Wrap the grid in `container.NewScroll`.