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

// These are the platform's regular slider, MEASURED offscreen at 1x and 2x in
// the stored reference, "What the platform's slider draws offscreen". The
// program draws the regular size only, so the slider has the regular size at
// every density.
const (
	// The height is the same with tick marks and without.
	HeightDp unit.Dp = 16
	// The track is centred in the slider and has round ends.
	trackDp unit.Dp = 6
	// The knob's height is the slider's height.
	knobWidthDp  unit.Dp = 20
	knobRadiusDp unit.Dp = 7
	// A tick mark is a dot of this diameter. The dot's bottom edge is the
	// slider's bottom edge, 3 pt below the track.
	tickDp unit.Dp = 2
)

// DERIVED: the platform's slider draws no symbols; 8 dp is the spacing scale's
// S2.
const symbolGapDp unit.Dp = 8

// This many arrow key presses move the knob of a slider without steps across
// its whole range. DERIVED: no reading holds it.
const freeSteps = 20

// Allocate a State once and keep it across frames.
type State struct {
	// The owner may set Value at any frame. A value outside the range is
	// drawn at the nearer end, and a value between two steps at the nearer
	// step.
	Value float32

	dragging bool
	pointer  pointer.ID
	// A drag keeps this distance, in px, from the knob's centre to the
	// press.
	grab float32
}

type Style struct {
	// Max is greater than Min.
	Min, Max float32

	// Both ends count as tick marks. A slider with two or more takes only
	// the values at its tick marks. Zero and one give a slider without
	// steps.
	Steps int

	// A disabled slider takes no input and gives no keyboard focus.
	Disabled bool

	Platform tokens.PlatformColors

	// The fill is opaque: the track, the tick marks and the focus ring are
	// coverages that land on it. The zero value is the window's own fill.
	Surface color.NRGBA

	// A nil symbol gives that end no symbol.
	Low, High Symbol
}

// A Symbol draws in the foreground col, from the origin, and returns its box.
// The slider centres that box on the track's centre line. A box taller than
// the slider makes the slider as tall as the box.
type Symbol func(gtx layout.Context, col color.NRGBA) layout.Dimensions

// The symbol's box is the text's width across and the height of its capitals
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

// The symbols' colours are DERIVED: the platform's slider draws no symbols.
func (st Style) symbolColor() color.NRGBA {
	under := surface.Or(st.Surface, st.Platform.WindowBackground)
	if st.Disabled {
		return vgcolor.Flatten(st.Platform.DisabledControlText, under)
	}
	return vgcolor.Flatten(st.Platform.Label, under)
}

func (st Style) stepped() bool { return st.Steps >= 2 }

// The span is never zero.
func (st Style) span() float32 {
	if d := st.Max - st.Min; d > 0 {
		return d
	}
	return 1
}

// The result runs from 0 at Min to 1 at Max, at the nearest step on a slider
// with steps.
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

func (st Style) valueAt(f float32) float32 {
	f = st.fraction(st.Min + f*st.span())
	if f == 1 {
		return st.Max
	}
	return st.Min + f*st.span()
}

// All fields are in px for one frame. width and height are the box of the
// track, the knob and the tick marks, and every other field except origin,
// size and ends is in that box.
type geometry struct {
	width, height  int
	knobW, travel  int
	trackTop       int
	trackH         int
	tickTop, tickD int
	radius         int

	// The origin places the track's box in the slider's box.
	origin image.Point
	// The size includes the symbols.
	size image.Point
	// The first end is the low one and the second the high one.
	ends [2]end
}

// An end's box is in the slider's box.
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

func (g geometry) centre(f float32) float32 {
	return float32(g.knobW)/2 + f*float32(g.travel)
}

func (g geometry) fractionAt(x float32) float32 {
	if g.travel <= 0 {
		return 0
	}
	return min(max((x-float32(g.knobW)/2)/float32(g.travel), 0), 1)
}

func (g geometry) knob(f float32) image.Rectangle {
	x := int(math.Round(float64(g.centre(f)))) - g.knobW/2
	return image.Rect(x, 0, x+g.knobW, g.height)
}

// The result reports whether the value changed. [Style.Layout] calls it too,
// so an owner that does not need the answer before it lays the slider out may
// leave it to Layout.
func (st Style) Update(gtx layout.Context, s *State) bool {
	return st.update(gtx, s, st.geometry(gtx))
}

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

func (st Style) stepFrom(v float32, dir int) float32 {
	var share float32 = 1.0 / freeSteps
	if st.stepped() {
		share = 1 / float32(st.Steps-1)
	}
	return st.valueAt(st.fraction(v) + float32(dir)*share)
}

// The slider is as wide as the constraints allow and [HeightDp] tall, or as
// tall as a taller symbol. The knob's shadow and the focus ring reach past
// that box; the owner leaves room for them. The pointer acts on the track's
// box only, not on the symbols.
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

	// The focus ring is DERIVED in the stored reference, "What the
	// platform's slider draws offscreen".
	focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
		st.draw(gtx, g, st.fraction(s.Value), focused)
		return layout.Dimensions{Size: size}
	})
	return layout.Dimensions{Size: g.size}
}

// The disabled knob and the dark disabled tick marks are DERIVED in the
// stored reference, "What the platform's slider draws offscreen".
func (st Style) draw(gtx layout.Context, g geometry, f float32, focused bool) {
	p := st.Platform
	under := surface.Or(st.Surface, p.WindowBackground)
	flat := func(c color.NRGBA) color.NRGBA { return vgcolor.Flatten(c, under) }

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

	if st.stepped() {
		tick := flat(p.TertiaryLabel)
		if st.Disabled {
			tick = flat(p.QuaternaryLabel)
		}
		for i := range st.Steps {
			st.dot(gtx, g, g.centre(float32(i)/float32(st.Steps-1)), tick)
		}
	}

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

	// The knob stands at a tick mark whenever the slider has steps.
	if st.stepped() {
		st.dot(gtx, g, g.centre(f), onKnob)
	}

	if focused {
		focus.Ring(gtx, knob, g.radius, focus.RingColor(p, under), focus.RingColor(p, fill))
	}
}

func (st Style) dot(gtx layout.Context, g geometry, x float32, c color.NRGBA) {
	r := float32(g.tickD) / 2
	box := image.Rect(
		int(math.Round(float64(x-r))), g.tickTop,
		int(math.Round(float64(x-r)))+g.tickD, g.tickTop+g.tickD,
	)
	paint.FillShape(gtx.Ops, c, clip.Ellipse(box).Op(gtx.Ops))
}
