# ADR 0005 — PDF support deferred

**Status:** accepted

## Context

The usual Go PDF library is AGPL or paid.

## Decision

Detect PDF by signature but do not render it by default. Record the decision here. A permissive reader can be added later.

## Cost

PDF reading is unavailable until a reader is chosen. We accept that over a licence problem.