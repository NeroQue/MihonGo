package ui

import (
	"testing"

	"example.com/yomu/internal/domain"
)

func TestApplyFiltersByQuery(t *testing.T) {
	list := []domain.Series{{Title: "Berserk"}, {Title: "Naruto"}}
	got := Apply(list, "ber", FilterAll, SortTitle)
	if len(got) != 1 || got[0].Title != "Berserk" {
		t.Fatalf("got %+v", got)
	}
}
