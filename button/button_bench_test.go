package button_test

import (
	"context"
	"testing"

	"gioui.org/layout"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/bench"
	"github.com/vibrantgio/components/button"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

func BenchmarkButtonRender(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	w := button.Render(
		shaper, "Benchmark",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	)
	bench.BenchFrame(b, w)
}

func BenchmarkButtonRenderFocused(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	w := button.Render(
		shaper, "Benchmark",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{Focused: true},
	)
	bench.BenchFrame(b, w)
}

// The map function is where the component pulls a tokens.Typography value out
// of the rx tuple and asks it for the theme's shaper, so this benchmark
// measures whether the shaper cache survives that copy. It is not a BenchFrame:
// the cost under test is the emission, not the paint.
func BenchmarkButtonThemeEmission(b *testing.B) {
	props := button.Props{Title: "Benchmark"}
	b.ReportAllocs()
	for b.Loop() {
		var w layout.Widget
		err := button.Button(rx.Of(theme.Default()), props).Subscribe(
			context.Background(),
			func(next layout.Widget, _ error, done bool) {
				if !done && next != nil {
					w = next
				}
			},
		).Wait()
		if err != nil {
			b.Fatalf("subscribe: %v", err)
		}
		if w == nil {
			b.Fatal("component did not emit a layout.Widget")
		}
	}
}
