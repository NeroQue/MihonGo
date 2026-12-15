#!/usr/bin/env python3
"""Generate one Go package per non-Fyne course file snippet and compile it.

Every snippet is a file from a learner's project, not a standalone program.
This tool adds the imports and the neighbouring declarations that the snippet
would have in that project, so the compiler checks the snippet's own code.
"""
import json, os, re, shutil

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
GEN = os.path.join(ROOT, "gen")

# qualifier -> import path
STDLIB = {
    "archive/zip": "archive/zip", "bufio": "bufio", "bytes": "bytes",
    "context": "context", "sha256": "crypto/sha256", "hex": "encoding/hex",
    "json": "encoding/json", "errors": "errors", "fmt": "fmt", "fnv": "hash/fnv",
    "image": "image", "color": "image/color", "draw": "image/draw",
    "jpeg": "image/jpeg", "png": "image/png", "io": "io", "fs": "io/fs",
    "log": "log", "slog": "log/slog", "math": "math", "rand": "math/rand",
    "http": "net/http", "httptest": "net/http/httptest", "url": "net/url",
    "os": "os", "filepath": "path/filepath", "runtime": "runtime",
    "debug": "runtime/debug", "slices": "slices", "sort": "sort",
    "strconv": "strconv", "strings": "strings", "sync": "sync",
    "atomic": "sync/atomic", "testing": "testing", "time": "time",
    "unicode": "unicode", "utf8": "unicode/utf8", "regexp": "regexp",
    "zip": "archive/zip",
}
PROJECT = {
    "domain": "snippetcheck/domain",
    "errs": "snippetcheck/errs",
    "natural": "snippetcheck/natural",
    "httpclient": "snippetcheck/httpclient",
    "sources": "snippetcheck/sources",
    "mangadex": "snippetcheck/mangadex",
}

