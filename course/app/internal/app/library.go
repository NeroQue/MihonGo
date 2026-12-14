package app

import (
	"context"
	"fmt"

	"example.com/yomu/internal/domain"
)

type Library struct {
	repo Repository
	scan Scanner
	save Saver
}

func NewLibrary(repo Repository, scan Scanner, save Saver) *Library {
	return &Library{repo: repo, scan: scan, save: save}
}

func (l *Library) AddLocal(ctx context.Context, path string) (domain.Series, error) {
	if err := ctx.Err(); err != nil {
		return domain.Series{}, err
	}
	series, chapters, err := l.scan.ScanSeries(path)
	if err != nil {
		return domain.Series{}, fmt.Errorf("scan %q: %w", path, err)
	}
	if existing, err := l.repo.Get(series.ID); err == nil {
		return existing, nil
	}
	if err := l.repo.PutSeries(series); err != nil {
		return domain.Series{}, err
	}
	for _, ch := range chapters {
		if err := l.repo.PutChapter(ch); err != nil {
			return domain.Series{}, err
		}
	}
	if err := l.save.Save(); err != nil {
		return domain.Series{}, fmt.Errorf("save library: %w", err)
	}
	return series, nil
}
