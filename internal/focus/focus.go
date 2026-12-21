package focus

import (
	"image"
	"image/color"
	"maps"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// A ring is a keyboard affordance rather than an ornament, so it does not thin
// out when the controls around it tighten.
//
// MEASURED, save-dialog-light.png and save-dialog-dark.png, the focused
// "Save As:" field, whose box runs x 264-495 and whose ring is the only one
// in the reference: the band covers x 262-265 at the leading end and x
// 494-497 at the trailing one, and y 205-208 and y 231-234 down the column
// at x=350, with the sheet's own fill unblended at x=261, x=266, x=493,
// x=498, y=204, y=209, y=230 and y=235. Four px on every side, hard-edged,
// straddling the box: two px outside it and two px over it. The two px over
// it do not hide what is there — the field's own #f3f3f3 edge column reads
// through the band at x=264 — because the platform's name carries a
// coverage, which is why [RingColor] flattens it onto what it lands on rather
// than replacing it.
const Width = unit.Dp(4)

// The half of [Width] that lies past a field's own box.
const Outside = Width / 2

// The half of [Width] that lies over a field's outermost 2 dp.
const FieldOver = Width - Outside

// In device pixels at gtx's metric, rounded out so the band's own antialiased
// edge falls inside it.
//
// A caller that draws anything that must not appear under the band needs the
// footprint rather than the box.
func OutsidePx(gtx layout.Context) int {
	w := gtx.Dp(Width)
	if w < 1 {
		w = 1
	}
	return (w + 1) / 2
}

func Footprint(gtx layout.Context, box image.Rectangle) image.Rectangle {
	return box.Inset(-OutsidePx(gtx))
}

// beneath is the opaque fill that part of the band lies on: the surface the
// control stands on outside its box and the control's own fill inside it.
//
// One name for every control on every surface. The platform's value carries
// its coverage, so what the band lands as is the coverage and the fill under
// it, and nothing else: no control needs a second answer.
func RingColor(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	return vgcolor.Flatten(p.KeyboardFocusIndicator, beneath)
}

// A control kind with no capture of its own focused takes this placement, the
// field's, and its caller says that it is unmeasured.
//
// outside is the colour the half past the box takes and over the colour the
// half on the box takes; they are [RingColor] flattened onto the surface the
// control stands on and onto the control's own fill. Two colours rather than
// one because the platform's indicator carries a coverage and Gio's
// rasterizer would composite it in linear light where the platform
// composites in encoded sRGB — so each half is handed the colour it actually
// lands as, and a ring half on an accent fill and half on the window does
// not dissolve into either.
//
// fills are the parts of box where the control's own fill is not the one
// over lies on, each with the colour the band lands as there; the over half
// takes over everywhere they do not reach. A control whose box carries one
// fill passes none.
//
// The band goes to the [Sink] the context carries, which is what lets it
// straddle the box: a control reports the same box focused as at rest, so the
// half past that box would otherwise be cut away by the clip a
// gioui.org/widget.Clickable puts around whatever it wraps. With no sink the
// band is painted where it is drawn, which is right for a control nothing
// clips and is what a caller composing these renderers itself gets.
func Ring(gtx layout.Context, box image.Rectangle, radius int, outside, over color.NRGBA, fills ...Fill) {
	RingOver(gtx, FieldOver, box, radius, outside, over, fills...)
}

// overBox is how much of the band lies over box; the rest of [Width] lies past
// it.
func RingOver(gtx layout.Context, overBox unit.Dp, box image.Rectangle, radius int, outside, over color.NRGBA, fills ...Fill) {
	ring(gtx, overBox, func(grow int) outline {
		r := radius + grow
		return clip.RRect{Rect: box.Inset(-grow), SE: r, SW: r, NE: r, NW: r}
	}, box, outside, over, fills)
}

// Box is the part of the control's box that the fill covers, in the ring's own
// coordinates, and Band the colour the band lands as over it: [RingColor]
// flattened onto that fill.
//
// The band is the platform's indicator at its own coverage over whatever each
// pixel stands on, so a box of two fills reads as two colours: a focused list
// whose selected row reaches its edge is the case the library has, the over
// half lying on the selection's fill down that row and on the list's fill
// everywhere else. Each is a flattened opaque colour rather than one
// translucent stroke because Gio's rasterizer would composite that stroke in
// linear light where the platform composites in encoded sRGB — see
// [RingColor] and github.com/vibrantgio/theme/color.Flatten.
type Fill struct {
	Box  image.Rectangle
	Band color.NRGBA
}

func RingEllipse(gtx layout.Context, box image.Rectangle, outside, over color.NRGBA) {
	ring(gtx, FieldOver, func(grow int) outline { return clip.Ellipse(box.Inset(-grow)) }, box, outside, over, nil)
}

type outline interface {
	Op(*op.Ops) clip.Op
	Path(*op.Ops) clip.PathSpec
}

// Two passes rather than two strokes. A stroke is centred on the path it
// follows, so the only way to lay a part of the band exactly on the control
// is to stroke the grown outline at the full width again under a clip of the
// shape — the same idiom the picker's trigger and the bordered toolbar
// control draw their edge with, and the one thing that keeps both sides of
// that part following the corner.
func ring(gtx layout.Context, overBox unit.Dp, shapeAt func(grow int) outline, box image.Rectangle, outside, over color.NRGBA, fills []Fill) {
	if box.Empty() || (outside.A == 0 && over.A == 0 && len(fills) == 0) {
		return
	}
	w := gtx.Dp(Width)
	if w < 1 {
		w = 1
	}
	grow := w/2 - gtx.Dp(overBox)
	if grow < 0 {
		grow = 0
	}
	shape, path := shapeAt(0), shapeAt(grow)
	macro := op.Record(gtx.Ops)
	if outside.A != 0 {
		paint.FillShape(gtx.Ops, outside, clip.Stroke{Path: path.Path(gtx.Ops), Width: float32(w)}.Op())
	}
	if over.A != 0 && over != outside {
		inner := shape.Op(gtx.Ops).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, over, clip.Stroke{Path: path.Path(gtx.Ops), Width: float32(w)}.Op())
		inner.Pop()
	}
	for _, f := range fills {
		if f.Band.A == 0 || f.Box.Empty() {
			continue
		}
		// The fill's own box as well as the shape, both inside the macro: the
		// band may be replayed at a sink, where the clips standing when it
		// was drawn are gone.
		area := clip.Rect(f.Box).Push(gtx.Ops)
		inner := shape.Op(gtx.Ops).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, f.Band, clip.Stroke{Path: path.Path(gtx.Ops), Width: float32(w)}.Op())
		inner.Pop()
		area.Pop()
	}
	band := macro.Stop()
	if s := sinkOf(gtx); s != nil {
		s.bands = append(s.bands, band)
		return
	}
	band.Add(gtx.Ops)
}

