# Book 6 — Ship it

You test, package and release the app, then defend the design.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 63 | [Table tests and fakes](63-table-tests.md) | 75 min |
| 64 | [Fuzz and Fyne tests](64-fuzz-fyne-tests.md) | 75 min |
| 65 | [CI on three systems](65-ci.md) | 60 min |
| 66 | [Package the app](66-package-app.md) | 75 min |
| 67 | [Version and build info](67-version-info.md) | 45 min |
| 68 | [Licences and changelog](68-licences-changelog.md) | 45 min |
| 69 | [Release and checksums](69-release-checksums.md) | 60 min |
| 70 | [Capstone](70-capstone.md) | 2 weeks |

## Before you start

You need a product you can run and test. Run `go test -race ./...` before you start this book. If it fails, fix that before you package anything.

You do not need a paid service. CI, packaging and checksums work with free tools. A release is a file with a version, a changelog and a checksum; it is not a button you press once and forget.

## When you finish

You can write table tests, run the race detector, use CI on three systems, package the app, stamp a version and publish checksums. That is **M7**. Then do the capstone: plan a v1.0, build it and defend one design choice.

## Start

Open [Lesson 63 — Table tests and fakes](63-table-tests.md).
