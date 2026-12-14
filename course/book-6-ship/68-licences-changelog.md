# 68. Licences and changelog

**Time:** 45 min
**Builds on:** [Lesson 67 — Version and build info](67-version-info.md). You need: `go.mod`, the dependency list, and the version you plan to release.

A **licence** is permission to use, change and share a work. **Copyright** is the default: only the author may copy it. Your app uses other people's code, so you must know their licences.

The reference app has no third-party modules. That is a fact to record, not a reason to skip the lesson. If you add a dependency later, the notice file must change with it. The reference binary is built from `cmd/yomu/main.go`; the module list describes what that binary contains.

## What you build

An app you publish is a package with legal and human parts. The legal part is a licence for your code and a notice for every third-party module you ship. The human part is a changelog that says what changed between versions.

`go list -m all` prints every module in the build, including the ones your dependencies brought in. That list is the source of truth. A notice file written from memory names packages that are not there and misses ones that are.

The lab writes the module list to `notes/modules.txt` and counts it. The deliverables are `LICENSE`, `THIRD_PARTY_NOTICES.md` and `CHANGELOG.md`.

## Type this

Three files answer three different questions. `LICENSE` says what other people may do with your code. `THIRD_PARTY_NOTICES.md` says whose code you ship and under what terms. `CHANGELOG.md` says what changed for a user between two versions.

The commands gather the facts before you write a word. `go list -m all` reads `go.mod` and the build graph, so the list includes modules that your dependencies brought in. Writing that answer to a file and counting the lines turns a memory into evidence you can check later.

A notice written from memory invents packages that are not there and misses ones that are. The generated list cannot do either.

Run these in the app root.

```bash
mkdir -p notes docs/adr
go list -m all
go list -m all > notes/modules.txt
wc -l notes/modules.txt
```

`go list -m all` prints every module in the build, including indirect ones. A one-line file means the module has no third-party code.

Three files are the minimum:

1. `LICENSE`: your choice. MIT is short and permissive. Apache-2.0 adds a patent grant. AGPL keeps derivatives open.
2. `THIRD_PARTY_NOTICES.md`: every dependency, version and licence, or a plain statement that there are none.
3. `docs/adr/0007-licensing.md`: the decision and its cost.

## Run this

```bash
cat notes/modules.txt
```

## See this

```text
example.com/yomu
```

Your module path replaces `example.com/yomu`. If you see only one line, you have no third-party licences to collect. If you see more, each extra line needs a notice.

## How it works

### Step 1: the module list is generated, not typed

`go list -m all` reads `go.mod` and the build graph. The file it writes has one line per module with a version. A hand-written list drifts the first time a dependency updates, and nobody notices until a lawyer asks.

### Step 2: an honest notice can be one sentence

If the list holds only your module, the notice says the project has no third-party dependencies. That sentence is true and complete. Inventing a notice for a package you do not ship is worse than a short one, because it claims a fact that is not true.

### Step 3: a licence is copied, never paraphrased

`LICENSE` holds the official text of one licence, with the copyright line filled in. A summary of the licence is not a licence. The file name in capitals is what tools and hosts look for.

### Step 4: a changelog is written for the reader

`CHANGELOG.md` has one section per version, newest first, and each entry says what a user can now do or what broke. `Fixed a bug` is not an entry. `Downloads resume after a network drop` is one. The version in the changelog must match the `Version` value from Lesson 67.

### Step 5: the record lives with the code

`notes/` and `docs/` are inside the repository, so the module list, the decision records and the release notes travel with the commit they describe. A note in a chat window is lost, and a release without its record cannot be audited later.

## Your turn

Record what is true today; do not invent a dependency.

1. Create `notes/modules.txt` with `go list -m all`. **Check:** it has one line per module in the build.
2. Count the modules. If there is only your module, write `THIRD_PARTY_NOTICES.md` with one sentence: `This project has no third-party dependencies.` **Check:** the file names no package that is absent from `notes/modules.txt`.
3. If the list has third-party modules, install `go-licenses` with `go install github.com/google/go-licenses@latest`. This is a network install. Then run `go-licenses csv ./... > THIRD_PARTY_NOTICES.csv` and read every row. **Check:** each row has a module, a version and a licence; delete the CSV if your list has only your module.
4. Add `LICENSE`. Choose one licence and paste its official text; do not write your own legal terms. **Check:** the first line identifies the licence and the file names the copyright holder and year.
5. Add `docs/adr/0007-licensing.md`. State the licence, why you chose it, and whether the dependency list is empty. **Check:** a reader can answer "may I publish this?" from the ADR.
6. Add `CHANGELOG.md` for `1.0.0` with `Added`, `Fixed` and `Changed` sections. **Check:** every entry describes a user-visible change, not a commit hash.

The ADR is not a copy of the licence. It records the decision that the licence file cannot explain: what you weighed and what you gave up.

## Check your work

- [ ] `notes/modules.txt` matches `go list -m all`.
- [ ] `THIRD_PARTY_NOTICES.md` does not claim dependencies you do not have.
- [ ] `LICENSE` is an official licence text with a copyright line.
- [ ] The ADR answers whether you can publish.
- [ ] Every changelog entry affects a user.

## If it fails

- **`go list -m all` says `command-line-arguments`:** run it in the folder with `go.mod`, not in `cmd/yomu`.
- **The notice file lists a package you cannot find:** compare it with `notes/modules.txt`; remove stale rows.
- **`go-licenses: command not found`:** add `$(go env GOPATH)/bin` to `PATH` and open a new terminal.
- **The licence file is a copied header:** replace it with the full official text and your copyright line.
- **The changelog is a commit dump:** keep only changes a user can see or feel.

## Next

[Lesson 69 — Release and checksums](69-release-checksums.md)
