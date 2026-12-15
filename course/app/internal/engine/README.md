# The extension engine client

`internal/engine` speaks to a Mihon extension engine over GraphQL. The engine
runs the real Android extension APKs; this package only asks it questions.

The default address is `http://127.0.0.1:4567`. Suwayomi-Server serves the API
at `/api/graphql` on that port.

## Calls

| Method | GraphQL | Notes |
|---|---|---|
| `Sources` | `sources` | The catalogues of installed extensions. |
| `Extensions` | `extensions` | Installed and available rows. |
| `AddStore` | `addExtensionStore` | Register one repository index. |
| `FetchExtensions` | `fetchExtensions` | Read the store indexes after the add. |
| `Install` | `updateExtensions` | `patch: {install: true}`. |
| `Uninstall` | `updateExtensions` | `patch: {uninstall: true}`. |
| `Search` | `fetchSourceManga` | Types `SEARCH`, page starts at 1. |
| `Chapters` | `fetchMangaAndChapters` | Input is the engine's integer ID. |
| `Pages` | `fetchChapterPages` | Resolves relative page URLs. |

`do` sends one document, reads the `errors` array before `data`, and caps the
reply at 4 MiB. A GraphQL error arrives with HTTP 200, so the status code alone
is not enough.

## Tests

`engine_test.go` starts a fake engine with `httptest` and checks the request
body, the decode and the error paths. No test needs Java or the network.

```bash
cd course/app && go test ./internal/engine
```
