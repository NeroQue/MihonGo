# Checkpoints

A checkpoint is the app at the end of a milestone. Use it to compare, not to copy.

The course teaches by typing. You write every line yourself. A checkpoint exists so you can answer one question: "does my app look like the app at this point?" You diff your folder against the checkpoint folder. You find where you diverged. You fix your own code.

## How to get a checkpoint

Each milestone has a folder under `course/checkpoints/`. The folder lists the files that should exist and the behavior you should see. The full source for each milestone is tagged in git once a release is cut:

```
git clone https://github.com/NeroQue/MihonGo
cd MihonGo
git checkout milestone-m3
```

Until a tag exists for your milestone, use the file list in the matching `mN-*.md` file and compare against `course/app` at the same lesson range.

## Rules

1. Diff first. Read second. Fix your code, not the checkpoint's code.
2. A checkpoint is a snapshot, not a solution. It has no comments explaining the why. The lessons have those.
3. Do not paste a checkpoint over your work to make tests pass. The tests in Book 6 are yours to write.

## Milestones

| Tag | After lesson | Folder |
|---|---|---|
| milestone-m0 | 24 | [m0-skeleton.md](m0-skeleton.md) |
| milestone-m1 | 36 | [m1-library.md](m1-library.md) |
| milestone-m2 | 52 | [m2-sources.md](m2-sources.md) |
| milestone-m3 | 57 | [m3-reader.md](m3-reader.md) |
| milestone-m4 | 59 | [m4-offline.md](m4-offline.md) |
| milestone-m5 | 62 | [m5-product.md](m5-product.md) |
| milestone-m6 | 65 | [m6-hardened.md](m6-hardened.md) |
| milestone-m7 | 69 | [m7-shipped.md](m7-shipped.md) |
| milestone-m8 | 75 | [m8-extendable.md](m8-extendable.md) |
| milestone-m9 | 80 | [m9-measured.md](m9-measured.md) |
| milestone-m10 | 105 | [m10-product-plus.md](m10-product-plus.md) |