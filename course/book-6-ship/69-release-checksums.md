# 69. Release and checksums

**Time:** 60 min
**Builds on:** [Lesson 68 ,  Licences and changelog](68-licences-changelog.md). You need: a green CI matrix, a changelog, and the version in `internal/buildinfo`.

A **tag** is a named commit, such as `v1.0.0`. A **draft release** is a release only you can see until you publish it. A **checksum** is a fingerprint of a file; one changed byte changes it. An **artifact** is a file the workflow produces and keeps for download.

You will tag the release, let CI build three binaries, and put a checksum file next to them. You will download and test the artifacts before you publish.

## What you build

![69-release-checksums](../images/69-release-checksums.png)

A release is a tag, three binaries and a file that proves each binary is the one you built. The tag says which version this is, the binaries are built by a server and not by your laptop, and the checksum file lets a user check the download.

The workflow runs when a tag starting with `v` is pushed. That condition matters: a release built from whatever happened to be on a laptop cannot be reproduced. A tag names one commit, and the same commit can be built again by anyone.

The file is `.github/workflows/release.yml`. The lab block is the workflow, and the app side is the `-X` stamp from Lesson 67.

## Type this

The workflow has two jobs, and the second waits for the first. `build` runs once per system in its matrix, compiles one binary, and uploads it as an artifact. `release` downloads all three artifacts into one folder, writes the checksum file, and creates a draft release.

An artifact is a file that a workflow keeps after the run. The two jobs pass files through artifacts, not through the disk of one machine, because every job starts on a fresh runner.

`needs: build` sets the order. Without it the checksum job starts beside the builds and finds an empty folder.

A checksum is a fingerprint of the bytes. A user hashes the download and compares the result with the line in `SHA256SUMS.txt`.

Save this as `.github/workflows/release.yml`.

```yaml
name: release

on:
  push:
    tags: ["v*"]

permissions:
  contents: write

jobs:
  build:
    strategy:
      fail-fast: false
      matrix:
        include:
          - os: ubuntu-latest
            name: linux-amd64
            ext: ""
          - os: windows-latest
            name: windows-amd64
            ext: ".exe"
          - os: macos-latest
            name: darwin-amd64
            ext: ""
    runs-on: ${{ matrix.os }}
    defaults:
      run:
        shell: bash
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true
      - name: Build
        run: |
          mkdir -p dist
          go build -trimpath \
            -ldflags "-s -w -X example.com/yomu/internal/buildinfo.Version=${GITHUB_REF_NAME#v} -X example.com/yomu/internal/buildinfo.Commit=${GITHUB_SHA::7}" \
            -o "dist/yomu-${{ matrix.name }}${{ matrix.ext }}" ./cmd/yomu
      - uses: actions/upload-artifact@v4
        with:
          name: yomu-${{ matrix.name }}
          path: dist/*

  release:
    needs: build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          path: dist
          merge-multiple: true
      - name: Checksums
        run: cd dist && sha256sum * > SHA256SUMS.txt
      - name: Draft release
        env:
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: gh release create "$GITHUB_REF_NAME" dist/* --draft --generate-notes
```

The matrix builds one binary per OS. The `-X` flags write the tag into `buildinfo.Version` and the short commit into `buildinfo.Commit`. The checksum job runs on Linux, after all three builds.

## Run this

This continues the repository from Lesson 65. The first block configures Git locally, stages the release workflow, makes the release commit and creates the tag. Replace the course name and email with your own if you want your name in the history.

```bash
git config user.name "Yomu Learner"
git config user.email "learner@example.com"
git add .github/workflows/release.yml
git commit -m "release: v1.0.0"
git tag v1.0.0
```

The commit and tag write only your local repository. The next block pushes the tag and is the network release step; publishing the draft release is also a network step. Do not push a tag until the workflow file and the changelog are committed.

```bash
git push origin v1.0.0
```

## See this

This is the shape of the Actions result after the tag is pushed; it is not local command output.

```text
build: linux-amd64   green
build: windows-amd64 green
build: darwin-amd64  green
release: SHA256SUMS.txt + 3 assets (draft)
```

