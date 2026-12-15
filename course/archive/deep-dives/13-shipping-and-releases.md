> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 13 — Shipping: builds, packaging, releases

**Goal:** put the app in someone else's hands. Builds for three platforms, versioned, documented, licensed correctly, and released with checksums.

**Time:** 6–8 hours (plus waiting for CI).

**Builds:** `FyneApp.toml`, icons, a release workflow, `LICENSE`, `THIRD_PARTY_NOTICES`, README, and a tagged v1.0.

---

## Repo reading

| File | Read for |
|---|---|
| `build.bat` | a hard-coded MSYS path, two builds, no version, no icon. |
| `go.mod` | the AGPL dependency and no licence file in the repo. |
| `cmd/mihongo/main.go` | `-H=windowsgui`, CGO, logs next to the binary. |
| `.gitignore` | `logs/` missing; `*.exe` ignored but not `dist/` (F-13). |

---

## 1. Versioning

Semantic versioning: `MAJOR.MINOR.PATCH`.

- MAJOR for a breaking change in the library file format that cannot migrate.
- MINOR for features.
- PATCH for fixes.

Inject at build time:

```go
package buildinfo

var (
    Version = "dev"
    Commit  = "none"
    Date    = "unknown"
)
```

```bash
go build -ldflags "-s -w \
  -X github.com/you/yomu/internal/buildinfo.Version=$VERSION \
  -X github.com/you/yomu/internal/buildinfo.Commit=$GITHUB_SHA \
  -X github.com/you/yomu/internal/buildinfo.Date=$(date -u +%FT%TZ)" \
  ./cmd/yomu
```

Show it in About and log it at startup (`slog.Info("starting", "version", buildinfo.Version, "commit", buildinfo.Commit)`). `debug.ReadBuildInfo()` also gives VCS metadata if you build inside a repo — useful, but explicit `-X` is more reliable in CI.

## 2. Fyne packaging

`fyne` CLI (from `fyne.io/tools`) builds platform bundles and picks up metadata from `FyneApp.toml`:

```toml
[Details]
Icon = "assets/icon.png"
Name = "Yomu"
ID = "com.you.yomu"
Version = "1.0.0"
Build = 1
Website = "https://github.com/you/yomu"

[Release]
Target = "github.com/you/yomu"
```

```bash
go install fyne.io/tools/cmd/fyne@latest
fyne bundle -package main -o cmd/yomu/bundled.go assets/icon.png   # only if you want the icon embedded in code
fyne package -os windows -icon assets/icon.png -name Yomu
fyne package -os darwin  -icon assets/icon.png -name Yomu
fyne package -os linux   -icon assets/icon.png -name Yomu
```

Icon: 1024×1024 PNG with transparency, readable at 32 px. Test it in the taskbar, not just in the preview.

**The Windows console.** `-ldflags -H=windowsgui` hides the console. Build two binaries: the GUI one for release, a console one for debugging (`Yomu-debug.exe`). The original does this and it is a good habit.

**Logs.** Do not write logs next to the binary (Program Files is read-only). Use `Cache/logs`. Add "Open log folder" in settings — the original's advice to "use the console version" is not a user-facing answer.

## 3. Cross-compiling reality

Fyne needs CGO for GLFW/OpenGL, so cross-compiling from one OS is painful. Options:

| Approach | Works? | Notes |
|---|---|---|
| `GOOS=windows go build` from Linux without a cross C compiler | no | CGO disabled → build fails |
| `fyne-cross` (Docker + zig/ mingw) | yes | one command, slow, good for local release |
| Native CI runners (matrix) | **yes, recommended** | each OS builds its own; simple and reliable |
| `zig cc` as CC | sometimes | version pinning is fragile |

Use the matrix. Three runners, three artifacts, one release. Your local machine builds your platform only.

## 4. Platform specifics

