# Book 3 — The reader's core

You replace the practice programs with the real data model, store and files.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 25 | [Build and run the original](25-read-the-original.md) | 45 min |
| 26 | [Map the original and write findings](26-map-and-findings.md) | 60 min |
| 27 | [Series and Chapter](27-series-and-chapter.md) | 60 min |
| 28 | [IDs, validation and dates](28-ids-and-validation.md) | 45 min |
| 29 | [Ports: Repository and Scanner](29-ports.md) | 60 min |
| 30 | [The store schema and load](30-store-schema.md) | 75 min |
| 31 | [The store save and queries](31-store-save-and-query.md) | 75 min |
| 32 | [Atomic writes and backup](32-atomic-and-backup.md) | 60 min |
| 33 | [Settings and paths](33-settings-and-paths.md) | 60 min |
| 34 | [Folders and CBZ](34-folders-and-cbz.md) | 90 min |
| 35 | [PDF, images and covers](35-pdf-images-covers.md) | 90 min |
| 36 | [The first library rows](36-first-library-rows.md) | 90 min |

## Before you start

You need Book 1 and a working M0 window. You also need Git. Run `git --version`; if the command is missing, install Git from [git-scm.com](https://git-scm.com/downloads) and open a new terminal.

The original project is a private repository. Use the copy you cloned in START-HERE; it is already on your disk. You will read it in a separate folder; you will not paste its code into Yomu.

Book 3 uses maps and locks in the store. Lesson 30 explains maps, and Lesson 31 explains the lock, before you use them. If either idea is new, read that section twice and type its lab.

## When you finish

Book 3 moves your practice code into packages under `internal/`. Lesson 27 creates `internal/domain`, Lesson 29 creates `internal/app`, Lesson 30 creates `internal/library` and Lesson 34 creates `internal/formats`. Make the folder when its first task names it; that task says which file to make, which package line it starts with, and which lab code to move into it.

You can model a series and a chapter, validate IDs, write an atomic save with a backup, scan a folder, open a CBZ and show your first library rows. That is **M1**. Add one real folder and open it again after a restart.

## Start

Open [Lesson 25 — Build and run the original](25-read-the-original.md).