# Declarations the neighbouring files of a snippet would provide. Each key is
# the name introduced; it is skipped when the snippet itself declares it.
SUPPORT = {
    "Chapter": "type Chapter struct{ ID ChapterID; SeriesID SeriesID; Number string; SortKey float64; Title string; Volume string; Language string; Scanlator string; PublishedAt time.Time; PageCount int; SourceID string; LocalPath string }",
    "Repository": "type Repository interface {\n\tSeries() []domain.Series\n\tGet(domain.SeriesID) (domain.Series, error)\n\tChapters(domain.SeriesID) ([]domain.Chapter, error)\n\tPutSeries(domain.Series) error\n\tPutChapter(domain.Chapter) error\n\tDelete(domain.SeriesID) error\n\tProgress(domain.SeriesID) (domain.Progress, error)\n\tPutProgress(domain.Progress) error\n}",
    "Source": "type Source interface {\n\tInfo() domain.SourceInfo\n\tSearch(ctx context.Context, query string, page int) (domain.Page[domain.Series], error)\n\tSeries(ctx context.Context, id domain.SeriesID) (domain.Series, error)\n\tChapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error)\n\tPages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)\n}",
    "Status": "type Status string",
    "CoverRef": "type CoverRef struct{ Path, URL string }",
    "SeriesID": "type SeriesID string",
    "ChapterID": "type ChapterID string",
    "Origin": "type Origin int\n\nconst (\n\tOriginLocal Origin = iota\n\tOriginRemote\n)",
    "Series": "type Series struct{ ID SeriesID; Title string; AltTitle string; Author []string; Artist []string; Genres []string; Status Status; Summary string; Cover CoverRef; SourceID string; Origin Origin; AddedAt time.Time; UpdatedAt time.Time }",
    "seriesV1": "type seriesV1 struct{ ID string; Title string; AddedAt time.Time }",
    "fromV1": "func fromV1(v seriesV1) domain.Series { return domain.Series{ID: domain.SeriesID(v.ID), Title: v.Title, AddedAt: v.AddedAt} }",
    "chapterV1": "type chapterV1 struct{ ID string; Number string; Pages int }",
    "progressV1": "type progressV1 struct{ ChapterID string; Page int; Finished bool; UpdatedAt time.Time }",
    "fileV1": "type fileV1 struct{ Schema int; SavedAt time.Time; Series []seriesV1; Chapters map[string][]chapterV1; Progress map[string]progressV1 }",
    "Store": "type Store struct{ mu sync.RWMutex; data fileV1; path string; log *slog.Logger; dirty atomic.Bool; saveCh chan struct{}; done chan struct{} }",
    "Flush": "func (s *Store) Flush() error { return nil }",
    "Theme": "type Theme string",
    "Reading": "type Reading struct{ Direction string; Fit string; Gap int; DoublePage bool }",
    "Downloads": "type Downloads struct{ Dir string; Concurrent int; Quality string }",
    "Config": "type Config struct{ Schema int; Theme Theme; LibraryDir string; Reading Reading; Downloads Downloads; Sources []string; Language string; WindowW, WindowH int }",
    "Validate": "func (c Config) Validate() error { return nil }",
    "ConfigStore": "type ConfigStore struct{ mu sync.Mutex; timerMu sync.Mutex; value Config; dirty atomic.Bool; save func(Config) error; timer *time.Timer }",
    "scheduleSave": "func (c *ConfigStore) scheduleSave() {}",
    "currentSchema": "const currentSchema = 1",
    "migrations": "var migrations = map[int]func([]byte) ([]byte, error){}",
    "isJunk": "func isJunk(name string) bool { return false }",
    "isImageName": "func isImageName(name string) bool { return true }",
    "Kind": "type Kind int\n\nconst (\n\tKindUnknown Kind = iota\n\tKindFolder\n\tKindCBZ\n\tKindPDF\n\tKindRAR\n\tKindImage\n)",
    "sniffZip": "func sniffZip(path string) (Kind, error) { return KindCBZ, nil }",
    "imageKind": "func imageKind(head []byte) Kind { return KindUnknown }",
    "Client": "type Client struct{ hc *http.Client; ua string; retries int; log *slog.Logger; limiter interface{ Wait(context.Context) error } }\n\nfunc (c *Client) backoff(ctx context.Context, attempt int, wait time.Duration) {}",
    "retryable": "func retryable(status int) bool { return status == 429 || status >= 500 }",
    "retryAfter": "func retryAfter(resp *http.Response) time.Duration { return 0 }",
    "HTTPError": "type HTTPError struct{ Status int; URL, Body string }\n\nfunc (e *HTTPError) Error() string { return e.URL }",
    "tagDTO": "type tagDTO struct{}",
    "relDTO": "type relDTO struct{}",
    "Search": "type Search struct{ reg *Registry }",
    "Result": "type Result struct{ Source domain.SourceInfo; Items []domain.Series; Err error }",
    "Events": "type Events struct {\n\tmu sync.RWMutex\n\tnext int\n\tfuncs map[int]func(domain.Event)\n}\n\nfunc (e *Events) Subscribe(fn func(domain.Event)) (cancel func()) {\n\te.mu.Lock()\n\tif e.funcs == nil { e.funcs = make(map[int]func(domain.Event)) }\n\te.next++\n\tid := e.next\n\te.funcs[id] = fn\n\te.mu.Unlock()\n\treturn func() { e.mu.Lock(); delete(e.funcs, id); e.mu.Unlock() }\n}\n\nfunc (e *Events) Emit(ev domain.Event) {\n\te.mu.RLock()\n\tfns := make([]func(domain.Event), 0, len(e.funcs))\n\tfor _, fn := range e.funcs { fns = append(fns, fn) }\n\te.mu.RUnlock()\n\tfor _, fn := range fns { fn(ev) }\n}",
    "Registry": "type Registry struct {\n\tmu sync.RWMutex\n\tsources map[string]Source\n}\n\nfunc (r *Registry) Add(s Source) {\n\tr.mu.Lock()\n\tdefer r.mu.Unlock()\n\tif r.sources == nil { r.sources = make(map[string]Source) }\n\tr.sources[s.Info().ID] = s\n}\n\nfunc (r *Registry) All() []Source {\n\tr.mu.RLock()\n\tdefer r.mu.RUnlock()\n\tout := make([]Source, 0, len(r.sources))\n\tfor _, s := range r.sources { out = append(out, s) }\n\treturn out\n}\n\nfunc (r *Registry) Get(id string) (Source, bool) {\n\tr.mu.RLock()\n\tdefer r.mu.RUnlock()\n\ts, ok := r.sources[id]\n\treturn s, ok\n}",
    "Direction": "type Direction int\n\nconst (\n\tLTR Direction = iota\n\tRTL\n\tWebtoon\n)",
    "Fit": "type Fit int\n\nconst (\n\tFitWidth Fit = iota\n\tFitHeight\n\tFitOriginal\n\tFitCustom\n)",
    "State": "type State struct {\n\tIndex int\n\tTotal int\n\tChapter domain.Chapter\n\tDirection Direction\n\tFit Fit\n\tZoom float32\n\tOffset image.Point\n\tSpread bool\n\tChrome bool\n}",
    "Next": "func Next(s State) (State, bool) { return s, false }",
    "ZoomAt": "func ZoomAt(s State, factor float32, cursor, viewport image.Point) State {\n\ts.Offset = cursor.Sub(image.Pt(int(float32(cursor.X-s.Offset.X)*factor), int(float32(cursor.Y-s.Offset.Y)*factor)))\n\ts.Zoom *= factor\n\treturn s\n}",
    "Compare": "func Compare(a, b string) int { return strings.Compare(a, b) }",
    "WriteAtomic": "func WriteAtomic(path string, data []byte, perm fs.FileMode) error { return os.WriteFile(path, data, perm) }",
}

