# Cookbook

Small, correct patterns you will retype often. Copy the idea, type the code, adapt the names. The modules explain **why**; this page is the **what**. If a snippet here and a module disagree, the module wins.

---

## App skeleton

```go
package main

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/container"
)

func main() {
    a := app.NewWithID("com.you.yomu")
    w := a.NewWindow("Yomu")
    w.SetContent(container.NewBorder( /*top*/ nil, /*bottom*/ nil, /*left*/ nil, /*right*/ nil,
        container.NewCenter(/*content*/)))
    w.Resize(fyne.NewSize(1200, 800))
    w.CenterOnScreen()
    w.ShowAndRun()
}
```

## Weekday rule: no Fyne outside `internal/ui`

If another package needs to show something, it returns an error or data. The UI decides how to present it. This one rule prevents most layering regressions.

---

## Work off the UI thread, then come back

```go
go func() {
    items, err := src.Search(ctx, query, 0)   // no Fyne calls
    fyne.Do(func() {                          // safe: app goroutine
        if gen != s.gen() { return }          // stale result
        s.state.Status = StatusReady
        s.state.Items = items
        s.state.Err = err
        s.render()
    })
}()
```

Never call `Refresh`, `SetText`, `Show`, `Hide` or build dialogs outside `fyne.Do`.

## Guard against double clicks

```go
btn.OnTapped = func() {
    if s.busy.CompareAndSwap(false, true) { return } // already running
    btn.Disable()
    go func() {
        defer fyne.Do(func() { s.busy.Store(false); btn.Enable() })
        s.run()
    }()
}
```

Or simply disable the button until the result arrives; the spin is enough for most cases.

---

## Debounced search

```go
type Debounce struct {
    mu sync.Mutex
    t  *time.Timer
}

func (d *Debounce) Do(after time.Duration, fn func()) {
    d.mu.Lock()
    defer d.mu.Unlock()
    if d.t != nil { d.t.Stop() }
    d.t = time.AfterFunc(after, fn)
}
```

Use 300 ms. Cancel the previous request with a context; drop stale results with a generation.

## Bounded workers

```go
sem := make(chan struct{}, 4)
var wg sync.WaitGroup
for _, job := range jobs {
    wg.Add(1)
    go func(j Job) {
        defer wg.Done()
        select {
        case sem <- struct{}{}:
        case <-ctx.Done():
            return
        }
        defer func() { <-sem }()
        process(j)
    }(job)
}
wg.Wait()
```

A pool with long-lived workers is better for scanning thousands of directories; a semaphore is enough for a handful of pages.

---

## Virtualised list with typed rows

```go
type row struct {
    widget.BaseWidget
    title *widget.Label
    meta  *widget.Label
}

func newRow() *row {
    r := &row{title: widget.NewLabel(""), meta: widget.NewLabel("")}
    r.ExtendBaseWidget(r)
    return r
}

func (r *row) CreateRenderer() fyne.WidgetRenderer {
    return widget.NewSimpleRenderer(container.NewVBox(r.title, r.meta))
}

func (r *row) Update(c domain.Chapter) {
    r.title.SetText(c.Title)
    r.meta.SetText(fmt.Sprintf("Vol %s · Ch %s · %s", c.Volume, c.Number, c.PublishedAt.Format("2006-01-02")))
}

list := widget.NewList(
    func() int { return len(chapters) },
    func() fyne.CanvasObject { return newRow() },
    func(i widget.ListItemID, o fyne.CanvasObject) { o.(*row).Update(chapters[i]) },
)
```

`Update` must set everything: rows are reused for different items.

## Custom widget, minimal

```go
type badge struct {
    widget.BaseWidget
    text  string
    label *widget.Label
    bg    *canvas.Rectangle
}

func newBadge(text string) *badge {
    b := &badge{text: text}
    b.ExtendBaseWidget(b)
    return b
}

func (b *badge) CreateRenderer() fyne.WidgetRenderer {
    b.label = widget.NewLabel(b.text)
    b.bg = canvas.NewRectangle(theme.PrimaryColor())
    b.bg.CornerRadius = 4
    return widget.NewSimpleRenderer(container.NewStack(b.bg, container.NewPadded(b.label)))
}
```

No layout maths. If you need it, write a `fyne.Layout` separately and test it with fixed sizes.

---

## LRU by bytes

