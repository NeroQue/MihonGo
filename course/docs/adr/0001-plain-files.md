# ADR 0001 — Keep the library as plain files

**Status:** accepted

## Context

The app needs to store a library of series and chapters. A database would be faster and easier to query.

## Decision

Store the library as files on disk that the user can see and touch: folders, CBZ and PDF. Keep a small JSON index.

## Cost

Scanning is slower than a query. We accept that for transparency: the user owns the data and can back it up with any tool.