# Book 7 — Extend it

You add real Mihon extensions through a Java engine, then a theme pass.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 71 | [The extension manifest](71-extension-manifest.md) | 60 min |
| 72 | [The repository index](72-repository-index.md) | 75 min |
| 73 | [Search and chapters](73-use-an-extension.md) | 75 min |
| 74 | [Pages from an extension](74-pages.md) | 45 min |
| 75 | [A design pass](75-design-pass.md) | 60 min |

## Before you start

You need the capstone app, or at least the manager and source work from Books 4 and 5. Run the full test suite first.

An extension is an Android APK with Kotlin code, so the app cannot load it. The lessons use an engine: a Java server that installs the APK and answers GraphQL. Suwayomi-Server is the reference engine. The lessons run offline against a fake engine with `httptest`, so you can finish every lab without Java; the last task in each lesson connects the code to the real engine.

Read [the extension reference](../reference/extensions.md) for the APK parts, the repository fields and every call.

## When you finish

You can install an extension from a real repository, list its sources, search, read a chapter list and resolve page URLs. That is **M8**. Run `cd course/app && go test ./internal/ui -run EngineReadEndToEnd` from the repo root to see the whole path with a fake engine, and open a chapter with the real engine when it is running. With the engine running, install one extension from the keiyoushi repository and open a chapter.

The `go run main.go` steps run in your own practice folder, after you paste the program. Every app command starts with `cd course/app`, so you can run it from the repo root.

## Start

Open [Lesson 71 — The extension manifest](71-extension-manifest.md).