```go
type entry struct {
    key  string
    res  fyne.Resource
    size int64
}

type LRU struct {
    mu    sync.Mutex
    order *list.List
    items map[string]*list.Element
    used  int64
    max   int64
}

func (l *LRU) Get(k string) (fyne.Resource, bool) {
    l.mu.Lock(); defer l.mu.Unlock()
    if e, ok := l.items[k]; ok {
        l.order.MoveToFront(e)
        return e.Value.(*entry).res, true
    }
    return nil, false
}

func (l *LRU) Put(k string, r fyne.Resource) {
    size := int64(len(r.Content()))
    l.mu.Lock(); defer l.mu.Unlock()
    if e, ok := l.items[k]; ok { l.order.MoveToFront(e); return }
    e := l.order.PushFront(&entry{key: k, res: r, size: size})
    l.items[k] = e
    l.used += size
    for l.used > l.max && l.order.Len() > 1 {
        back := l.order.Back()
        l.order.Remove(back)
        it := back.Value.(*entry)
        delete(l.items, it.key)
        l.used -= it.size
    }
}
```

Cap thumbnails at ~96 MB. Key by path plus mtime plus width.

## Natural sort

```go
package natural

import (
    "cmp"
    "strconv"
)

func Compare(a, b string) int {
    for len(a) > 0 && len(b) > 0 {
        ad, bd := isDigit(a[0]), isDigit(b[0])
        switch {
        case ad && bd:
            an, aRest := number(a)
            bn, bRest := number(b)
            if an != bn {
                return cmp.Compare(an, bn)
            }
            a, b = aRest, bRest
        case ad:
            return -1
        case bd:
            return 1
        case a[0] != b[0]:
            return cmp.Compare(a[0], b[0])
        default:
            a, b = a[1:], b[1:]
        }
    }
    return cmp.Compare(len(a), len(b))
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// number reads the leading digit run of s and returns its value and the rest.
func number(s string) (int, string) {
    i := 0
    for i < len(s) && isDigit(s[i]) {
        i++
    }
    n, err := strconv.Atoi(s[:i])
    if err != nil { // digit run too long for int: sort late, do not panic
        n = 1 << 30
    }
    return n, s[i:]
}
```

Equal keys exist (`1` vs `001`). Break ties with a full-string compare at the call site.

```go
package natural

func Less(a, b string) bool { return Compare(a, b) < 0 }
```

`Less` is the name the rest of the course uses; `Compare` is there when you need the sign. Test against `2.png` vs `10.png`, `001` vs `1`, `ch9` vs `ch10`, and an empty string.

---

## Atomic file write

```go
func WriteAtomic(path string, data []byte, perm fs.FileMode) error {
    dir := filepath.Dir(path)
    f, err := os.CreateTemp(dir, ".tmp-*")
    if err != nil { return err }
    name := f.Name()
    defer os.Remove(name)
    if _, err = f.Write(data); err == nil {
        err = f.Sync()
    }
    if cerr := f.Close(); err == nil { err = cerr }
    if err != nil { return err }
    if err = os.Chmod(name, perm); err != nil { return err }
    return os.Rename(name, path)
}
```

Then sync the directory on Unix. Add a `.bak` rename before the write if you want yesterday's copy.

## Config update, one path

```go
type ConfigStore struct {
    mu      sync.Mutex
    timerMu sync.Mutex
    value   Config
    dirty   atomic.Bool
    save    func(Config) error
    timer   *time.Timer
}

func (c Config) Validate() error {
    switch c.Theme {
    case "system", "light", "dark":
        return nil
    default:
        return fmt.Errorf("theme: %q", c.Theme)
    }
}

func (c *ConfigStore) Update(fn func(*Config) error) error {
    c.mu.Lock()
    next := c.value
    if err := fn(&next); err != nil { c.mu.Unlock(); return err }
    if err := next.Validate(); err != nil { c.mu.Unlock(); return err }
    c.value = next
    c.mu.Unlock()

    c.dirty.Store(true)
    c.scheduleSave()
    return nil
}

func (c *ConfigStore) scheduleSave() {
    c.timerMu.Lock()
    defer c.timerMu.Unlock()
    if c.timer != nil { c.timer.Stop() }
    c.timer = time.AfterFunc(300*time.Millisecond, func() {
        c.mu.Lock()
        snapshot := c.value
        c.mu.Unlock()
        c.dirty.Store(false)
        if c.save != nil {
            if err := c.save(snapshot); err != nil { slog.Error("save config", "err", err) }
        }
    })
}
```

`Config` is plain JSON data (module 05); `ConfigStore` is the single owner. Callers cannot set half a state, and the save is debounced: the timer is reset on every update, so a burst of changes writes once. Wire `save` at construction to the cookbook's atomic write.

