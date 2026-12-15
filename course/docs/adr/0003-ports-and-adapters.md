# ADR 0003 — Ports and adapters

**Status:** accepted

## Context

The app needs sources, storage and scanning. Coupling UI to these makes testing hard.

## Decision

Define small interfaces in the application layer. Infrastructure implements them. The composition root wires concrete types.

## Cost

More files and more interfaces. We accept that for testability and for swapping implementations.