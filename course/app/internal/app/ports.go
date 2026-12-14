package app

import "example.com/yomu/internal/domain"

type Repository interface {
	Series() []domain.Series
	Get(domain.SeriesID) (domain.Series, error)
	Chapters(domain.SeriesID) ([]domain.Chapter, error)
	PutSeries(domain.Series) error
	PutChapter(domain.Chapter) error
	Delete(domain.SeriesID) error
	Progress(domain.SeriesID) (domain.Progress, error)
	PutProgress(domain.Progress) error
}

type Scanner interface {
	ScanSeries(root string) (domain.Series, []domain.Chapter, error)
}

type Saver interface {
	Save() error
}

type LibraryQuery interface {
	AllChapters() ([]domain.Chapter, error)
	AllProgress() ([]domain.Progress, error)
	Continue(limit int) ([]domain.Progress, error)
}
