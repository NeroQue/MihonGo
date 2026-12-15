# Recommended subset (start here)

Book 9 has 25 features. That is a lot. Start with these five. Each one teaches a skill you will reuse.

1. **Lesson 81 — Series metadata.** Adds fields to a struct and migrates stored data. Teaches schema migration.
2. **Lesson 83 — Custom covers.** Picks a cover by rules and caches a thumbnail. Teaches image handling.
3. **Lesson 91 — Chapter read state.** Tracks per-chapter progress. Teaches state modeling.
4. **Lesson 94 — Reader prefetch.** Decodes pages ahead of time. Teaches concurrency limits.
5. **Lesson 105 — Backup rotation.** Keeps several backups and verifies restore. Teaches durability.

## After those

Pick features by the part of the app you want to improve:

- Library actions: 84, 85, 86, 88
- Reader: 89, 90, 95, 96, 97
- Downloads: 98, 99, 100
- Sources: 101, 102, 103, 104

## Rule

Do one feature at a time. Write its test before you write the code. Run the whole suite after each feature.