### Windows
- Release: `Yomu.exe` (GUI) built with `-H=windowsgui`.
- Include the Visual C++ runtime? Modern Go + MinGW builds usually need nothing extra, but test on a clean VM.
- Antivirus false positives are common for unsigned Go binaries. Signing (Authenticode) costs money and requires a certificate; if you skip it, document the warning and provide checksums.
- Installer: a portable ZIP is enough for v1. Later, Inno Setup or WiX.
- Test on a machine without Go or MSYS.

### macOS
- `fyne package -os darwin` produces `Yomu.app`.
- Universal binary: build `arm64` and `amd64`, then `lipo -create`. Fyne's tool can do it with `-arch`.
- Without codesigning and notarisation, Gatekeeper blocks the app on other machines. A free Apple Developer account can sign for local use; notarisation needs the paid programme. Document the right-click-Open workaround if you ship unsigned.
- Bundle ID must match the app ID used for preferences.

### Linux
- Provide a tarball with the binary, `yomu.desktop`, and an icon.
- `.desktop` file:

```ini
[Desktop Entry]
Type=Application
Name=Yomu
Exec=yomu %U
Icon=yomu
Categories=Graphics;Viewer;
MimeType=application/vnd.comicbook+zip;application/pdf;
```

- Runtime deps: GL, X11 or Wayland (Fyne handles both in 2.8+). State them in the README.
- AppImage is a nice single-file option (`linuxdeploy` + the Fyne plugin). Flatpak later, if asked.
- Test on a clean VM without Go and with Wayland as well as X11.

## 5. Licences, before you publish

Three files minimum:

1. **`LICENSE`** — your choice. MIT or Apache-2.0 if you want permissiveness; AGPL if you want to keep derivatives open.
2. **`THIRD_PARTY_NOTICES.md`** — generated list of dependencies and their licences.
3. **`docs/adr/0007-licensing.md`** — the decision, including the PDF renderer.

Check every dependency:

```bash
go list -m all
go-licenses report ./... --template=third_party.tmpl   # or a manual pass
```

The blocker: `unipdf` is AGPL-3.0 or commercial. If you keep it, your whole app must be AGPL-3.0 and you must offer source to users who interact with it over a network. If that is not acceptable, ship the permissive build from module 06 (embedded-image extraction via `pdfcpu`) and put the rasteriser behind a build tag.

Fyne is BSD-3. `archiver` is MIT. `nfnt/resize` is ISC but unmaintained; replace it with `golang.org/x/image/draw`. `go.sum` may still list indirect AGPL packages if you leave unipdf in the graph — `go mod tidy` after removing it, and check `go list -m all` again.

## 6. The release workflow

```yaml
name: release
on:
  push:
    tags: ['v*']
permissions:
  contents: write
jobs:
  build:
    strategy:
      matrix:
        include:
          - os: ubuntu-latest
            name: linux-amd64
          - os: windows-latest
            name: windows-amd64
          - os: macos-latest
            name: darwin-universal
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - uses: actions/setup-go@v5
        with: { go-version-file: go.mod, cache: true }
      - name: Linux deps
        if: runner.os == 'Linux'
        run: sudo apt-get update && sudo apt-get install -y libgl1-mesa-dev xorg-dev
      - name: Build
        shell: bash
        run: |
          VERSION="${GITHUB_REF_NAME#v}"
          go build -trimpath -tags desktop \
            -ldflags "-s -w -X github.com/you/yomu/internal/buildinfo.Version=$VERSION" \
            -o "dist/yomu-${{ matrix.name }}" ./cmd/yomu
      - uses: actions/upload-artifact@v4
        with:
          name: yomu-${{ matrix.name }}
          path: dist/*
```

Then a job that downloads all artifacts, computes `sha256sum`, writes `SHA256SUMS.txt`, and creates a GitHub Release with the notes from `CHANGELOG.md`. Use a draft release first, download the artifacts yourself, run them on each OS, then publish.

