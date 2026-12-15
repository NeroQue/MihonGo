# ADR 0006 — Config debounced save

**Status:** accepted

## Context

Settings change often. Writing on every change wastes disk and battery.

## Decision

Hold settings in memory. Debounce saves by 300 ms. Validate before saving.

## Cost

A crash within 300 ms of a change loses it. We accept that for small settings.