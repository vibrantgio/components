package badge

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

type Status uint8

const (
	// The zero value: a badge given no status is Neutral.
	Neutral Status = iota
	Success
	Warning
	Error
	Info
)

func (status Status) systemColor(p tokens.PlatformColors) color.NRGBA {
	switch status {
	case Success:
		return p.SystemGreen
	case Warning:
		return p.SystemOrange
	case Error:
		return p.SystemRed
	case Info:
		return p.SystemBlue
	}
	return p.SystemGray
}

// In dp, centred on the close mark and free to overhang the badge. It is
// larger than the mark is drawn, because a mark a few dp across is not
// something a pointer can be asked to land on, and small enough not to
// reach into whatever is set beside a badge.
const CloseHitDp = 24

// Scaled rather than rounded to whole pixels: an x is two diagonals and
// is anti-aliased at any width. Measured on an 11 sp medium-weight
// specimen at 1x, 1.25 dp lands the Medium face's stems between a whole
// pixel's over- and under-weight.
const closeStrokeDp = 1.25

// A Symbol fills a sizePx×sizePx box at the current origin in colour col.
// It is the signature components/chip's mark, components/button's
// icon-only face and components/icon's registry all use, so their
// painters are interchangeable here. A nil Symbol draws no sign.
type Symbol func(gtx layout.Context, sizePx int, col color.NRGBA)

// The badge ignores density. The parameter is accepted so a caller
// reserving room for a badge asks the same question the badge answers.
func Style(t tokens.Typography, _ tokens.Density) tokens.TextStyle {
	return t.SmallSystemFont
}

// The platform's system colours are read on every fill a window has, so
// nothing here is derived against standsOn, the surface the sign is drawn
// on. Only Neutral's secondary label needs it: that colour is a coverage.
func BareForeground(p tokens.PlatformColors, status Status, standsOn color.NRGBA) color.NRGBA {
	if status == Neutral {
		return vgcolor.Flatten(p.SecondaryLabel, standsOn)
	}
	return status.systemColor(p)
}

// Filled rather than tinted, because that is what the platform draws: a
// count badge on this platform is a solid capsule of the status colour with
// its digits knocked out in white, and a tint of it is not a colour the
// platform has a name for.
func Fill(p tokens.PlatformColors, status Status) color.NRGBA {
	return status.systemColor(p)
}

// It does not vary with the status. The platform's count badge is white
// on every one of its system colours, in both appearances, and a second
// answer would make the five badges differ in two channels where the
// platform differs in one.
func Foreground(p tokens.PlatformColors) color.NRGBA {
	return p.AlternateSelectedControlText
}

// RenderState{} is the default badge: nothing under the pointer and a
// sign standing bare. Golden-image tests and static renders set it;
// production code obtains the two pointer flags from the Gio event system.
type RenderState struct {
	// They describe the close mark alone: a badge's body takes no pointer
	// state, because there is nothing on it to operate.
	DismissHovered bool
	DismissPressed bool

	// A badge with text is already drawn in its fill and ignores this, and a
	// badge with neither text nor symbol has nothing to put a disc behind.
	// The bare sign is the default, because standing bare is what lets a
	// verdict sit inside a line of controls without reading as one more field.
	Disc bool

	// A bare badge is drawn in no fill of its own, so its sign, its close mark
	// and the mark's hover and press overlays all land on this, and the
	// platform's secondary label and its overlays are a coverage rather than a
	// colour. The zero value is the window background.
	Surface color.NRGBA
}

func (s RenderState) overlay(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	switch {
	case s.DismissPressed:
		return vgcolor.Flatten(p.PressOverlay, beneath)
	case s.DismissHovered:
		return vgcolor.Flatten(p.HoverOverlay, beneath)
	}
	return color.NRGBA{}
}

type Props struct {
	// An empty Text with a non-nil Symbol is the symbol utterance.
	Text string

	// A nil Symbol draws none. The sign leads the text, which keeps the badge
	// from reading as a chip, whose mark trails its text.
	//
	// A set of symbol badges owes distinct shapes, and a set that cannot have
	// them owes text instead: this package cannot inspect the painter, so one
	// sign under two statuses differs in hue alone.
	Symbol Symbol

	// A badge with text ignores it. The caller passes the same Symbol either
	// way; the sign is drawn smaller to fit the disc.
	Disc bool

	// Set it where the badge does not stand on the window background.
	Surface color.NRGBA

	// The zero value is [Neutral].
	Status Status

	// Empty falls back to Text. A sign with no text has nothing for a screen
	// reader to say unless the caller says it here.
	Description string

	// Nil draws no close mark and registers no pointer area. The badge does
	// not hide itself on the next frame, and whatever it was about is
	// untouched: the caller removes the badge.
	OnDismiss func(gtx layout.Context)

	// Non-nil is emitted as mvu.MessageOp into gtx.Ops on dismissal. Both
	// fire when OnDismiss is set too.
	DismissMessage any

	// Nil shapes with the theme's shaper. Set it only when this badge must
	// shape with a different one, as a golden test pinning its faces does.
	Shaper *text.Shaper
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	style    tokens.TextStyle
	shaper   *text.Shaper
}