// It is spelled with this package's import path so no other program-wide value
// in gioui.org/layout.Context's Values can collide with it.
const sinkKey = "github.com/vibrantgio/components/internal/focus.sink"

// A control allocates one per layout, hands it down with [Collecting] around
// the call that pushes that clip, and calls [Sink.Draw] once it is popped —
// which is what [Around] does. The band is recorded in the coordinate space
// it is drawn in and replayed in that same space, so the control draws what
// it always drew and the clip it names is the one thing the band is no longer
// inside.
//
// A gioui.org/widget.Clickable pushes a clip and no transform, so inside it and
// outside it are one coordinate space, and the band lands exactly where it was
// drawn.
//
// A sink is used rather than op.Defer. Defer restores the transform and resets
// the clip, so a band deferred out of a scrolling area escapes that area too
// and paints over whatever stands beyond it. A deferred drawing cannot get its
// area back: a clip recorded with the macro is in the control's own coordinate
// space, and nothing in Gio 0.10 tells a control where that space sits.
type Sink struct {
	bands []op.CallOp
}

// A sink already on gtx is replaced: the nearest one owns the clip the band has
// to escape, and the clips outside it are the ones the band must keep.
//
// The context's Values map is copied rather than written into: it is shared
// with every ancestor that handed it down, and a sink published for one
// control may not reach the frame around it.
func Collecting(gtx layout.Context, s *Sink) layout.Context {
	values := maps.Clone(gtx.Values)
	if values == nil {
		values = make(map[string]any, 1)
	}
	values[sinkKey] = s
	gtx.Values = values
	return gtx
}

// A control calls it immediately after the clip its band had to escape is
// popped, at the transform the band was recorded at.
func (s *Sink) Draw(gtx layout.Context) {
	for _, band := range s.bands {
		band.Add(gtx.Ops)
	}
	s.bands = s.bands[:0]
}

// It is the one call a control makes: the band lands over everything the
// control drew and outside every clip the control pushed within itself, which
// is what a band straddling the control's own box needs and all it needs. A
// control wraps its whole drawing in this, its Clickable included.
func Around(gtx layout.Context, w layout.Widget) layout.Dimensions {
	var band Sink
	dims := w(Collecting(gtx, &band))
	band.Draw(gtx)
	return dims
}

// nil when gtx carries no sink.
func sinkOf(gtx layout.Context) *Sink {
	s, _ := gtx.Values[sinkKey].(*Sink)
	return s
}
