package cache_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/cache"
)

// It keeps the compiler from eliding the heap allocations in indicatorCompute.
var sinkData []float64

// The //go:noinline directive and the sinkData assignment make the slice
// escape to the heap: exactly 1 heap alloc per call.
//
//go:noinline
func indicatorCompute() []float64 {
	s := make([]float64, 500) // matches a typical chart benchmark's candle count
	s[0] = 1.0
	sinkData = s
	return s
}

// It stands in for a chart pane's Render call: n indicator computations of 1
// alloc each, then clip and paint ops with 0 allocs.
func simulateRender(ops *op.Ops, n int) {
	for range n {
		indicatorCompute()
	}
	r := clip.Rect(image.Rect(0, 0, 100, 80)).Push(ops)
	paint.Fill(ops, color.NRGBA{R: 40, G: 80, B: 180, A: 255})
	r.Pop()
}

// Calibrated to ~120 allocs/op (12 panes × 10 allocs each), close to a
// measured baseline of 115 allocs/op.
func BenchmarkNaive(b *testing.B) {
	const (
		numPanes    = 12
		workPerPane = 10
	)
	ops := new(op.Ops)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		ops.Reset()
		for range numPanes {
			simulateRender(ops, workPerPane)
		}
	}
}

func BenchmarkCached(b *testing.B) {
	const (
		numPanes    = 12
		dirtyPanes  = 4 // 1/3 dirty → 2/3 cache hits per frame
		workPerPane = 10
	)
	caches := make([]*cache.FrameCache, numPanes)
	for i := range caches {
		caches[i] = cache.New()
	}
	ops := new(op.Ops)
	b.ReportAllocs()
	b.ResetTimer()
	for frame := range b.N {
		ops.Reset()
		for i, c := range caches {
			dirty := i < dirtyPanes || frame == 0
			c.Draw(ops, dirty, func(o *op.Ops) {
				simulateRender(o, workPerPane)
			})
		}
	}
}

// The measured baseline is 115 allocs/op. With 4 of 12 panes dirty, a cached
// frame is expected at ~40 allocs (67% reduction).
func TestAllocationRegression(t *testing.T) {
	const (
		numPanes    = 12
		dirtyPanes  = 4 // matches BenchmarkCached dirty pattern
		workPerPane = 10
		runs        = 1000
	)

	ops := new(op.Ops)

	naiveAllocs := testing.AllocsPerRun(runs, func() {
		ops.Reset()
		for range numPanes {
			simulateRender(ops, workPerPane)
		}
	})

	caches := make([]*cache.FrameCache, numPanes)
	for i := range caches {
		caches[i] = cache.New()
	}
	// Prime all caches on the first frame so subsequent runs hit the clean path.
	ops.Reset()
	for _, c := range caches {
		c.Draw(ops, true, func(o *op.Ops) { simulateRender(o, workPerPane) })
	}

	cachedAllocs := testing.AllocsPerRun(runs, func() {
		ops.Reset()
		for i, c := range caches {
			dirty := i < dirtyPanes
			c.Draw(ops, dirty, func(o *op.Ops) {
				simulateRender(o, workPerPane)
			})
		}
	})

	threshold := naiveAllocs * 0.70

	t.Logf("naive  allocs/call: %.1f  (G−1.6 baseline: 115)", naiveAllocs)
	t.Logf("cached allocs/call: %.1f  (target ≤ %.1f, −30%% of naive)", cachedAllocs, threshold)

	if naiveAllocs == 0 {
		t.Fatal("naive reported 0 allocs — indicatorCompute elision not prevented")
	}
	if cachedAllocs > threshold {
		t.Errorf("FrameCache missed 30%% allocation target: cached=%.1f naive=%.1f threshold=%.1f",
			cachedAllocs, naiveAllocs, threshold)
	}
}
