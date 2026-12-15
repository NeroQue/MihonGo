# ADR 0002 — Store schema versioning

**Status:** accepted

## Context

The on-disk format will change. Old files must still load.

## Decision

Every stored file carries a `version` field. Load runs migration functions in order. A backup is written before any migration.

## Cost

Each version needs a migration function and a test. We accept that cost over data loss.