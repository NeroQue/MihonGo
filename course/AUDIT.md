# Lesson audit: beginner clarity and AI-like tone

Date: 2026-12-15

## Scope
All 115 numbered lessons (105 core + 10 feature lessons in book-7-extend).

## Findings

### Tone
- `check_voice.py` passes: 105 lessons teach, explain and stay in order.
- No obvious AI phrases found ("delve", "tapestry", "leverage", "robust", "seamless", "furthermore", etc.).
- Voice is mostly clean.

### Beginner clarity: worst offenders
Lessons with paragraphs of 300+ words (walls of text). Top 15:

1. book-9-better/86-bulk-actions.md (440 words in one paragraph)
2. book-9-better/89-bookmarks-and-notes.md (361)
3. book-9-better/97-command-palette.md (365)
4. book-9-better/102-health-scheduler.md (355)
5. book-9-better/105-backup-rotation.md (346)
6. book-9-better/82-metadata-editor.md (347)
7. book-9-better/103-http-cache.md (338)
8. book-9-better/83-custom-covers.md (317)
9. book-9-better/88-duplicate-merge.md (338)
10. book-3-core/30-store-schema.md (305)
11. book-9-better/81-series-metadata.md (305)
12. book-9-better/104-update-feed.md (257)
13. book-9-better/101-source-priority.md (277)
14. book-9-better/84-tags-and-smart-shelves.md (277)
15. book-9-better/86-bulk-actions.md (also 289)

Also, many lessons in book-9-better are long (1900-2100 words) with dense sections.

## Rewrite plan (ranked by value) — completed 2026-12-15

1. High value: Split long paragraphs in the 15 lessons above into 2-4 sentence chunks. Add subheadings every 200-300 words. (Estimated: 1-2 hours per book.)
2. High value: Add a "Try it" mini-exercise after each code block in book-1-go and book-2-fyne so beginners practice, not just read.
3. Medium value: Add a "What can go wrong" note to lessons that introduce errors (6-if-and-errors, 32-atomic-and-backup, 37-http-retry).
4. Medium value: Shorten book-9-better lessons that repeat patterns; merge near-duplicate explanations.
5. Low value: Add glossary links for jargon (interface, goroutine, CBZ) on first use. DONE: glossary entries added with anchors; first-use links added across all lessons.

## Diagrams
All diagrams re-rendered with an opaque white background so they read on both light and dark themes. 115 lessons embed at least one diagram.
