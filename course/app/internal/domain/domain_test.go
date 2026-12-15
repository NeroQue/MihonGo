package domain

import "testing"

func TestParseChapterNumber(t *testing.T) {
	tests := []struct {
		in   string
		want float64
	}{
		{"12", 12},
		{"10.5", 10.5},
		{"Chapter 12", 12},
		{"12.5.1", -1},
		{"Extra", -1},
		{"", -1},
		{"-1", -1},
	}
	for _, tt := range tests {
		if got := ParseChapterNumber(tt.in); got != tt.want {
			t.Errorf("ParseChapterNumber(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := (Series{}).Validate(); err == nil {
		t.Fatal("empty series must fail")
	}
	if err := (Series{ID: "s1", Title: "Blue Hour"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Chapter{}).Validate(); err == nil {
		t.Fatal("empty chapter must fail")
	}
	if err := (Chapter{ID: "c1", SeriesID: "s1", PageCount: 2}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestStableIDs(t *testing.T) {
	if LocalSeriesID("/books/Blue Hour") != LocalSeriesID("/books/Blue Hour") {
		t.Fatal("local series ID is not stable")
	}
	if LocalSeriesID("/books/Blue Hour") == LocalSeriesID("/books/Paper Moon") {
		t.Fatal("different paths got the same ID")
	}
	if LocalChapterID("s1", "Chapter 1.cbz") != LocalChapterID("s1", "Chapter 1.cbz") {
		t.Fatal("local chapter ID is not stable")
	}
}
