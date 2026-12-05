// Package slider draws the platform's slider: a track with round ends, the
// track filled from its start to the knob, and a knob the user drags. A
// slider with steps shows a tick mark at each step, a dot under the track,
// and its knob stops at the tick marks only.
//
// The API is immediate-mode, as components/scrollbar's is. The owner keeps
// one [State] per slider and reads and sets State.Value at any frame. A
// [Style] is the frame's range, steps, state and colours:
//
//	changed := style.Update(gtx, &s)
//	style.Layout(gtx, &s)
//
// The user moves the value in four ways. A drag moves the knob and keeps
// the place where the pointer took it. A press on the track moves the
// knob's centre to the press. Right and Up move it one step toward the
// end, and Left and Down one step toward the start. A disabled slider takes
// no input and gives no keyboard focus.
//
// A slider may show a [Symbol] at each end that shows what that end means.
// [TextSymbol] draws a text in the library's typeface as such a symbol. The
// track gives up the symbols' widths and the gaps before them.
//
// Provenance. The sizes and the colours are MEASURED offscreen in
// `organisation/reference/macos/controls.md`, "What the platform's slider
// draws offscreen". A command-line program draws the platform's slider
// there with no window, so its colours wait for a window capture. The
// disabled knob, the dark disabled tick marks, the focus ring, the arrow
// keys and the step of a slider without steps are DERIVED there. The
// program draws the regular size only, so the slider has the regular size
// at every density. The platform's slider draws no symbols at its ends, so
// their colours, their place and the gap to the track are DERIVED in the
// same section.
package slider

