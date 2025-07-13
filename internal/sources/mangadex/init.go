package mangadex

import (
	"github.com/NeroQue/MihonGo/internal/sources"
)

func init() {
	sources.RegisterSource("mangadex", func() (sources.Source, error) {
		return New()
	})
}
