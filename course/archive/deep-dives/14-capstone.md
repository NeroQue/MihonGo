> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 14 — Capstone: plan, build, defend

**Goal:** turn the modules into one shippable v1.0, then explain it to someone technical without hand-waving.

**Time:** 2–3 weeks at the end, plus the modules before it.

**Builds:** `v1.0.0`, a scorecard, a written retrospective, and a demo you can give in ten minutes.

---

## 1. The full plan

Ten weeks, 8–10 hours each. Adjust dates, keep the order.

| Week | Modules | Deliverable | Milestone |
|---|---|---|---|
| 1 | 00–01 | audit, ADRs, domain skeleton, paths/errors/tests | repo exists |
| 2 | 02 | window, shell, theme, cover grid, async loader | **M0** |
| 3 | 03–04 | layering, ports, domain model, scanner | headless tests |
| 4 | 05 | atomic store, config, migration, recovery | crash test green |
| 5 | 06 | streaming formats, covers, PDF behind a tag | **M1** |
| 6 | 07 | HTTP client, two sources, pagination, fixtures | source layer |
| 7 | 08 | pools, prefetch, LRU, shutdown, benchmarks | perf table |
| 8 | 09–10 | router, screens, reader (paged/RTL/webtoon) | **M2/M3** |
| 9 | 11 | progress, downloads, offline, updates, export | **M4/M5** |
| 10 | 12–13 | tests, fuzz, CI matrix, packaging, release | **M6/M7** |

If you fall behind, cut scope, not quality. The order matters more than the date: a working M1 is worth more than a half-built downloads screen.

## 2. Scope freeze

Write `docs/v1-scope.md` and sign it with a date. Everything else goes to `docs/BACKLOG.md`.

**In v1:**

- Local library: folders, CBZ/ZIP, PDF (embedded images; rasteriser optional).
- Two online sources, search, chapters, pages.
- Reader: paged LTR/RTL, webtoon, double page, zoom/pan, keyboard, fullscreen.
- Progress, continue reading, history.
- Downloads with resume and offline reading.
- Library sort/filter/search, series screen, updates.
- Settings that apply live.
- Tests, CI, three-platform release.

**Out of v1:** sync, accounts, a plugin system, mobile, EPUB, stats, manga updater notifications, themes beyond light/dark, i18n beyond English (structure for it, do not translate).

## 3. Build order for the last two weeks

1. **Feature freeze at the start of week 10.** No new features after this line. Only bugs and polish.
2. **Bug triage:** label every issue P0 (data loss/crash), P1 (core feature broken), P2 (annoyance), P3 (nice to have). Fix all P0/P1, then stop.
3. **Polish list:** window geometry remembered, empty states, error copy, icon, About version, first-run flow.
4. **Full QA pass:** the ten steps in `docs/QA.md`, on all three OSes.
5. **Release candidate:** tag `v1.0.0-rc1`, build, test the artifacts, fix, tag `v1.0.0`.

## 4. The scorecard

This is the point of the whole course. Measure, do not assert.

| Principle | How to measure | Target | Your result |
|---|---|---|---|
| Correct domain model | count `if localManga != nil` branches in `ui` | 0 | |
| Crash safety | kill -9 during save, 20 times; library intact | 20/20 | |
| Thread correctness | `go test -race ./...`; Fyne thread warnings at launch | clean / none | |
| Explicit wiring | `init()` count; blank imports in `cmd` | 0 / 0 | |
| Responsive UI | cold start with 500 series; page turn cached | < 1 s; < 50 ms | |
| Product depth | the M5 checklist, honestly | all | |
| Testability | coverage per package; tests with no display | targets met | |
| Licence hygiene | `go list -m all` vs notices; AGPL deps | 0 unexpected | |

Write the numbers in `docs/SCORECARD.md` with the machine you measured on. "Fast" without a number is a claim, not a result.

## 5. The demo

Ten minutes, no slides:

1. **Minute 1** — empty library, add a folder, covers appear. "The scan only reads metadata; nothing is decoded or copied."
2. **Minutes 2–4** — open a CBZ, read with arrows, zoom at the cursor, switch to RTL, switch to webtoon. "One `PageSource` interface, three implementations; the reader has no format code."
3. **Minute 5** — search two sources, add a result, open chapters. "One HTTP client, two adapters, fixture tests, no live network in CI."
4. **Minute 6** — download a chapter, turn off Wi-Fi, read it. "Downloads resume from the page level after a crash."
5. **Minute 7** — kill the app mid-read, reopen, resume. "Atomic saves; progress is debounced."
6. **Minute 8** — show `docs/SCORECARD.md` and the CI matrix.
7. **Minutes 9–10** — what you would do next and what you deliberately refused.

