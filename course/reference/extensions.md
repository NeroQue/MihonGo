# Extensions

A Mihon extension is an Android app. You install it next to the reader, and it adds catalogues to the source list. The file is an `.apk` that holds Kotlin code compiled against the shared `tachiyomi` library, plus an `AndroidManifest.xml` that names the class the reader must create.

A Go program cannot load that code. The reader in this course runs a Java engine beside itself and asks the engine for data. The engine installs the APK, gives the extension a stand-in for Android, and calls its methods.

## What the APK holds

| Part | What it does |
|---|---|
| `classes.dex` | The compiled Kotlin source for one or more catalogues. |
| `AndroidManifest.xml` | Names `tachiyomi.extension.class`, which the loader creates. |
| `build.gradle` fields | `extName`, `pkgNameSuffix`, `extClass`, `extVersionCode`, `isNsfw`. |
| Shared library | `extensions-lib`, the `eu.kanade.tachiyomi.source` API the class implements. |

The main class extends `HttpSource` or `ParsedHttpSource`, or implements `SourceFactory` when one APK exposes several sources. The reader calls `fetchPopularManga`, `fetchSearchManga`, `mangaDetailsParse`, `chapterListParse` and `pageListParse` on that class.

## The repository

A repository is a Git branch, usually named `repo`. It holds:

| File | Purpose |
|---|---|
| `index.min.json` | A bare array of extension entries. |
| `index.json` | The same data, formatted for reading. |
| `repo.json` | The entry point for newer clients: the index address and the signing key. |
| `apk/` | The signed APK files that the entries name. |

One entry:

```json
{
  "name": "MangaDex",
  "pkg": "eu.kanade.tachiyomi.extension.all.mangadex",
  "apk": "tachiyomi-all.mangadex-v1.4.207.apk",
  "lang": "all",
  "code": 207,
  "version": "1.4.207",
  "nsfw": 0,
  "sources": [
    {"name": "MangaDex", "lang": "all", "id": "2499283573021220255", "baseUrl": "https://mangadex.org"}
  ]
}
```

| Field | Rule |
|---|---|
| `pkg` | `eu.kanade.tachiyomi.extension.<lang>.<name>`. The loader keys the install on it. |
| `apk` | A file name inside the repository, with no path. |
| `lang` | The language code, or `all`. It must match the segment in `pkg`. |
| `code` | The integer version Android compares. |
| `version` | The text version. Its last number equals `code`. |
| `nsfw` | `1` when the extension carries adult content. |
| `sources` | One row per catalogue in the APK. The ID is the engine's string. |

## The engine calls

The engine answers GraphQL at `/api/graphql`. One POST holds `query` and `variables`.

| Operation | Kind | What it returns |
|---|---|---|
| `sources` | query | `nodes { id name lang iconUrl contentWarning }` |
| `extensions` | query | `nodes { pkgName name versionName lang isInstalled apkName }` |
| `addExtensionStore` | mutation | The store row for one index address. |
| `fetchExtensions` | mutation | Reads every store index and refreshes the extension list. |
| `updateExtensions` | mutation | Installs, updates or removes by package name. |
| `fetchSourceManga` | mutation | `mangas { id title thumbnailUrl author }` and `hasNextPage`. |
| `fetchMangaAndChapters` | mutation | The chapter rows for one series ID. |
| `fetchChapterPages` | mutation | `pages`, a list of URL strings. |

`updateExtensions` takes `ids: [pkg]` and a patch. The patch is `{install: true}`, `{update: true}` or `{uninstall: true}`. Install the store before the package, and call `fetchExtensions` after `addExtensionStore`, or the list is still empty and the engine answers "extension not found". Suwayomi returns from the add before it finishes reading the index.

A chapter row sends `uploadDate` as a quoted string of digits, not a number. Decode it into an `int64` through a type that accepts both shapes; a plain `int64` field fails with `json: cannot unmarshal string into ... int64`.

The exact Suwayomi setup used to test these calls is in [Book 7](../book-7-extend/README.md#set-up-suwayomi).

## IDs

The engine numbers its manga and chapter rows with integers. The app keeps text IDs with a source prefix, so `(source, 12)` becomes one stable string. Send the integer back to the engine; send the text ID to the rest of the app.

Search results and chapters belong to one source. Two sources can both call a series `blue`, and the prefix keeps them apart in the library and in the downloads folder.

## Pages

`fetchChapterPages` returns addresses, not bytes. Some extensions build relative paths, so the app resolves each one against the engine address before the download queue sees it. A URL that is not `http` or `https` is dropped, because a page must come from the network and not from the disk.

## The second process

The engine is a Java program with its own memory and its own port. It needs a JVM and, for sources that run JavaScript, a browser engine. Suwayomi-Server is the reference implementation: it converts DEX to JAR, patches Android calls, and serves this GraphQL API.

The app treats the engine as a service. It does not start it, and it does not assume it is running. A failed call returns a message, and the settings screen shows the engine address and the last error, so the user can start the engine and retry.

## What the app still cannot do

- It cannot load an APK without the engine.
- It cannot run a source that needs a WebView unless the engine has one.
- It does not verify the APK signature itself. The engine installs signed files from the repository.
- It cannot use an extension for a site whose catalogue needs real control flow unless that extension works in the engine.

The app keeps no loader of its own. Every extension goes through the engine, so the code you wrote in Book 7 is the only path.