---

## HTTP test server

```go
func TestSearch(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Query().Get("title") != "berserk" {
            t.Errorf("query = %q", r.URL.RawQuery)
        }
        w.Header().Set("Content-Type", "application/json")
        io.WriteString(w, `{"data":[{"id":"1","attributes":{"title":{"en":"Berserk"}}}]}`)
    }))
    defer srv.Close()

    src := mangadex.New(httpclient.New(), srv.URL)
    got, err := src.Search(context.Background(), "berserk", 0)
    if err != nil { t.Fatal(err) }
    if len(got.Items) != 1 || got.Items[0].Title != "Berserk" { t.Fatalf("got %+v", got) }
}
```

Test retry by returning 429 once, then 200, and asserting two requests arrived.

## Fyne headless test

```go
func TestNav(t *testing.T) {
    a := test.NewApp()
    defer a.Quit()
    w := a.NewWindow("t")
    r := newRouter(w)
    test.Tap(r.searchButton)
    if r.route.Kind != RouteSearch { t.Fatalf("route = %v", r.route) }
}
```

Keep UI tests few. Put logic in the state struct and test that instead.

---

## File and folder pickers

```go
dialog.ShowFileOpen(func(rc fyne.URIReadCloser, err error) {
    if err != nil || rc == nil { return }
    defer rc.Close()
    path := rc.URI().Path()
    ...
}, w)

dialog.ShowFolderOpen(func(dir fyne.ListableURI, err error) {
    if err != nil || dir == nil { return }
    ...
}, w)
```

Never do I/O inside the callback before returning: copy the path, close the reader, then start a goroutine.

## Fullscreen and close

```go
w.SetFullScreen(!w.FullScreen())
w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
    if ev.Name == fyne.KeyEscape && w.FullScreen() { w.SetFullScreen(false) }
})
w.SetCloseIntercept(func() {
    go func() {
        saveProgress()
        cancelWork()
        fyne.Do(func() { w.Close() })
    }()
})
```

Set the close intercept once. Structure shutdown in `App`, not in each window.

## Theme colours that always look right

This is the single home for the theme. Module 02 explains the rules; do not keep a second copy.

```go
type Theme struct{ fyne.Theme }

func (t Theme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
    dark := v == theme.VariantDark
    switch n {
    case theme.ColorNameBackground:
        if dark { return col(18, 18, 20) }
        return col(250, 250, 250)
    case theme.ColorNameForeground:
        if dark { return col(240, 240, 240) }
        return col(33, 33, 33)
    case theme.ColorNameInputBackground:
        if dark { return col(30, 30, 34) }
        return col(255, 255, 255)
    case theme.ColorNameSelection:
        return colA(0, 120, 215, 80)
    case theme.ColorNameDisabled:
        if dark { return col(90, 90, 95) }
        return col(160, 160, 160)
    case theme.ColorNamePrimary:
        return col(0, 120, 215)
    }
    return t.Theme.Color(n, v)
}

func (t Theme) Size(n fyne.ThemeSizeName) float32 { return t.Theme.Size(n) }

func (t Theme) Font(s fyne.TextStyle) fyne.Resource { return t.Theme.Font(s) }

func (t Theme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.Theme.Icon(n) }

func col(r, g, b uint8) color.Color { return color.NRGBA{r, g, b, 255} }
func colA(r, g, b, a uint8) color.Color { return color.NRGBA{r, g, b, a} }
```

Check contrast in both variants. `theme.ColorNameHover` and `Pressed` too, or buttons feel dead.

---

## Log once, at the boundary

```go
slog.Info("search", "source", src.Info().ID, "q", q, "results", len(items), "took", d)
slog.Warn("search failed", "source", src.Info().ID, "err", err)
```

No `fmt.Println` in library code. No environment dumps. Shorten home paths to `~`.

## Error classification at the edge

```go
var httpErr *httpclient.HTTPError
switch {
case errors.Is(err, context.Canceled):
    return // user moved on; no message
case errors.Is(err, errs.ErrUnsupported):
    dialog.ShowInformation("Not supported", "This file type is not supported yet.", w)
case errors.As(err, &httpErr) && httpErr.Status == 429:
    s.state.Err = "The source is rate limiting us. Try again in a minute."
default:
    s.log.Error("open series", "err", err)
    s.state.Err = "Could not open this series."
}
s.render()
```

Never show a raw stack trace to a user. Keep it in the log.
