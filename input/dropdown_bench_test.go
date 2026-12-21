package input_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/input"
	"github.com/vibrantgio/theme/tokens"
)

func BenchmarkDropdownRender(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	w := input.RenderDropdown(
		shaper,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		input.DropdownRenderState{Options: []string{"Option A", "Option B", "Option C"}},
	)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(200, 44)),
			Ops:         &ops,
		}
		w(gtx)
	}
}

func BenchmarkDropdownRenderOpen(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	opts := []string{"Option A", "Option B", "Option C"}
	openH := 44 + len(opts)*44
	w := input.RenderDropdown(
		shaper,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		input.DropdownRenderState{Open: true, Options: opts, Selected: 0},
	)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(200, openH)),
			Ops:         &ops,
		}
		w(gtx)
	}
}
