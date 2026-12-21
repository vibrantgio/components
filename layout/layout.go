package layout

import (
	"image"

	gio "gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

func Inset(dp float32) gio.Inset {
	return gio.UniformInset(unit.Dp(dp))
}

// h is the left and right inset and v the top and bottom, in dp.
func InsetXY(h, v float32) gio.Inset {
	return gio.Inset{Left: unit.Dp(h), Right: unit.Dp(h), Top: unit.Dp(v), Bottom: unit.Dp(v)}
}

func HSpacer(dp float32) gio.Widget {
	s := gio.Spacer{Width: unit.Dp(dp)}
	return func(gtx gio.Context) gio.Dimensions {
		return s.Layout(gtx)
	}
}

func VSpacer(dp float32) gio.Widget {
	s := gio.Spacer{Height: unit.Dp(dp)}
	return func(gtx gio.Context) gio.Dimensions {
		return s.Layout(gtx)
	}
}

// clip.RRect does not clamp corner radii to the rect, so a 9999 dp full-round
// radius passed directly to clip.RRect sprays paint across the entire frame.
// Pill holds the clamp so callers cannot reintroduce that bug.
func Pill(ops *op.Ops, rect image.Rectangle, rad int) clip.Op {
	if maxRad := min(rect.Dx(), rect.Dy()) / 2; rad > maxRad {
		rad = maxRad
	}
	return clip.RRect{Rect: rect, SE: rad, SW: rad, NE: rad, NW: rad}.Op(ops)
}
