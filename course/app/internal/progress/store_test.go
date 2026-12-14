package progress

import (
	"testing"
	"time"

	"example.com/yomu/internal/domain"
)

type fakeRepo struct {
	data map[domain.SeriesID]domain.Progress
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{data: make(map[domain.SeriesID]domain.Progress)}
}

func (f *fakeRepo) AllProgress() ([]domain.Progress, error) {
	out := make([]domain.Progress, 0, len(f.data))
	for _, p := range f.data {
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeRepo) PutProgress(p domain.Progress) error {
	f.data[p.SeriesID] = p
	return nil
}

func TestSaveAndFlush(t *testing.T) {
	repo := newFakeRepo()
	st := New(repo)
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	st.now = func() time.Time { return now }
	st.Save(domain.Progress{SeriesID: "s1", ChapterID: "c1", Page: 2, Total: 10})
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}
	got, ok := repo.data["s1"]
	if !ok || got.Page != 2 || !got.UpdatedAt.Equal(now) {
		t.Fatalf("progress = %+v", got)
	}
	if list := st.Continue(5); len(list) != 1 {
		t.Fatalf("continue = %+v", list)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestFinish(t *testing.T) {
	repo := newFakeRepo()
	st := New(repo)
	st.Finish(domain.Progress{SeriesID: "s1", ChapterID: "c1", Total: 5})
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}
	got := repo.data["s1"]
	if !got.Finished || got.Page != 4 {
		t.Fatalf("finished progress = %+v", got)
	}
	if list := st.Continue(5); len(list) != 0 {
		t.Fatalf("finished record is in continue: %+v", list)
	}
	_ = st.Close()
}
