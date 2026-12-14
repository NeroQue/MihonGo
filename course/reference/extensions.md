# Extension format

An extension is data. It is a JSON manifest, not a program. The app fetches the manifest, checks it, and talks to four HTTP endpoints. Nothing in the manifest runs on your computer.

This keeps the repository portable. It also keeps the risk small: a bad manifest can return bad data, but it cannot read your files or start a process.

## The repository index

The repository publishes one index:

```json
{
  "version": 1,
  "extensions": [
    {
      "id": "example",
      "name": "Example Source",
      "version": "1.0.0",
      "manifestURL": "https://repo.example/extensions/example.json"
    }
  ]
}
```

The index is a list, not a loader. The app shows the names. When the user picks one, the app fetches that `manifestURL` and checks that the manifest ID and version match the index entry.

## The manifest

```json
{
  "id": "example",
  "name": "Example Source",
  "version": "1.0.0",
  "baseURL": "https://example.test",
  "language": "en",
  "nsfw": false,
  "endpoints": {
    "search": "/search?q={query}&page={page}",
    "series": "/series/{id}",
    "chapters": "/series/{id}/chapters",
    "pages": "/chapters/{id}/pages"
  }
}
```

| Field | Rule |
|---|---|
| `id` | Lower-case letters, digits, dot, dash or underscore. Stable forever. |
| `name` | 1–80 characters. Shown in the source picker. |
| `version` | Three numbers, such as `1.2.3`. |
| `baseURL` | `http` or `https`, with a host. No user, query or fragment. |
| `language` | Optional BCP 47 tag, such as `en` or `pt-BR`. |
| `nsfw` | Optional. Hide the source when the setting is off. |
| `endpoints` | Four paths. Each starts with `/`. |

The placeholders are `{query}`, `{page}` and `{id}`. `query` is URL-escaped. `page` starts at 1. `id` is the remote ID without the extension prefix.

## The four responses

The extension returns the app's fixed shapes. It does not return the app's internal structs.

Search:

```json
{"items":[{"id":"42","title":"Blue Hour","cover":"https://img.example/42.jpg","summary":"A story","author":["A. Writer"]}],"total":1,"hasNext":false}
```

Series:

```json
{"id":"42","title":"Blue Hour","cover":"https://img.example/42.jpg","summary":"A story","author":["A. Writer"]}
```

Chapters:

```json
{"items":[{"id":"c1","number":"1","title":"Arrival","pages":3,"publishedAt":"2024-01-02T00:00:00Z"}],"total":1,"hasNext":false}
```

Pages:

```json
{"items":[{"index":0,"url":"https://img.example/42/001.jpg"},{"index":1,"url":"https://img.example/42/002.jpg"}]}
```

The app prefixes every remote ID with the extension ID. `42` becomes `example:42`. A chapter becomes `example:c1`. That is why two sources can use the same remote IDs.

A cover URL or page URL must use `http` or `https`. The app drops an invalid URL instead of handing a `file:` or other scheme to the downloader.

## Install and remove

1. Fetch the index. Limit the body to 2 MiB.
2. Validate every entry before you show it.
3. Fetch one manifest. Validate it.
4. Check the manifest ID and version against the index entry.
5. Store the manifest in `extensions.json`, next to the library.
6. Add a source built from the manifest to the registry.
7. On remove, delete the manifest and the source; keep the library and the downloads.

Do not store the index. Fetch it again when the user opens the repository.

## Health probe

A health check is one `Search` call through the installed manifest and its fetcher. The app records the checked time, the error and the latency. The probe does not download a chapter and does not change the library.

Keep the installed manifest in the list even when the probe fails, so the user can remove it or try it again. Do not remove a source because one probe failed. If no fetcher is configured, show the source as `not checked`; do not hide it and do not call a nil fetcher.

The settings row has four parts:

```text
Example Source · 1.0.0 · ok · checked 2026-01-15 12:00 UTC
Broken Source · 0.1.0 · failed: no route · checked 2026-01-15 12:00 UTC
Waiting Source · 1.0.0 · not checked
```

The time is UTC so two machines compare the same moment. The row keeps the error text; a red dot with no reason does not help the user.

## What this format cannot do

- It cannot run code. A source that needs custom parsing needs a real sandbox, not this format.
- It cannot sign in. A private source needs a token field and a clear warning.
- It cannot change the app's JSON shapes. The app owns those names.
- It cannot write files. The download manager writes; the extension only returns URLs.

A future version can add signatures. The rule is the same: validate before you install, and keep the dangerous work in the app.
