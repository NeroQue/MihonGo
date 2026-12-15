# Archive

This folder holds older course material. It is **not** part of the course. Do not start here.

The course has 80 core lessons and 25 optional improvement labs. Start at [START-HERE](../START-HERE.md). The path is [the course map](../CURRICULUM.md).

## What is in this archive

`deep-dives/` holds 15 module pages written before the lesson path existed. They were intermediate notes for a reader who already knew Go and Fyne. They name "modules", use long theory blocks, and assume knowledge that the lessons now teach step by step. They are kept only as background reading after Lesson 80.

Each page starts with an **Archived deep dive** note. The note links back to the course.

## Where each topic lives now

Read the lesson, not the deep dive. The lesson is shorter, names the real app files, and gives you a task with a check.

| Archived page | Read instead |
|---|---|
| `00-orientation.md` | [Lesson 25](../book-3-core/25-read-the-original.md) and [Lesson 26](../book-3-core/26-map-and-findings.md) |
| `01-go-foundations.md` | [Book 1](../book-1-go/README.md), then [Lesson 28](../book-3-core/28-ids-and-validation.md) |
| `02-fyne-foundations.md` | [Book 2](../book-2-fyne/README.md) |
| `03-architecture.md` | [Lesson 29](../book-3-core/29-ports.md) and [Lesson 47](../book-5-product/47-router.md) |
| `04-domain-model.md` | [Lesson 27](../book-3-core/27-series-and-chapter.md) and [Lesson 28](../book-3-core/28-ids-and-validation.md) |
| `05-storage-and-config.md` | [Lesson 30](../book-3-core/30-store-schema.md) to [Lesson 33](../book-3-core/33-settings-and-paths.md) |
| `06-files-and-images.md` | [Lesson 34](../book-3-core/34-folders-and-cbz.md) and [Lesson 35](../book-3-core/35-pdf-images-covers.md) |
| `07-network-and-sources.md` | [Book 4](../book-4-sources/README.md) |
| `08-concurrency-and-performance.md` | [Lesson 44](../book-4-sources/44-worker-pools.md) and [Lesson 45](../book-4-sources/45-cancel-and-cache.md) |
| `09-ui-architecture-and-product.md` | [Book 5](../book-5-product/README.md) |
| `10-reader-engine.md` | [Lesson 54](../book-5-product/54-reader-state.md) to [Lesson 57](../book-5-product/57-progress-history.md) |
| `11-features-that-make-it-better.md` | [Book 9](../book-9-better/README.md) |
| `12-quality-and-testing.md` | [Lesson 63](../book-6-ship/63-table-tests.md) to [Lesson 65](../book-6-ship/65-ci.md) |
| `13-shipping-and-releases.md` | [Lesson 66](../book-6-ship/66-package-app.md) to [Lesson 69](../book-6-ship/69-release-checksums.md) |
| `14-capstone.md` | [Lesson 70](../book-6-ship/70-capstone.md) |

## Rules for this folder

- Do not add new lessons here. A new lesson goes in a book and in `lessons.json`.
- Do not link a lesson to this folder. The course check fails if a deep dive sits in the course root.
- This archive move did not change any Go code in these pages. The snippet harness still reads them.
