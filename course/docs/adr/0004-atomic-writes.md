# ADR 0004 — Atomic writes with backup

**Status:** accepted

## Context

A crash during a save can erase the library.

## Decision

Write to a temp file, sync, close, then rename. Keep the previous version as `.bak`. Load prefers the main file and falls back to the backup.

## Cost

Two files on disk per save. We accept that for durability.