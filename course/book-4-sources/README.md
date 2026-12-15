# Book 4 — Sources and speed

You add two online sources behind one small interface, without freezing the app.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 37 | [One HTTP client: retry](37-http-retry.md) | 60 min |
| 38 | [Rate limits and errors](38-rate-limits.md) | 60 min |
| 39 | [The Source interface](39-source-interface.md) | 60 min |
| 40 | [MangaDex search](40-mangadex-search.md) | 75 min |
| 41 | [MangaDex chapters](41-mangadex-chapters.md) | 75 min |
| 42 | [Comick and the registry](42-comick-registry.md) | 75 min |
| 43 | [Aggregated search](43-aggregated-search.md) | 60 min |
| 44 | [Worker pools](44-worker-pools.md) | 60 min |
| 45 | [Cancellation and caches](45-cancel-and-cache.md) | 75 min |
| 46 | [Measure and checkpoint](46-measure.md) | 60 min |

## Before you start

You need the HTTP lesson from Book 1 and the store from Book 3. You do not need an API key for the sources in this book.

A public API can change without warning. The lessons keep the network behind a `Source` interface and use a fake fetcher in tests. Your test must never need a live site. When a real request fails, read the status code first; a 429 means you sent too many requests.

## When you finish

You can search two sources behind one interface, retry a temporary failure, respect a rate limit, cancel slow work and measure a search. That is **M2**. Search for one title with the network on, then open its chapter list. Real page images arrive with the engine in Book 7.

## Start

Open [Lesson 37 — One HTTP client: retry](37-http-retry.md).