import (
	"image"
	"image/color"
	"math"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The platform's regular slider, MEASURED offscreen at 1x and 2x.
const (
	// HeightDp is the slider's height, with tick marks and without.
	HeightDp unit.Dp = 16
	// trackDp is the track's height. The track is centred in the slider
	// and has round ends.
	trackDp unit.Dp = 6
	// knobWidthDp is the knob's width. The knob is the slider's height.
	knobWidthDp unit.Dp = 20
	// knobRadiusDp is the knob's corner. The platform draws a continuous
	// corner of about 7 to 7.5 pt; a circular corner stands in for it.
	knobRadiusDp unit.Dp = 7
	// tickDp is a tick mark's diameter. The dot's bottom edge is the
	// slider's bottom edge, 3 pt below the track.
	tickDp unit.Dp = 2
)

// symbolGapDp is the space between a symbol and the track's end. DERIVED:
// the platform's slider draws no symbols; 8 dp is the spacing scale's S2.
const symbolGapDp unit.Dp = 8

// freeSteps is how many arrow key presses move the knob of a slider without
// steps across its whole range. DERIVED: no reading holds it.
const freeSteps = 20

// State is one slider's value and what the user is doing with it. Allocate
// it once and keep it across frames.
type State struct {
	// Value is the slider's value. The owner may set it at any frame. A
	// value outside the range is drawn at the nearer end, and a value
	// between two steps at the nearer step.
	Value float32

	dragging bool
	pointer  pointer.ID
	// grab is the distance from the knob's centre to the press, in px,
	// that a drag keeps.
	grab float32
}

// Style is how one slider is drawn and what it accepts for one frame.
type Style struct {
	// Min and Max are the ends of the range. Max is greater than Min.
	Min, Max float32

	// Steps is the number of tick marks, both ends included. A slider with
	// two or more takes only the values at its tick marks. Zero and one
	// give a slider without steps.
	Steps int

	// Disabled draws the slider disabled. It then takes no input and gives
	// no keyboard focus.
	Disabled bool

	// Platform is the colour set the slider is drawn from.
	Platform tokens.PlatformColors

	// Surface is the opaque fill the slider stands on. The track, the tick
	// marks and the focus ring are coverages that land on it. The zero
	// value is the window's own fill.
	Surface color.NRGBA

	// Low and High are the optional symbols before the track's start and
	// after its end. A nil symbol gives that end no symbol.
	Low, High Symbol
}

// Symbol draws one symbol at a slider's end in the foreground col, from the
// origin, and returns its box. The slider centres that box on the track's
// centre line. A box taller than the slider makes the slider as tall as the
// box.
type Symbol func(gtx layout.Context, col color.NRGBA) layout.Dimensions

// TextSymbol returns a symbol that sh draws as txt in the typography role
// style. Its box is the text's width across and the height of its capitals
// down, from the baseline to the cap height. The slider thus centres the
// capitals on the track.
func TextSymbol(sh *text.Shaper, txt string, style tokens.TextStyle) Symbol {
	capHeight := unit.Sp(style.FaceMetrics().CapHeight)
	return func(gtx layout.Context, col color.NRGBA) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		m := op.Record(gtx.Ops)
		d := typeset.Text(gtx, sh, txt, style, col, 1)
		call := m.Stop()
		capPx := gtx.Sp(capHeight)
		baseline := d.Size.Y - d.Baseline
		o := op.Offset(image.Pt(0, capPx-baseline)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
		return layout.Dimensions{Size: image.Pt(d.Size.X, capPx)}
	}
}

// symbolColor is the foreground the symbols are drawn in: the label colour,
// and the platform's disabled control text on a disabled slider. Both are
// flattened onto the surface. DERIVED: the platform's slider draws no
// symbols.
func (st Style) symbolColor() color.NRGBA {
	under := surface.Or(st.Surface, st.Platform.WindowBackground)
	if st.Disabled {
		return vgcolor.Flatten(st.Platform.DisabledControlText, under)
	}
	return vgcolor.Flatten(st.Platform.Label, under)
}

// stepped reports whether the slider takes only the values at its tick
// marks.
func (st Style) stepped() bool { return st.Steps >= 2 }

// span is the range's length, never zero.
func (st Style) span() float32 {
	if d := st.Max - st.Min; d > 0 {
		return d
	}
	return 1
}

// fraction is v's place in the range, from 0 at Min to 1 at Max, at the
// nearest step on a slider with steps.
func (st Style) fraction(v float32) float32 {
	f := (v - st.Min) / st.span()
	if f != f { // NaN
		f = 0
	}
	f = min(max(f, 0), 1)
	if st.stepped() {
		n := float32(st.Steps - 1)
		f = float32(math.Round(float64(f*n))) / n
	}
	return f
}

// valueAt is the value at fraction f of the range, at the nearest step on a
// slider with steps.
func (st Style) valueAt(f float32) float32 {
	f = st.fraction(st.Min + f*st.span())
	if f == 1 {
		return st.Max
	}
	return st.Min + f*st.span()
}

// geometry is the slider's parts in px for one frame. width and height are
// the box of the track, the knob and the tick marks, and every other field
// except origin, size and ends is in that box.
type geometry struct {
	width, height  int
	knobW, travel  int
	trackTop       int
	trackH         int
	tickTop, tickD int
	radius         int

	// origin is the track's box in the slider's box.
	origin image.Point
	// size is the slider's box, the symbols included.
	size image.Point
	// ends are the symbols at the low end and at the high end.
	ends [2]end
}

// end is one symbol, recorded, and its box in the slider's box.
type end struct {
	ok   bool
	box  image.Rectangle
	call op.CallOp
}

func (st Style) geometry(gtx layout.Context) geometry {
	g := geometry{
		height: gtx.Dp(HeightDp),
		knobW:  gtx.Dp(knobWidthDp),
		trackH: gtx.Dp(trackDp),
		tickD:  gtx.Dp(tickDp),
		radius: gtx.Dp(knobRadiusDp),
	}
	full := gtx.Constraints.Max.X
	if full <= 0 || full >= math.MaxInt32/2 {
		full = gtx.Constraints.Min.X
	}
	g.trackTop = (g.height - g.trackH) / 2
	g.tickTop = g.height - g.tickD

	// The symbols take their widths and the gaps from the track's width.
	// The track's centre line is the centre line of each symbol's box.
	gap := gtx.Dp(symbolGapDp)
	mid := g.trackTop + g.trackH/2
	col := st.symbolColor()
	var lead, trail int
	for i, sym := range [2]Symbol{st.Low, st.High} {
		if sym == nil {
			continue
		}
		sgtx := gtx
		sgtx.Constraints = layout.Constraints{Max: image.Pt(full, max(gtx.Constraints.Max.Y, g.height))}
		m := op.Record(gtx.Ops)
		d := sym(sgtx, col)
		g.ends[i] = end{ok: true, box: image.Rectangle{Max: d.Size}, call: m.Stop()}
		g.origin.Y = max(g.origin.Y, (d.Size.Y+1)/2-mid)
		if i == 0 {
			lead = d.Size.X + gap
		} else {
			trail = d.Size.X + gap
		}
	}
	g.width = max(full-lead-trail, g.knobW)
	g.travel = g.width - g.knobW
	g.origin.X = lead
	g.size = image.Pt(lead+g.width+trail, g.origin.Y+g.height)
	for i := range g.ends {
		e := &g.ends[i]
		if !e.ok {
			continue
		}
		x := 0
		if i == 1 {
			x = lead + g.width + gap
		}
		e.box = e.box.Add(image.Pt(x, g.origin.Y+mid-e.box.Dy()/2))
		g.size.Y = max(g.size.Y, e.box.Max.Y)
	}
	return g
}

// centre is the x of the knob's centre at fraction f.
func (g geometry) centre(f float32) float32 {
	return float32(g.knobW)/2 + f*float32(g.travel)
}

// fractionAt is the fraction whose knob centre is at x.
func (g geometry) fractionAt(x float32) float32 {
	if g.travel <= 0 {
		return 0
	}
	return min(max((x-float32(g.knobW)/2)/float32(g.travel), 0), 1)
}

// knob is the knob's box at fraction f.
func (g geometry) knob(f float32) image.Rectangle {
	x := int(math.Round(float64(g.centre(f)))) - g.knobW/2
	return image.Rect(x, 0, x+g.knobW, g.height)
}

// Update takes the frame's pointer and key events and moves s.Value. It
// reports whether the value changed. [Style.Layout] calls it too, so an
// owner that does not need the answer before it lays the slider out may
// leave it to Layout.
func (st Style) Update(gtx layout.Context, s *State) bool {
	return st.update(gtx, s, st.geometry(gtx))
}

// update is [Style.Update] with the frame's geometry g.
func (st Style) update(gtx layout.Context, s *State, g geometry) bool {
	if st.Disabled {
		if gtx.Focused(s) {
			gtx.Execute(key.FocusCmd{})
		}
		s.dragging = false
		return false
	}
	old := s.Value
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: s,
			Kinds:  pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel,
		})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			if e.Source == pointer.Mouse && !e.Buttons.Contain(pointer.ButtonPrimary) {
				continue
			}
			gtx.Execute(key.FocusCmd{Tag: s})
			gtx.Execute(pointer.GrabCmd{Tag: s, ID: e.PointerID})
			s.dragging, s.pointer = true, e.PointerID
			s.grab = 0
			knob := g.knob(st.fraction(s.Value))
			if e.Position.X >= float32(knob.Min.X) && e.Position.X < float32(knob.Max.X) {
				s.grab = e.Position.X - g.centre(st.fraction(s.Value))
			}
			s.Value = st.valueAt(g.fractionAt(e.Position.X - s.grab))
		case pointer.Drag:
			if s.dragging && e.PointerID == s.pointer {
				s.Value = st.valueAt(g.fractionAt(e.Position.X - s.grab))
			}
		case pointer.Release, pointer.Cancel:
			if e.PointerID == s.pointer {
				s.dragging = false
			}
		}
	}
	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: s},
			key.Filter{Focus: s, Name: key.NameLeftArrow},
			key.Filter{Focus: s, Name: key.NameRightArrow},
			key.Filter{Focus: s, Name: key.NameUpArrow},
			key.Filter{Focus: s, Name: key.NameDownArrow},
		)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameRightArrow, key.NameUpArrow:
			s.Value = st.stepFrom(s.Value, +1)
		case key.NameLeftArrow, key.NameDownArrow:
			s.Value = st.stepFrom(s.Value, -1)
		}
	}
	return s.Value != old
}

