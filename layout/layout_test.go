package layout

import (
	"image"
	"image/color"
	"reflect"
	"testing"

	gio "gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	golden "github.com/vibrantgio/components/golden"
)

func fill(c color.NRGBA) gio.Widget {
	return func(gtx gio.Context) gio.Dimensions {
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return gio.Dimensions{Size: gtx.Constraints.Max}
	}
}

func fixed(w, h int, c color.NRGBA) gio.Widget {
	return func(gtx gio.Context) gio.Dimensions {
		sz := image.Pt(w, h)
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: sz}.Op())
		return gio.Dimensions{Size: sz}
	}
}

var (
	red  = color.NRGBA{R: 0xff, A: 0xff}
	blue = color.NRGBA{B: 0xff, A: 0xff}
	wht  = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

func TestPillClampBoundary(t *testing.T) {
	rect := image.Rect(0, 0, 40, 20) // min(40,20)/2 = 10
	var ops1, ops2 op.Ops
	Pill(&ops1, rect, 9999) // sentinel — must clamp to 10
	Pill(&ops2, rect, 10)   // already at the clamp limit
	if !reflect.DeepEqual(ops1, ops2) {
		t.Fatal("Pill(rect, 9999) must produce the same op stream as Pill(rect, 10) on a 40×20 rect")
	}
}

func TestInset(t *testing.T) {
	size := image.Pt(100, 100)
	w := func(gtx gio.Context) gio.Dimensions {
		fill(wht)(gtx)
		return Inset(16).Layout(gtx, fill(red))
	}
	golden.Render(t, "inset-uniform", size, w)
}

func TestInsetXY(t *testing.T) {
	size := image.Pt(100, 100)
	w := func(gtx gio.Context) gio.Dimensions {
		fill(wht)(gtx)
		return InsetXY(8, 24).Layout(gtx, fill(red))
	}
	golden.Render(t, "inset-xy", size, w)
}

func TestHSpacer(t *testing.T) {
	size := image.Pt(60, 20)
	w := func(gtx gio.Context) gio.Dimensions {
		return Row(gtx, fixed(20, 20, blue), HSpacer(20), fixed(20, 20, red))
	}
	golden.Render(t, "hspacer", size, w)
}

func TestVSpacer(t *testing.T) {
	size := image.Pt(20, 60)
	w := func(gtx gio.Context) gio.Dimensions {
		return Col(gtx, fixed(20, 20, blue), VSpacer(20), fixed(20, 20, red))
	}
	golden.Render(t, "vspacer", size, w)
}

func TestRow(t *testing.T) {
	size := image.Pt(40, 20)
	w := func(gtx gio.Context) gio.Dimensions {
		return Row(gtx, fixed(20, 20, blue), fixed(20, 20, red))
	}
	golden.Render(t, "row", size, w)
}

func TestCol(t *testing.T) {
	size := image.Pt(20, 40)
	w := func(gtx gio.Context) gio.Dimensions {
		return Col(gtx, fixed(20, 20, blue), fixed(20, 20, red))
	}
	golden.Render(t, "col", size, w)
}
