package comick

import (
	"github.com/NeroQue/MihonGo/internal/sources"
)

func init() {
	sources.RegisterSource("comick", func() (sources.Source, error) {
		return New()
	})
}
