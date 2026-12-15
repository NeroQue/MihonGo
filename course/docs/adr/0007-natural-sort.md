# ADR 0007 — Natural sort for page names

**Status:** accepted

## Context

`os.ReadDir` sorts by text. `10.jpg` comes before `2.jpg`.

## Decision

Sort page names by the number inside the name, falling back to text. Keep the number as a string in the name, not as a separate field.

## Cost

A custom compare function. We accept that over wrong page order.