// stepFrom is the value one step from v in direction dir: the next tick
// mark on a slider with steps, a twentieth of the range on one without.
func (st Style) stepFrom(v float32, dir int) float32 {
	var share float32 = 1.0 / freeSteps
	if st.stepped() {
		share = 1 / float32(st.Steps-1)
	}
	return st.valueAt(st.fraction(v) + float32(dir)*share)
}

// Layout takes the frame's events, then draws the slider at the full width
// the constraints allow and [HeightDp] tall, or as tall as a taller symbol.
// The knob's shadow and the focus ring reach past that box; the owner leaves
// room for them. The pointer acts on the track's box only, not on the
// symbols.
func (st Style) Layout(gtx layout.Context, s *State) layout.Dimensions {
	g := st.geometry(gtx)
	st.update(gtx, s, g)
	size := image.Pt(g.width, g.height)

	for _, e := range g.ends {
		if e.ok {
			o := op.Offset(e.box.Min).Push(gtx.Ops)
			e.call.Add(gtx.Ops)
			o.Pop()
		}
	}

	o := op.Offset(g.origin).Push(gtx.Ops)
	defer o.Pop()
	if !st.Disabled {
		area := clip.Rect{Max: size}.Push(gtx.Ops)
		event.Op(gtx.Ops, s)
		area.Pop()
	}
	focused := !st.Disabled && gtx.Focused(s)

	focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
		st.draw(gtx, g, st.fraction(s.Value), focused)
		return layout.Dimensions{Size: size}
	})
	return layout.Dimensions{Size: g.size}
}