// Inscribed rather than fitted to a particular sign: a [Symbol] is a
// painter this package cannot inspect, and a sign spans most of the box it
// is handed. The inscribed square is the largest box whose every point is
// inside the circle, so it is the only size that holds for any painter.
// It is rounded down to the diameter's parity so the sign centres on
// whole pixels.
func discSign(px int) int {
	in := int(float32(px) / math.Sqrt2)
	if (px-in)%2 != 0 {
		in--
	}
	return in
}

// S2 is twice the S1 stop between a sign and its word. If the fill's edge
// sat an S1 away too, the word would be as near the box as it is to the
// sign, and the two would stop reading as one thing inside a box.
//
// There is no vertical padding: the type role's line box has its own
// leading, so a fill drawn at the line box already stands clear of the
// text's cap and descender.
func fillPad(sp tokens.SpacingScale) float32 { return sp.S2 }

// Not Full: the pill is components/chip's shape, and a badge must not be
// confused with a chip, which has the same rough size and inline placement.
// The platform draws its own count badge as a full capsule, but nothing
// beside a Dock icon's badge could be mistaken for it.
func fillRadius(rad tokens.RadiusScale) float32 { return rad.Base }

// There is no keyboard path and no focus ring. A badge is read, and a
// badge that took focus would be one more stop between the reader and the
// controls that do something.
func Badge(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Typography, t.Spacing, t.Radius, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Third,
					radius:   n.Fourth,
					style:    Style(typ, n.Fifth),
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	return rx.Defer(func() rx.Observable[layout.Widget] {
		// Allocated once per subscription: a click lands on the frame after the
		// one that drew the mark, so a clickable rebuilt per emission would drop
		// a click that a theme change straddled.
		var dismiss widget.Clickable

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			desc := props.Description
			if desc == "" {
				desc = props.Text
			}

			return func(gtx layout.Context) layout.Dimensions {
				s := RenderState{Disc: props.Disc, Surface: props.Surface}
				if props.OnDismiss == nil {
					return draw(gtx, shaper, props.Text, props.Symbol, props.Status,
						tok, s, desc, false, nil)
				}
				// Drained to empty and reported once: a double click on a close mark is
				// one dismissal, and a second click left queued would fire on the next
				// frame against a text the caller has already removed.
				dismissed := false
				for dismiss.Clicked(gtx) {
					dismissed = true
				}
				if dismissed {
					if props.OnDismiss != nil {
						props.OnDismiss(gtx)
					}
					if props.DismissMessage != nil {
						mvu.MessageOp{Message: props.DismissMessage}.Add(gtx.Ops)
					}
				}
				s.DismissHovered = dismiss.Hovered()
				s.DismissPressed = dismiss.Pressed()
				return draw(gtx, shaper, props.Text, props.Symbol, props.Status,
					tok, s, desc, true, &dismiss)
			}
		})
	})
}

// A nil symbol draws the text alone; an empty text draws the symbol alone.
// Pass [Style] of the density in play as style. shaper is not optional:
// pass the theme's tokens.Typography.Shaper(), or in a golden test its
// DeterministicShaper. [Badge] or [RenderDismissible] registers the close
// mark's pointer target.
func Render(
	shaper *text.Shaper,
	txt string,
	symbol Symbol,
	status Status,
	colors tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	style tokens.TextStyle,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: colors, spacing: sp, radius: rad, style: style}
	return func(gtx layout.Context) layout.Dimensions {
		return draw(gtx, shaper, txt, symbol, status, tok, s, txt, false, nil)
	}
}

