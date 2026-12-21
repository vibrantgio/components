package chip_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/chip"
	"github.com/vibrantgio/theme/tokens"
)

func benchFrame(b *testing.B, w layout.Widget) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Constraints{Max: image.Pt(220, 56)},
			Ops:         &ops,
		}
		w(gtx)
	}
}

func BenchmarkChipRender(b *testing.B) {
	benchFrame(b, chip.Render(
		tokens.DefaultTypography.DeterministicShaper(), "Claude · Opus 5", chip.Assist, chevron,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable, chip.RenderState{}))
}

func BenchmarkChipRenderSelected(b *testing.B) {
	benchFrame(b, chip.Render(
		tokens.DefaultTypography.DeterministicShaper(), "Claude · Opus 5", chip.Filter, nil,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		chip.RenderState{Selected: true}))
}

// The focus ring is the one shape in the chip drawn as a stroked path rather
// than as a fill.
func BenchmarkChipRenderFocused(b *testing.B) {
	benchFrame(b, chip.Render(
		tokens.DefaultTypography.DeterministicShaper(), "Claude · Opus 5", chip.Assist, chevron,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		chip.RenderState{Focused: true}))
}
