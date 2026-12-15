package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func newReg(t *testing.T) *Registry {
	t.Helper()
	r, err := New(filepath.Join(t.TempDir(), "plugins.json"), []Descriptor{
		{Name: "hello", Version: "1.0", Description: "says hi", Init: func(cfg map[string]any) error { return nil }},
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := New("", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestMissingFileCreatesState(t *testing.T) {
	r, err := New(filepath.Join(t.TempDir(), "p.json"), []Descriptor{{Name: "a", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	list := r.List()
	if len(list) != 1 || list[0].Name != "a" {
		t.Fatalf("list: %+v", list)
	}
	if list[0].Enabled {
		t.Fatal("expected disabled by default")
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	r, _ := New(path, []Descriptor{{Name: "a", Version: "1"}})
	r.Enable("a")
	r2, err := New(path, []Descriptor{{Name: "a", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !r2.IsEnabled("a") {
		t.Fatal("expected enabled after reload")
	}
}

func TestEnableDisableUnknown(t *testing.T) {
	r := newReg(t)
	if err := r.Enable("nope"); err == nil {
		t.Fatal("expected error")
	}
	if err := r.Enable("hello"); err != nil {
		t.Fatal(err)
	}
	if !r.IsEnabled("hello") {
		t.Fatal("expected enabled")
	}
	if err := r.Disable("hello"); err != nil {
		t.Fatal(err)
	}
	if r.IsEnabled("hello") {
		t.Fatal("expected disabled")
	}
}

func TestConfigure(t *testing.T) {
	r := newReg(t)
	if err := r.Configure("hello", map[string]any{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	p, _ := r.Get("hello")
	if p.Config["k"] != "v" {
		t.Fatalf("config: %+v", p.Config)
	}
	if err := r.Configure("nope", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestRun(t *testing.T) {
	r := newReg(t)
	if err := r.Run("hello"); err == nil {
		t.Fatal("expected error when disabled")
	}
	r.Enable("hello")
	if err := r.Run("hello"); err != nil {
		t.Fatal(err)
	}
	if err := r.Run("nope"); err == nil {
		t.Fatal("expected error")
	}
}

func TestCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	if _, err := New(path, nil); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestListSorted(t *testing.T) {
	r, _ := New(filepath.Join(t.TempDir(), "p.json"), []Descriptor{
		{Name: "z", Version: "1"}, {Name: "a", Version: "1"},
	})
	list := r.List()
	if len(list) != 2 || list[0].Name != "a" || list[1].Name != "z" {
		t.Fatalf("sorted: %+v", list)
	}
}