## How it works

### Step 1: the tag is the trigger and the version

`tags: ["v*"]` starts the job, so a push to a branch never publishes. `${GITHUB_REF_NAME#v}` strips the leading `v`, which turns the tag `v1.0.0` into `1.0.0` inside the binary. One value, two uses. If the strip is missing, the version in About reads `v1.0.0` while the changelog says `1.0.0`, and support has to guess which is right. A user who reports a version that exists nowhere costs more time than the strip costs to write.

### Step 2: the matrix names the file

`include` lists three systems with a `name` and an `ext`. A Windows build ends in `.exe` and the other two do not. Putting the extension in the matrix keeps the build step to one line and the file names correct on all three runners. A fixed `.exe` name on Linux produces a file that runs, but users on two systems see a misleading name. On Windows the file then has no extension, and a user cannot start it by double-clicking.

### Step 3: the artefact step is the handoff

`upload-artifact` stores the binaries from each runner, and the `release` job downloads them with `merge-multiple: true` so one folder holds all three. Without that flag the files land in three nested folders, and the checksum pattern `dist/*` misses two of them. The release then ships one binary and a checksum file that looks complete. For Release and checksums, step Step 3: the artefact step is the handoff matters because without it the value is wrong and the program fails. ### Step 4: checksums are made after the downloads

`cd dist && sha256sum * > SHA256SUMS.txt` runs in the release job, after every binary is present. A checksum made per runner records a file the release does not contain, and a user who downloads the real binary cannot match the line. The order of the two jobs is the correctness condition, which is why `needs: build` is not optional. Without it a checksum file lists files that the release does not contain.

### Step 5: the release is a draft first

`--draft` creates the release without publishing it. You open the page, read the generated notes and check the file list before anyone can download a broken build. A published release is public in the first second, and a tag that moves confuses everyone who already downloaded. The draft is the pause that makes the earlier steps worth doing. A draft also lets you delete the tag before anyone downloads it, which is impossible after publishing.

## Your turn

The tag is local. Pushing it and publishing the release are network steps.

1. Set `Version = "1.0.0"` in `internal/buildinfo/buildinfo.go` and run the tests. **Check:** a local build prints `1.0.0`, and the tag will match the code.
2. If `git status` says this is not a repository, run `git init` first. Add `.github/workflows/release.yml`, run `git add .github/workflows/release.yml`, then run `git diff --cached --check` locally. **Check:** the command exits `0` and prints no whitespace error.
3. Commit the release files, tag the commit `v1.0.0` and push the tag. The commit and tag are local; the push is the network step. **Check:** the Actions run has three green build jobs.
4. Download every artifact on a matching OS or clean VM. **Check:** each binary runs, adds a folder, reads a chapter and prints `1.0.0` in the version line.
5. Publish only after every artifact passes. **Check:** the draft becomes public without moving the tag.
6. If one artifact fails, fix it and tag `v1.0.0-rc2`. **Check:** the failed `v1.0.0` tag still points at the same commit.

The release is a draft until step 5. That pause is the safety net: a broken public release cannot be untagged without confusing everyone who downloaded it.

## Check your work

- [ ] The tag and `internal/buildinfo.Version` agree on `1.0.0`.
- [ ] The workflow builds Linux, Windows and macOS.
- [ ] The release is a draft before testing.
- [ ] Three artifacts and one checksum file are present.
- [ ] Every artifact was run on its own OS.
- [ ] No published tag was moved.

## If it fails

- **About says `dev`:** the release build did not pass the `buildinfo.Version` flag; check the full module path in `-X`.
- **The checksum file is missing:** run `sha256sum *` inside `dist` before the release step.
- **A Windows binary has no `.exe`:** keep `ext: ".exe"` in that matrix row and use `${{ matrix.ext }}` in `-o`.
- **The tag points at the wrong commit:** do not move a published tag; create `v1.0.0-rc2`.
- **One artifact will not start:** test on a clean VM before you publish, not after.

## Next

[Lesson 70 ,  Capstone](70-capstone.md)