// Golden-image tests and demonstrations call it. It takes the clickable
// rather than a callback because this path has no frame loop to drain
// one: the caller reads Clicked itself. A nil dismiss draws the mark and
// answers no pointer. shaper is not optional, as for [Render].
func RenderDismissible(
	shaper *text.Shaper,
	txt string,
	symbol Symbol,
	status Status,
	dismiss *widget.Clickable,
	colors tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	style tokens.TextStyle,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: colors, spacing: sp, radius: rad, style: style}
	return func(gtx layout.Context) layout.Dimensions {
		return draw(gtx, shaper, txt, symbol, status, tok, s, txt, true, dismiss)
	}
}

func draw(
	gtx layout.Context,
	shaper *text.Shaper,
	txt string,
	symbol Symbol,
	status Status,
	tok resolvedTokens,
	s RenderState,
	desc string,
	dismissible bool,
	dismiss *widget.Clickable,
) layout.Dimensions {
	// Text ignores [RenderState.Disc]: the fill the text is already drawn in
	// is the fill the disc would add, so honouring both would draw a badge
	// inside a badge.
	hasText := txt != ""
	disc := !hasText && symbol != nil && s.Disc
	standsOn := surface.Or(s.Surface, tok.platform.WindowBackground)
	var fill, fg color.NRGBA
	if hasText || disc {
		fill, fg = Fill(tok.platform, status), Foreground(tok.platform)
	} else {
		fg = BareForeground(tok.platform, status, standsOn)
	}

	// The line box is the whole height: a badge is an annotation on a line
	// and is as tall as that line, filled or not.
	lineBox := gtx.Dp(unit.Dp(tok.style.LineHeight))
	gap := gtx.Dp(unit.Dp(tok.spacing.S1))
	// A disc takes no padding, so a disc badge's box is the same line-box
	// square a bare sign reports, and a row that reserved room for one holds
	// the other unmoved.
	pad := 0
	if hasText {
		pad = gtx.Dp(unit.Dp(fillPad(tok.spacing)))
	}

	// The symbol's square is the text's own line box, the rule every inline
	// mark in this library follows.
	sign := 0
	if symbol != nil {
		sign = lineBox
	}
	mark := 0
	if dismissible {
		mark = gtx.Dp(unit.Dp(tok.style.LineHeight / 2))
	}

	signGap, markGap := 0, 0
	if sign > 0 && txt != "" {
		signGap = gap
	}
	if mark > 0 {
		markGap = gap
	}

	labelDims := layout.Dimensions{}
	var labelCall op.CallOp
	if txt != "" {
		labelGtx := typeset.WithFill(gtx, fill)
		labelGtx.Constraints.Min = image.Point{}
		if maxLabelW := gtx.Constraints.Max.X - 2*pad - sign - signGap - markGap - mark; maxLabelW > 0 {
			labelGtx.Constraints.Max.X = maxLabelW
		}
		mLabel := op.Record(gtx.Ops)
		labelDims = typeset.Text(labelGtx, shaper, txt, tok.style, fg, 1)
		labelCall = mLabel.Stop()
	}

	w := 2*pad + sign + signGap + labelDims.Size.X + markGap + mark
	h := max(lineBox, labelDims.Size.Y)
	w = min(w, gtx.Constraints.Max.X)
	h = min(h, gtx.Constraints.Max.Y)

	size := image.Pt(w, h)
	// The corner is clamped to half the height, so a badge squeezed by its
	// constraints rounds to a stadium rather than drawing a corner larger
	// than the box it belongs to.
	radius := min(gtx.Dp(unit.Dp(fillRadius(tok.radius))), h/2)
	if hasText {
		paint.FillShape(gtx.Ops, fill, clip.RRect{
			Rect: image.Rectangle{Max: size},
			NW:   radius, NE: radius, SE: radius, SW: radius,
		}.Op(gtx.Ops))
	}

	x := pad
	if sign > 0 {
		so := op.Offset(image.Pt(x, (h-sign)/2)).Push(gtx.Ops)
		inner := sign
		if disc {
			paint.FillShape(gtx.Ops, fill, clip.Ellipse{Max: image.Pt(sign, sign)}.Op(gtx.Ops))
			inner = discSign(sign)
		}
		io := op.Offset(image.Pt((sign-inner)/2, (sign-inner)/2)).Push(gtx.Ops)
		symbol(gtx, inner, fg)
		io.Pop()
		so.Pop()
		x += sign + signGap
	}
	if txt != "" {
		lo := op.Offset(image.Pt(x, (h-labelDims.Size.Y)/2)).Push(gtx.Ops)
		labelCall.Add(gtx.Ops)
		lo.Pop()
		x += labelDims.Size.X
	}

	// layout.Dimensions.Baseline is measured up from the bottom edge. A
	// symbol-only badge reports zero, which Gio reads as "align me by my box".
	baseline := 0
	if txt != "" {
		below := h - labelDims.Size.Y
		baseline = labelDims.Baseline + below - below/2
	}

	// A semantic op attaches to the innermost clip area around it, so a badge
	// without an area of its own would write its text onto whatever area
	// encloses it, and a page of badges would leave one name.
	//
	// The close mark stays outside this area: a pointer area is clipped by
	// the areas above it, and the mark's target is larger than the badge.
	sem := clip.Rect{Max: size}.Push(gtx.Ops)
	semantic.LabelOp(txt).Add(gtx.Ops)
	semantic.DescriptionOp(desc).Add(gtx.Ops)
	sem.Pop()

	if !dismissible {
		return layout.Dimensions{Size: size, Baseline: baseline}
	}

	origin := image.Pt(x+markGap, (h-mark)/2)
	markFg := fg
	if !hasText {
		// A bare sign's close mark is not in the sign's colour: it is an
		// affordance on a piece of text, so it takes the platform's secondary
		// label like every other small mark beside a word.
		markFg = vgcolor.Flatten(tok.platform.SecondaryLabel, standsOn)
	}

	// The close mark's region answers the pointer, not the x inside it: a
	// field is what makes a 24 dp target findable at all. The hover and press
	// overlays are a coverage, so each is flattened onto what it lands on.
	// The mark keeps its colour under the pointer, because an overlay
	// composites and the mark still reads through it.
	overlayOn := standsOn
	if hasText {
		overlayOn = fill
	}
	if overlay := s.overlay(tok.platform, overlayOn); overlay.A != 0 {
		if hasText {
			left := origin.X - markGap/2
			paint.FillShape(gtx.Ops, overlay, clip.RRect{
				Rect: image.Rectangle{Min: image.Pt(left, 0), Max: size},
				NE:   radius, SE: radius,
			}.Op(gtx.Ops))
		} else {
			markRad := min(mark/2, gtx.Dp(unit.Dp(fillRadius(tok.radius))))
			paint.FillShape(gtx.Ops, overlay, clip.RRect{
				Rect: image.Rectangle{Min: origin, Max: origin.Add(image.Pt(mark, mark))},
				NW:   markRad, NE: markRad, SE: markRad, SW: markRad,
			}.Op(gtx.Ops))
		}
	}
	drawClose(gtx, origin, mark, markFg)
	registerCloseTarget(gtx, desc, origin, mark, dismiss)
	return layout.Dimensions{Size: size, Baseline: baseline}
}

