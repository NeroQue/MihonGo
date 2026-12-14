# Book 7 — Extend it

You add a repository of declarative source extensions and a theme pass.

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

The extension format in this book is **declarative JSON**. It is not a Tachiyomi or Mihon binary extension, and it cannot run code. A repository is an index plus manifests. Use a local fixture or `httptest` for tests; do not make the test depend on a public repository.

## When you finish

You can install and remove a source from a repository, build a source adapter from a manifest, fetch pages, and apply one theme to the screens. That is **M8**. Install the fixture source, restart the app and confirm it is still there.

## Start

Open [Lesson 71 — The extension manifest](71-extension-manifest.md).
