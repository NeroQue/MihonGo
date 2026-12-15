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

An extension is an Android APK with Kotlin code, so the app cannot load it. The lessons use an engine: a Java server that installs the APK and answers GraphQL. Suwayomi-Server is the reference engine.

### Set up Suwayomi

Do these steps once. Every command below was run against Suwayomi-Server v2.4.2373.

1. Install Java 21 and check it:

   ```bash
   java -version
   ```

   The first line must say `21` or higher. If it does not, install the Temurin 21 build from https://adoptium.net/temurin/releases.

2. Download the server jar into its own folder:

   ```bash
   mkdir -p ~/suwayomi
   cd ~/suwayomi
   curl -L -o Suwayomi-Server.jar https://github.com/Suwayomi/Suwayomi-Server/releases/download/v2.4.2373/Suwayomi-Server-v2.4.2373.jar
   ```

3. Start the server and leave that terminal open:

   ```bash
   java -jar Suwayomi-Server.jar
   ```

   Wait for `Running Suwayomi-Server`. Open a second terminal for the next steps; the server holds this one. It listens on `http://127.0.0.1:4567`. A message about the system tray or the browser is normal when the machine has no desktop; the server still runs.

4. Add the keiyoushi repository and install MangaDex. The app sends these three calls, so you can send them now to check the server:

   ```bash
   curl -sS -X POST http://127.0.0.1:4567/api/graphql -H 'Content-Type: application/json' -d '{"query":"mutation { addExtensionStore(input:{indexUrl:\"https://raw.githubusercontent.com/keiyoushi/extensions/repo/index.min.json\"}) { extensionStore { name } } }"}'
   curl -sS -X POST http://127.0.0.1:4567/api/graphql -H 'Content-Type: application/json' -d '{"query":"mutation { fetchExtensions(input:{}) { clientMutationId } }"}'
   curl -sS -X POST http://127.0.0.1:4567/api/graphql -H 'Content-Type: application/json' -d '{"query":"mutation { updateExtensions(input:{ids:[\"eu.kanade.tachiyomi.extension.all.mangadex\"], patch:{install:true}}) { extensions { pkgName isInstalled } } }"}'
   ```

   `addExtensionStore` returns when the address is saved, not when the index is read. `fetchExtensions` reads the index; a new store stays empty until it runs. `updateExtensions` takes package names and a patch.

5. In the second terminal, go to the reference app and run the live tests:

   ```bash
   cd path/to/MihonGo/course/app
   YOMU_ENGINE_URL=http://127.0.0.1:4567 go test ./internal/engine ./internal/app -run TestLiveEngine -v
   ```

   `path/to/MihonGo` is the folder you cloned in [Start here](../START-HERE.md). The tests pass when the engine lists an English MangaDex, a search returns a row, that row has chapters and its first chapter has pages. They print counts such as `sources=63 search=20 chapters=11 pages=14`.

Suwayomi keeps its data in `~/.local/share/Tachidesk` on Linux. Stop it with Ctrl+C. The rest of the labs run offline against a fake engine with `httptest`, so you can do them without Java; Lesson 74 adds the live test.

Read [the extension reference](../reference/extensions.md) for the APK parts, the repository fields and every call.

## When you finish

You can install an extension from a real repository, list its sources, search, read a chapter list and resolve page URLs. That is **M8**. Run `cd course/app && go test ./internal/ui -run EngineReadEndToEnd` from the repo root to see the whole path with a fake engine, and open a chapter with the real engine when it is running. With the engine running, install one extension from the keiyoushi repository and open a chapter.

The `go run main.go` steps run in your own practice folder, after you paste the program. Every app command starts with `cd course/app`, so you can run it from the repo root.

## Start

Open [Lesson 71 — The extension manifest](71-extension-manifest.md).
