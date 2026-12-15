# Checkpoint commits in your own repo

Your app lives in one folder. That folder is a Git repository. Use it as a safety net.

## The habit

After each milestone, commit your work with a short message:

```
git add -A
git commit -m "M1: library loads and saves"
```

The message names the milestone and what works. Nothing more.

## Why

1. You can return to a working state with `git checkout <commit>`.
2. You can see what changed with `git diff`.
3. You practice the same workflow a professional uses.

## Rules

- Commit after a milestone, not after every file. Small commits are fine, but milestone commits are the ones you will return to.
- Do not commit generated files: `bin/`, `*.exe`, temp dirs. Add them to `.gitignore` early.
- Never force-push. If you break history, ask for help before `git reset --hard`.

## Recovery

```
git log --oneline          # find the commit
git checkout <hash>        # look at it
git checkout main          # come back
```

If you want to keep experimenting from an old point, create a branch:

```
git switch -c experiment <hash>
```

## One folder

Keep one repository for the whole course. Do not create a new repo per book. The history is the story of your app.