// draw paints the slider at fraction f of its range.
func (st Style) draw(gtx layout.Context, g geometry, f float32, focused bool) {
	p := st.Platform
	under := surface.Or(st.Surface, p.WindowBackground)
	flat := func(c color.NRGBA) color.NRGBA { return vgcolor.Flatten(c, under) }

	// The track's rest, then the filled part from its start to the knob's
	// centre.
	track := image.Rect(0, g.trackTop, g.width, g.trackTop+g.trackH)
	rr := g.trackH / 2
	paint.FillShape(gtx.Ops, flat(p.QuaternaryLabel), clip.UniformRRect(track, rr).Op(gtx.Ops))
	filled := p.AccentFill
	if st.Disabled {
		filled = flat(p.SliderFilledPartDisabled)
	}
	cx := g.centre(f)
	if cx > 0 {
		cut := clip.Rect{Max: image.Pt(int(math.Round(float64(cx))), g.height)}.Push(gtx.Ops)
		paint.FillShape(gtx.Ops, filled, clip.UniformRRect(track, rr).Op(gtx.Ops))
		cut.Pop()
	}

	// The tick marks, one at each of the knob's centre positions.
	if st.stepped() {
		tick := flat(p.TertiaryLabel)
		if st.Disabled {
			tick = flat(p.QuaternaryLabel)
		}
		for i := range st.Steps {
			st.dot(gtx, g, g.centre(float32(i)/float32(st.Steps-1)), tick)
		}
	}

	// The knob, its shadow under it.
	knob := g.knob(f)
	fill := p.SliderKnob
	shadow := p.SliderKnobShadow
	onKnob := p.SliderKnobTickMark
	if st.Disabled {
		fill = flat(vgcolor.Fade(fill, tokens.DisabledCoverage))
		onKnob = vgcolor.Flatten(vgcolor.Fade(onKnob, tokens.DisabledCoverage), under)
		shadow = control.FadedShadow(shadow)
	}
	control.DrawToolbarShadow(gtx, knob, g.radius, shadow)
	paint.FillShape(gtx.Ops, fill, clip.UniformRRect(knob, g.radius).Op(gtx.Ops))

	// The tick mark the knob covers. The knob stands at a tick mark
	// whenever the slider has steps.
	if st.stepped() {
		st.dot(gtx, g, g.centre(f), onKnob)
	}

	if focused {
		focus.Ring(gtx, knob, g.radius, focus.RingColor(p, under), focus.RingColor(p, fill))
	}
}

// dot paints one tick mark centred at x.
func (st Style) dot(gtx layout.Context, g geometry, x float32, c color.NRGBA) {
	r := float32(g.tickD) / 2
	box := image.Rect(
		int(math.Round(float64(x-r))), g.tickTop,
		int(math.Round(float64(x-r)))+g.tickD, g.tickTop+g.tickD,
	)
	paint.FillShape(gtx.Ops, c, clip.Ellipse(box).Op(gtx.Ops))
}
