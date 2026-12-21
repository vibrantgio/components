package bench

import (
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// 300×60 px matches the constraints the button and text-field benchmarks
// run under.
var DefaultSize = image.Pt(300, 60)

type config struct {
	size   image.Point
	router *input.Router
}

type Option func(*config)

func WithSize(p image.Point) Option {
	return func(c *config) { c.size = p }
}

// It is required for components whose rendering depends on input state,
// such as a focused widget.Editor that draws a caret only while
// gtx.Focused is true. The caller delivers any focus or queue events, and
// pumps the pre-roll frames, on r before handing it to BenchFrame.
func WithRouter(r *input.Router) Option {
	return func(c *config) { c.router = r }
}

// A change is a regression once ns/op or B/op moves more than 5% for a
// component.
func BenchFrame(b *testing.B, w layout.Widget, opts ...Option) {
	b.Helper()
	cfg := config{size: DefaultSize}
	for _, opt := range opts {
		opt(&cfg)
	}

	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(cfg.size),
		Ops:         &ops,
	}
	if cfg.router != nil {
		gtx.Source = cfg.router.Source()
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ops.Reset()
		w(gtx)
		if cfg.router != nil {
			cfg.router.Frame(&ops)
		}
	}
}