def declared(src):
    names = set(re.findall(r"(?m)^type\s+(\w+)", src))
    names |= set(re.findall(r"(?m)^func\s+(?:\([^)]*\)\s*)?(\w+)", src))
    names |= set(re.findall(r"(?m)^var\s+(\w+)", src))
    names |= set(re.findall(r"(?m)^const\s+(\w+)", src))
    for m in re.finditer(r"(?ms)^var\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm:
                names.add(mm.group(1))
    for m in re.finditer(r"(?ms)^const\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm:
                names.add(mm.group(1))
    return names

def names_in(src):
    names = set(re.findall(r"(?m)^type\s+(\w+)", src))
    names |= set(re.findall(r"(?m)^func\s+(?:\([^)]*\)\s*)?(\w+)", src))
    names |= set(re.findall(r"(?m)^var\s+(\w+)", src))
    names |= set(re.findall(r"(?m)^const\s+(\w+)", src))
    for m in re.finditer(r"(?ms)^const\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm:
                names.add(mm.group(1))
    return names

def symbols_in(src):
    out = []
    for m in re.finditer(r"(?m)^type\s+(\w+)", src):
        out.append((m.group(1), "type", ""))
    for m in re.finditer(r"(?m)^func\s*\(\s*\w*\s*\*?(\w+)\s*\)\s*(\w+)", src):
        out.append((m.group(2), "method", m.group(1)))
    for m in re.finditer(r"(?m)^func\s+(\w+)", src):
        out.append((m.group(1), "func", ""))
    for m in re.finditer(r"(?m)^var\s+(\w+)", src):
        out.append((m.group(1), "var", ""))
    for m in re.finditer(r"(?m)^const\s+(\w+)", src):
        out.append((m.group(1), "const", ""))
    for m in re.finditer(r"(?ms)^var\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm and mm.group(1) != "_":
                out.append((mm.group(1), "var", ""))
    for m in re.finditer(r"(?ms)^const\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm and mm.group(1) != "_":
                out.append((mm.group(1), "const", ""))
    return out

def body_is_library_test(raw):
    """A package test is part of a two-file lab, not a standalone snippet."""
    return bool(re.search(r"(?m)^package\s+library\s*$", raw) and re.search(r"(?m)^func\s+Test", raw))

def main():
    man = json.load(open(os.path.join(ROOT, "manifest.json")))
    shutil.rmtree(GEN, ignore_errors=True)
    os.makedirs(GEN)
    made, skipped, records = [], [], []
    for m in man:
        if m["kind"] != "file":
            continue
        raw = open(os.path.join(ROOT, "blocks", "b%03d" % m["id"], "snippet.go.txt")).read()
        if body_is_library_test(raw):
            skipped.append((m["id"], m["file"], "multi-file library test; run in its lesson module"))
            continue
        body = re.sub(r"(?m)^package\s+\w+\s*\n", "", raw, count=1)
        if re.match(r"\s*//go:build", body) and not re.search(r"(?m)^(func|type|var|const)\b", body):
            skipped.append((m["id"], m["file"], "build-tag excerpt, no Go declarations"))
            continue
        names = declared(body)
        # Qualifiers in comments are not uses.
        code = re.sub(r"//[^\n]*", "", body)
        code = re.sub(r"/\*.*?\*/", "", code, flags=re.S)
        quals = set(re.findall(r"(?<!\.)\b([a-z][a-z0-9_]*)\.", code))
        has_imports = re.search(r'(?m)^import\s*(\(|")', body) is not None
        needed = []
        for q in sorted(quals):
            if q in PROJECT:
                needed.append(PROJECT[q])
            elif q in STDLIB:
                needed.append(STDLIB[q])
        imports = ""
        if needed and not has_imports:
            imports = "import (\n" + "".join('\t"%s"\n' % i for i in needed) + ")\n\n"
        pkg = "b%03d" % m["id"]
        d = os.path.join(GEN, pkg)
        os.makedirs(d)
        with open(os.path.join(d, "snippet.go"), "w") as f:
            f.write("package %s\n\n%s%s\n" % (pkg, imports, body))
        wanted = set()
        for key, chunk in SUPPORT.items():
            if key in names:
                continue
            if re.match(r"\s*func\s*\(", chunk):
                hit = re.search(r"\b%s\b" % re.escape(key), code)  # method calls: x.Name
            else:
                hit = re.search(r"(?<!\.)\b%s\b" % re.escape(key), code)
            if hit:
                wanted.add(key)
        changed = True
        while changed:
            changed = False
            for key in list(wanted):
                for dep in SUPPORT:
                    if dep in wanted or dep in names:
                        continue
                    if re.search(r"(?<!\.)\b%s\b" % re.escape(dep), SUPPORT[key]):
                        wanted.add(dep)
                        changed = True
        support = [(k, SUPPORT[k]) for k in sorted(wanted)]
        support_names = set()
        support_symbols = []
        for _, chunk in support:
            support_names |= names_in(chunk)
            support_symbols.extend(symbols_in(chunk))
        records.append({"pkg": pkg, "id": m["id"], "file": m["file"],
                        "keys": [k for k, _ in support],
                        "names": sorted(support_names),
                        "symbols": support_symbols})
        if support:
            with open(os.path.join(d, "support.go"), "w") as f:
                f.write("package %s\n\n" % pkg)
                f.write('import (\n\t"context"\n\t"image"\n\t"io"\n\t"io/fs"\n\t"log/slog"\n\t"net/http"\n\t"os"\n\t"strings"\n\t"sync"\n\t"sync/atomic"\n\t"testing"\n\t"time"\n\n\t"snippetcheck/domain"\n)\n\n')
                f.write("var (\n\t_ = context.Background\n\t_ = image.Point{}\n\t_ = slog.Info\n\t_ = http.MethodGet\n\t_ = io.Reader(nil)\n\t_ = testing.Short\n\t_ = fs.FileMode(0)\n\t_ = os.WriteFile\n\t_ = strings.Compare\n\t_ = sync.Mutex{}\n\t_ = atomic.Bool{}\n\t_ = time.Now\n\t_ = domain.Series{}\n)\n\n")
                f.write("\n\n".join(c for _, c in support) + "\n")
        made.append((m["id"], m["file"], pkg, len(needed), has_imports))
    json.dump(records, open(os.path.join(GEN, "support.json"), "w"), indent=1)
    print("generated %d packages, skipped %d" % (len(made), len(skipped)))
    for row in skipped:
        print("SKIP %3d %-45s %s" % row)
    for row in made:
        print("%3d %-45s pkg=%s added=%d ownimports=%s" % row)

if __name__ == "__main__":
    main()
