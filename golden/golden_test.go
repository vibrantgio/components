package golden_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/golden"
)

// A named constant colour makes the stored golden self-documenting.
func cornflowerRect(gtx layout.Context) layout.Dimensions {
	paint.FillShape(gtx.Ops, color.NRGBA{R: 100, G: 149, B: 237, A: 255},
		clip.Rect{Max: gtx.Constraints.Max}.Op())
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// A mismatch here means that the rendering pipeline changed.
func TestStable(t *testing.T) {
	golden.Render(t, "stable", image.Pt(64, 64), cornflowerRect)
}

func TestOnepixelChangeDetected(t *testing.T) {
	size := image.Pt(64, 64)

	imgA := golden.Capture(t, size, cornflowerRect)

	modified := func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, color.NRGBA{R: 100, G: 149, B: 237, A: 255},
			clip.Rect{Max: gtx.Constraints.Max}.Op())
		paint.FillShape(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			clip.Rect{Max: image.Pt(1, 1)}.Op())
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
	imgB := golden.Capture(t, size, modified)

	n := golden.PixelDiff(imgA, imgB)
	if n == 0 {
		t.Fatal("PixelDiff reported 0 differences; expected at least 1")
	}
	t.Logf("PixelDiff correctly detected %d differing pixel(s)", n)
}
