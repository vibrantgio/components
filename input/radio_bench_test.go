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

func BenchmarkRadioRender(b *testing.B) {
	w := input.RenderRadio(
		nil,
		tokens.PlatformLight, tokens.Spacing,
		tokens.DefaultTypography.SystemFont,
		input.RadioRenderState{},
	)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(44, 44)),
			Ops:         &ops,
		}
		w(gtx)
	}
}

func BenchmarkRadioRenderSelected(b *testing.B) {
	w := input.RenderRadio(
		nil,
		tokens.PlatformLight, tokens.Spacing,
		tokens.DefaultTypography.SystemFont,
		input.RadioRenderState{Selected: true},
	)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(44, 44)),
			Ops:         &ops,
		}
		w(gtx)
	}
}
