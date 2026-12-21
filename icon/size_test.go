package icon_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	golden "github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/theme/tokens"
)

func TestSizeFollowsDensity(t *testing.T) {
	if got := icon.Size(tokens.Comfortable); got != 20 {
		t.Errorf("Size(Comfortable) = %v dp, want 20", got)
	}
	if got := icon.Size(tokens.Compact); got != 19 {
		t.Errorf("Size(Compact) = %v dp, want 19", got)
	}
	if got := icon.DefaultSize; got != icon.Size(tokens.Comfortable) {
		t.Errorf("DefaultSize = %v dp, want Size(Comfortable)", got)
	}
}

// A solid square stands in for the symbol: no SVG or IVG rasterisation.
func TestIconDensityGolden(t *testing.T) {
	cases := []struct {
		name    string
		density tokens.Density
	}{
		{"icon-comfortable", tokens.Comfortable},
		{"icon-compact", tokens.Compact},
	}
	for _, tc := range cases {
		d := tc.density
		t.Run(tc.name, func(t *testing.T) {
			golden.Render(t, tc.name, image.Pt(24, 24), func(gtx layout.Context) layout.Dimensions {
				sz := gtx.Dp(icon.Size(d))
				paint.FillShape(gtx.Ops, color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff},
					clip.Rect{Max: image.Pt(sz, sz)}.Op())
				return layout.Dimensions{Size: image.Pt(sz, sz)}
			})
		})
	}
}