func drawClose(gtx layout.Context, origin image.Point, mark int, c color.NRGBA) {
	stroke := closeStrokeDp * gtx.Metric.PxPerDp
	if stroke < 1 {
		// A zero or unset metric would erase the mark; a sub-pixel width
		// would leave it a smear.
		stroke = 1
	}
	// Inset by the stroke's half-width so the arms end inside the square
	// rather than bleeding a half-stroke past it on the diagonal.
	in := stroke / 2
	x0, y0 := float32(origin.X)+in, float32(origin.Y)+in
	x1, y1 := float32(origin.X+mark)-in, float32(origin.Y+mark)-in

	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(x0, y0))
	p.LineTo(f32.Pt(x1, y1))
	p.MoveTo(f32.Pt(x1, y0))
	p.LineTo(f32.Pt(x0, y1))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: stroke}.Op())
}

// The badge's own reported size is unaffected: a caller laying badges out
// spaces the text it can see, not the slop behind them. Where the slop of
// two targets overlaps, the one laid out later wins it, as Gio delivers to
// the topmost area.
func registerCloseTarget(gtx layout.Context, desc string, origin image.Point, mark int, dismiss *widget.Clickable) {
	if dismiss == nil {
		return
	}
	target := gtx.Dp(unit.Dp(CloseHitDp))
	if target < mark {
		target = mark
	}
	off := op.Offset(image.Pt(origin.X-(target-mark)/2, origin.Y-(target-mark)/2)).Push(gtx.Ops)
	dismiss.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.ClassOp(semantic.Button).Add(gtx.Ops)
		// What the mark removes is this text, so a reader reaching the mark is
		// told which text rather than a word this package invented for it.
		semantic.LabelOp(desc).Add(gtx.Ops)
		semantic.EnabledOp(true).Add(gtx.Ops)
		pointershape.OverSize(gtx.Ops, image.Pt(target, target), pointer.CursorPointer)
		return layout.Dimensions{Size: image.Pt(target, target)}
	})
	off.Pop()
}