Rehearse it once. The demo is where you discover that a feature is only half-wired.

## 6. Defend the design

Answer these in writing, in `docs/DESIGN-NOTES.md`. They are the questions a senior engineer will ask.

1. **Why not one `Manga` type with optional fields?** Because optional fields encode "which kind of thing is this" in the reader's head. Separate types make invalid states unrepresentable and let the compiler help.
2. **Why JSON, not SQLite?** Data volume, inspectability, no CGO, and the `Repository` interface makes the swap a week of work, not a rewrite. State the thresholds.
3. **Why is the store the only writer?** Because scattered saves caused data loss and races. One owner means one lock, one atomic path, one place to report failures.
4. **Why `fyne.Do` everywhere instead of a mutex around the UI?** Fyne's model is single-threaded; a mutex cannot make drawing thread-safe, it only serialises your calls while the toolkit still assumes one thread.
5. **Why a custom `PageSource` instead of `if isPDF`?** Because every new format would touch the reader. One interface, one factory, no branching.
6. **Why not a plugin system for sources?** Go plugins require CGO, exact version matches, and load arbitrary code. Compiled-in sources are safe and fast; the registry makes adding one a 40-line change.
7. **Why is unipdf gone (or AGPL)?** Because AGPL-3.0 forces source disclosure, and a paid licence is a business decision, not a technical one. The rasteriser is behind a build tag so the default build is permissive.
8. **What is the biggest remaining risk?** Name it honestly: source API drift, Fyne's text rendering on Linux, or your own download queue under a flaky network.

If you cannot answer one of these, go back to the module and re-read the "Pitfalls" section.

## 7. Retrospective

One page, five questions:

- What did I underestimate?
- Which bug cost the most time, and what test would have caught it?
- Which design decision saved me the most work later?
- What did I copy from the original that I should have questioned?
- What would I do differently in the first three days?

Mine your journal for the answers. This document is what turns "I built an app" into "I can build the next one faster".

## 8. After v1.0

Ordered by value per week of work:

1. **i18n**: extract strings, add a locale file, ship one translation. The structure is cheap now, expensive later.
2. **Better PDF**: rasteriser build with a clear licence, page cache at multiple widths.
3. **Reading statistics**: pages per day, streak. Cheap, personal, no server.
4. **Smart shelves**: saved filters (unread, downloaded, by genre).
5. **A third and fourth source**, using the 3-hour test from module 07 as the gate.
6. **Mobile**: Fyne can target Android/iOS, but the reader and file access need real design work. Do not call it a port.
7. **Sync**: needs a server, accounts and encryption. Only with a written threat model.

Do not start the next feature until the previous one has tests and a QA step.

## Checkpoint

Definition of done:

- [ ] v1 scope met; backlog holds the rest with reasons.
- [ ] Scorecard filled with measured numbers and the machine named.
- [ ] QA script passed on Windows, macOS and Linux.
- [ ] CI green; release artifacts tested from a clean download.
- [ ] Licence files complete; no undeclared AGPL dependency.
- [ ] README, ARCHITECTURE, QA, DESIGN-NOTES and CHANGELOG written.
- [ ] Demo rehearsed and given to at least one person.
- [ ] Retrospective written.
- [ ] `v1.0.0` tagged.

That is the course. You have rebuilt the app, fixed its 49 findings in design rather than patches, and you can explain every choice. The next app will be easier; the habits are the real result.

---

## Pitfalls

Common ways capstones fail:

- **Building the UI first.** You get a beautiful shell and a broken core. The order in this course exists to prevent this.
- **Adding a feature when a bug is open.** Bugs compound; features do not.
- **Skipping the licence check.** You finish, then discover you cannot publish.
- **No clean-machine test.** It runs on your laptop because your laptop has Go, MSYS2 and 40 GB of fonts.
- **A demo that hides the quiet parts.** Show startup, a crash recovery, and an offline read. Those are the impressive parts.
- **Never tagging.** Without tags you cannot ship a patch, and you cannot tell what changed.

## Resources

- *The Pragmatic Programmer* — the chapters on tracer bullets and "good enough software" map directly to this plan.
- *Accelerate* (Forsgren et al.) — why small batches and automated gates beat heroic effort.
- Your own journal. Read it before the retrospective; it is more accurate than memory.
- The original repository, one last time. Open it next to your version and count what you would no longer accept.