**Exercise 13.1** — Do a dry run: tag `v0.9.0-rc1`, let CI build, download all three artifacts, and run them on a clean VM or a friend's machine. Fix what breaks before `v1.0.0`.

## 7. Changelog and release notes

`CHANGELOG.md`, Keep a Changelog format:

```markdown
## [1.0.0] - 2026-12-13
### Added
- Paged, RTL and webtoon reading
- Downloads with resume and offline reading
### Fixed
- Library saves are atomic; no data loss on crash
### Changed
- Library file format v1 (imports the legacy `.mihonlib`)
```

Write it as you go, not the night before. Users read it; reviewers judge the project by it.

## 8. Documentation that ships

| File | Contents |
|---|---|
| `README.md` | one-line description, screenshot, install for three OSes, build from source, supported formats, sources policy, keyboard shortcuts, link to `docs/` |
| `docs/ARCHITECTURE.md` | the diagram from module 03 and one paragraph per package |
| `docs/QA.md` | the ten-step manual script |
| `CONTRIBUTING.md` | how to run tests, how to add a source, commit style |
| `LICENSE`, `THIRD_PARTY_NOTICES.md` | legal |
| `.github/ISSUE_TEMPLATE/bug.md` | version, OS, steps, log excerpt (with a redaction note) |

Screenshots: three is enough — library, reader, downloads. Take them at 1× `FYNE_SCALE` so they are readable.

## 9. Updates and telemetry

- **Do not auto-update by downloading and executing binaries.** If you want updates, check the releases API for a newer version and show a link. That is honest and safe.
- **No telemetry by default.** If you ever add it, make it opt-in, document exactly what is sent, and never send titles, paths or queries.
- **Crash reports** are local log files. Give users a button to open the folder, and warn them to read it before pasting (F-11).

## 10. After v1.0

- Keep a `v1.x` branch if you need patch releases.
- Bump the schema only with a migration. Test loading a v1 library in the new build, both directions if possible (forward is easy: refuse; backward is the hard one).
- Keep `govulncheck` weekly. Dependencies age.
- Pin your Fyne minor version; upgrade intentionally and re-run QA.

---

## Checkpoint — M7

- [ ] `FyneApp.toml` with name, ID, version, icon.
- [ ] Icons look right at 32 px and in the taskbar.
- [ ] `-ldflags` inject version, commit, date; About shows them.
- [ ] CI builds Linux, Windows and macOS on a tag and uploads artifacts.
- [ ] You downloaded and ran all three artifacts on a clean machine.
- [ ] `LICENSE` chosen; `THIRD_PARTY_NOTICES.md` generated; no AGPL dependency unless you chose AGPL.
- [ ] README has install, build, formats, shortcuts and source policy.
- [ ] `CHANGELOG.md` covers the release.
- [ ] `v1.0.0` tag exists, with assets and `SHA256SUMS.txt`.
- [ ] Logs live in the cache dir; "Open log folder" works.
- [ ] No telemetry, no auto-exec of downloads.

## Pitfalls

- **Shipping the dev build.** `Version = "dev"` in a release is a support nightmare. Fail the release build if the version is unset.
- **Building on macOS without `-trimpath`.** Local paths leak into the binary.
- **Forgetting Linux GL deps in CI.** The build fails at link time with a wall of undefined symbols.
- **Publishing before testing the artifacts.** The CI binary is not the binary you ran locally.
- **Letting `go mod tidy` add a transitive AGPL package.** Check `go list -m all` after every dependency change.
- **A README that describes v0.3.** Update it in the release PR.

## Resources

- `docs.fyne.io/started/packaging` — `fyne package`, metadata, icons.
- `fyne.io/tools` and `fyne-cross` READMEs.
- Keep a Changelog, Semantic Versioning.
- GitHub Actions docs: matrix builds, artifacts, releases.
- `go doc debug.ReadBuildInfo`.
