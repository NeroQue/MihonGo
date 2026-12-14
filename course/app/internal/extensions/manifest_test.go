package extensions

import (
	"strings"
	"testing"
)

func validManifest() Manifest {
	return Manifest{
		ID:      "example",
		Name:    "Example Source",
		Version: "1.2.3",
		BaseURL: "https://example.test",
		Endpoints: Endpoints{
			Search:   "/search?q={query}&page={page}",
			Series:   "/series/{id}",
			Chapters: "/series/{id}/chapters",
			Pages:    "/chapters/{id}/pages",
		},
	}
}

func TestManifestValidate(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Manifest)
		want   string
	}{
		{"valid", func(*Manifest) {}, ""},
		{"uppercase id", func(m *Manifest) { m.ID = "Example" }, "invalid id"},
		{"empty name", func(m *Manifest) { m.Name = " " }, "empty name"},
		{"bad version", func(m *Manifest) { m.Version = "1.2" }, "invalid version"},
		{"bad scheme", func(m *Manifest) { m.BaseURL = "ftp://example.test" }, "http or https"},
		{"no host", func(m *Manifest) { m.BaseURL = "https:///api" }, "no host"},
		{"userinfo", func(m *Manifest) { m.BaseURL = "https://user:pass@example.test" }, "user"},
		{"base query", func(m *Manifest) { m.BaseURL = "https://example.test?x=1" }, "query"},
		{"relative endpoint", func(m *Manifest) { m.Endpoints.Search = "search" }, "start with /"},
		{"space endpoint", func(m *Manifest) { m.Endpoints.Pages = "/pages/{id} x" }, "space"},
		{"fragment endpoint", func(m *Manifest) { m.Endpoints.Series = "/series#top" }, "fragment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := validManifest()
			tt.change(&m)
			err := m.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestIndexValidate(t *testing.T) {
	index := Index{Version: 1, Extensions: []Entry{{
		ID: "example", Name: "Example", Version: "1.2.3", ManifestURL: "https://example.test/manifest.json",
	}}}
	if err := index.Validate(); err != nil {
		t.Fatal(err)
	}

	index.Version = 2
	if err := index.Validate(); err == nil {
		t.Fatal("wanted a version error")
	}
	index.Version = 1
	index.Extensions = append(index.Extensions, index.Extensions[0])
	if err := index.Validate(); err == nil || !strings.Contains(err.Error(), "repeats") {
		t.Fatalf("Validate() = %v", err)
	}
}
