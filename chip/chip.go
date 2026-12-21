package chip

import (
	"image"
	"image/color"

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

	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"

	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
)

type Purpose uint8

const (
	// It is the zero value, so a [Props] naming no purpose draws an assist chip.
	Assist Purpose = iota

	Filter

	Input

	Suggestion
)

// The other purposes ignore [RenderState.Selected] and [Props.Selected], so a
// caller cannot draw a selected assist chip by mistake.
func (i Purpose) Selectable() bool { return i == Filter }

func (i Purpose) Dismissible() bool { return i == Input }

// The platform draws its marks in the band from the title's baseline to its cap
// height: measured offscreen against a system-font title at three sizes, its
// plus, check and cross measure 1.11 to 1.21 times the cap height. The excess is
// the half-stroke that a line straddling the band leaves outside it.
//
// It does not move with the density: the band belongs to the title's size.
func MarkDp(style tokens.TextStyle) float32 { return style.FaceMetrics().CapHeight }

// It is larger than [MarkDp] because an [Input] chip's leading symbol is a
// picture of a thing rather than a sign for one, and round because that
// separates the two at a glance.
const AvatarDp = 24

// It is larger than the mark is drawn, because a pointer cannot be asked to
// land on a mark a few dp across. It is small enough not to reach past both
// ends of the chip.
const DismissHitDp = 24

// Every other edge in this library is drawn at this width. It is a width rather
// than a token because no scale in the system carries line weights.
const edgeDp = unit.Dp(1)

// The marks and the text are drawn at one weight. Measured offscreen at three
// sizes, the platform's plus, check and cross have a stroke band of 0.82 to
// 1.02 times their title's stem, diagonals included.
func MarkStrokeDp(style tokens.TextStyle) float32 { return style.FaceMetrics().Stem }

// sizePx is the title's cap band ([MarkDp]), except in an [Input] chip's
// leading slot, where it is [AvatarDp]. A painter that strokes to the edge of
// that box lands in the band the text occupies; one that draws a small figure
// in its middle leaves a hole at the chip's leading end.
//
// A nil Symbol draws no leading mark and no gap after it. A painter that draws
// its own picture may ignore col; one that draws a sign must honour it, because
// col is what reads on the body the chip drew.
type Symbol func(gtx layout.Context, sizePx int, col color.NRGBA)

// The zero value is a resting, unselected chip.
type RenderState struct {
	// Selected is honoured only where [Purpose.Selectable] is true.
	Selected bool

	// The chip's rim and the outer half of its focus ring land on this fill rather
	// than on the chip's own, because the platform's seam and focus indicator are
	// coverages rather than colours. The zero value is the window's own plane.
	Surface color.NRGBA

	Hovered bool
	Pressed bool
	Focused bool
}

// It is exported because anything drawn behind or beside a chip needs the
// answers the chip drew with, and re-deriving them at the call site is how two
// answers appear.
type Colors struct {
	// The press or hover overlay is already flattened into Fill.
	Fill color.NRGBA

	// A selected chip has no rim: the fill has arrived and the edge is not
	// needed twice. Ring is the focus ring's colour where it lies past the
	// chip's box, on the surface the chip stands on.
	Outline  color.NRGBA
	Outlined bool
	Ring     color.NRGBA

	// Mark colours the leading symbol and the selected filter's checkmark.
	Label color.NRGBA
	Mark  color.NRGBA

	// Dismiss is a field of its own because the platform draws the dismiss mark
	// weaker than the text beside it.
	Dismiss color.NRGBA
}

// Every colour that carries a coverage is flattened onto the fill it lands on,
// so the answers are opaque and the chip hands Gio no coverage to composite.
func Resolve(p tokens.PlatformColors, i Purpose, s RenderState) Colors {
	standsOn := surface.Or(s.Surface, p.WindowBackground)

	fill, outlined := p.PushButtonFill, true
	label, mark := p.ControlText, p.ControlText
	if s.Selected && i.Selectable() {
		fill, outlined = p.SelectedContentBackground, false
		label, mark = p.AlternateSelectedControlText, p.AlternateSelectedControlText
	}
	switch {
	case s.Pressed:
		fill = vgcolor.Flatten(p.PressOverlay, fill)
	case s.Hovered:
		fill = vgcolor.Flatten(p.HoverOverlay, fill)
	}
	return Colors{
		Fill:     fill,
		Outline:  vgcolor.Flatten(p.Separator, standsOn),
		Outlined: outlined,
		Ring:     focus.RingColor(p, standsOn),
		Label:    vgcolor.Flatten(label, fill),
		Mark:     vgcolor.Flatten(mark, fill),
		Dismiss:  vgcolor.Flatten(p.SecondaryLabel, fill),
	}
}

// A chip handed to a container that centres what it is given parts from its
// reserved cap by half the slack, and only the chip knows both widths. Only
// the horizontal axis is pinned, because the vertical one is already settled
// by whatever row the chip stands in.
//
// A pin costs the container the drawn rect, so set it only where nothing
// upstream needs that rect. A container that aligns what it is given needs no
// pin.
type Pin uint8

const (
	// PinNone is the zero value: only the chip drawn is reported.
	PinNone Pin = iota

	PinLeading

	PinTrailing
)

// It reports the offered box rather than w's own size, so a caller upstream
// finds the pinned edge where it asked for it. The whole of w is offset, the
// dismiss mark's target included, so every pointer area stays with its chip.
func (p Pin) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	if p == PinNone {
		return w(gtx)
	}
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()

	box := dims.Size
	box.X = max(box.X, gtx.Constraints.Max.X)
	off := 0
	if p == PinTrailing {
		off = box.X - dims.Size.X
	}
	o := op.Offset(image.Pt(off, 0)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	o.Pop()
	return layout.Dimensions{Size: box, Baseline: dims.Baseline}
}

type Props struct {
	Title string

	// The zero value is [Assist].
	Purpose Purpose

	// A nil Icon draws none. A selected [Filter] chip draws its checkmark in this
	// slot instead.
	Icon Symbol

	// Selected seeds a [Filter] chip on subscribe. A later Selected does not move
	// a running instance; rebuild the subscription to reseed one. Every other
	// purpose ignores it.
	Selected bool

	// An empty Description falls back to Title.
	Description string

	// Set it where the box is a cap the caller sized and something between the
	// caller and the chip does the placing. A chip laid out Rigid in a flex is
	// offered the whole row, and a pin would have it report the whole row.
	Pin Pin

	// When it is set, the caller owns &Clickable as the chip's focus tag and may
	// read Clickable.Clicked(gtx): a container that drives focus itself uses this
	// to avoid a doubled focus ring. When it is nil, the chip owns a clickable that
	// survives every theme emission.
	Clickable *widget.Clickable

	// On a [Filter] chip it fires with OnSelect, after the selection has moved.
	// The gtx is the frame's context, so a consumer may emit
	// mvu.MessageOp{Message: …}.Add(gtx.Ops) from inside it.
	OnClick func(gtx layout.Context)

	// Only a [Filter] chip calls it.
	OnSelect func(gtx layout.Context, selected bool)

	// Both Message and OnClick fire when both are set. They fire from the one poll
	// of the clickable, so a click and a Space cannot dispatch twice.
	Message any

	// The chip does not remove itself: the caller removes the token. An [Input]
	// chip draws its mark whether or not OnDismiss is set.
	OnDismiss func(gtx layout.Context)

	// DismissMessage and OnDismiss both fire when both are set.
	DismissMessage any

	// Leave it nil in normal use: the chip then shapes with the theme's shaper. Set
	// it only when this chip must shape with a different one, as a golden test
	// that pins its faces does.
	Shaper *text.Shaper

	// Set it where the chip does not stand on the window's own plane.
	Surface color.NRGBA
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	title    tokens.TextStyle // the SystemFont role
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	density  tokens.Density
	shaper   *text.Shaper
}

// The pointer target is the drawn chip, so a row of chips claims no more room
// than it shows. [Props.Pin] moves the chip and its target together.
//
// Interaction state lives in the rx.Defer scope and survives every theme
// emission for the life of the subscription.
func Chip(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Typography, t.Spacing, t.Radius, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					title:    typ.SystemFont,
					spacing:  n.Third,
					radius:   n.Fourth,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	return rx.Defer(func() rx.Observable[layout.Widget] {
		// Allocated once per subscription, so hover, press, focus and the filter's
		// selection survive every theme emission.
		var ownClick, dismiss widget.Clickable
		selected := props.Selected && props.Purpose.Selectable()

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			desc := props.Description
			if desc == "" {
				desc = props.Title
			}

			return func(gtx layout.Context) layout.Dimensions {
				click := props.Clickable
				if click == nil {
					click = &ownClick
				}

				// Both clickables are drained every frame: a queued click left behind would
				// fire on a later frame against a token the caller has already taken away.
				// Each is drained to one event, because a double click on a mark is one
				// dismissal.
				dismissed := false
				if props.Purpose.Dismissible() {
					for dismiss.Clicked(gtx) {
						dismissed = true
					}
				}
				activated := false
				for click.Clicked(gtx) {
					activated = true
				}

				if dismissed {
					// The mark's pointer area lies over the body's and Gio delivers to both, so
					// the component enforces here that a click on the mark is not a click on the
					// body.
					if props.OnDismiss != nil {
						props.OnDismiss(gtx)
					}
					if props.DismissMessage != nil {
						mvu.MessageOp{Message: props.DismissMessage}.Add(gtx.Ops)
					}
				} else if activated {
					// Clicked reports a pointer click and a Space or Enter alike, so both paths
					// leave from this one poll.
					if props.Purpose.Selectable() {
						selected = !selected
						if props.OnSelect != nil {
							props.OnSelect(gtx, selected)
						}
					}
					if props.OnClick != nil {
						props.OnClick(gtx)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}

				s := RenderState{
					Selected: selected,
					Surface:  props.Surface,
					// The dismiss mark's area takes the pointer from the body's, so the body reads
					// both: a chip whose mark is under the finger is a chip under the finger.
					Hovered: click.Hovered() || dismiss.Hovered(),
					Pressed: click.Pressed() || dismiss.Pressed(),
					Focused: gtx.Focused(click),
				}

				// The focus band straddles the chip's own box, and a
				// Clickable clips what it wraps to that box, so the band is
				// collected inside and painted here, outside it.
				return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					return props.Pin.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return click.Layout(gtx,
							func(gtx layout.Context) layout.Dimensions {
								return draw(gtx, shaper, props.Title, props.Purpose, props.Icon,
									tok, s, desc, &dismiss)
							})
					})
				})
			}
		})
	})
}

// icon may be nil; a selected [Filter] chip leads with the checkmark whether
// or not one was given. Pass tokens.DefaultTypography.SystemFont as
// titleStyle. The shaper is required: pass the theme's
// tokens.Typography.Shaper() or, in a golden test, its DeterministicShaper.
//
// Render registers no pointer areas; [Chip] does.
func Render(
	shaper *text.Shaper,
	title string,
	i Purpose,
	icon Symbol,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	titleStyle tokens.TextStyle,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: p, title: titleStyle, spacing: sp, radius: rad, density: d}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return draw(gtx, shaper, title, i, icon, tok, s, title, nil)
		})
	}
}

func draw(
	gtx layout.Context,
	shaper *text.Shaper,
	title string,
	i Purpose,
	icon Symbol,
	tok resolvedTokens,
	s RenderState,
	desc string,
	dismiss *widget.Clickable,
) layout.Dimensions {
	selected := s.Selected && i.Selectable()
	col := Resolve(tok.platform, i, s)

	padH := gtx.Dp(unit.Dp(tok.density.ChipPaddingX))
	gap := gtx.Dp(unit.Dp(tok.spacing.S2))

	// The marks are capped at the body's inner height, so a mark never lies on the
	// rim it stands inside.
	band := max(gtx.Dp(edgeDp), 1)
	chipH := gtx.Dp(unit.Dp(tok.density.ChipHeight()))
	iconPx := min(gtx.Dp(unit.Dp(MarkDp(tok.title))), chipH-2*band)

	lead, avatar := 0, false
	switch {
	case selected:
		lead = iconPx
	case icon == nil:
	case i == Input:
		lead, avatar = min(gtx.Dp(unit.Dp(AvatarDp)), chipH-2*band), true
	default:
		lead = iconPx
	}
	trail := 0
	if i.Dismissible() {
		trail = iconPx
	}
	leadGap, trailGap := 0, 0
	if lead > 0 && title != "" {
		leadGap = gap
	}
	if trail > 0 {
		trailGap = gap
	}

	titleDims := layout.Dimensions{}
	var titleCall op.CallOp
	if title != "" {
		titleGtx := typeset.WithFill(gtx, col.Fill)
		titleGtx.Constraints.Min = image.Point{}
		if w := gtx.Constraints.Max.X - 2*padH - lead - leadGap - trailGap - trail; w > 0 {
			titleGtx.Constraints.Max.X = w
		}
		mTitle := op.Record(gtx.Ops)
		titleDims = typeset.Text(titleGtx, shaper, title, tok.title, col.Label, 1)
		titleCall = mTitle.Stop()
	}

	// Sized to content, not to the width it was given: a chip that stretched would
	// be a banner.
	//
	// The height is the density's chip height under the title's own line box, not
	// a floor over the control family's padding rule: a chip is shorter than a
	// button by construction and spends no padding on this axis.
	h := max(chipH, titleDims.Size.Y)
	h = min(h, gtx.Constraints.Max.Y)

	// In front of the avatar, the leading padding is the clearance the avatar has
	// above and below itself. The text padding there would leave a hole at the
	// chip's leading end.
	leadPad := padH
	if avatar {
		leadPad = (h - lead) / 2
	}

	w := leadPad + lead + leadGap + titleDims.Size.X + trailGap + trail + padH
	w = min(w, gtx.Constraints.Max.X)
	size := image.Pt(w, h)
	box := image.Rectangle{Max: size}

	// The edge is nested fills, not a stroke on the shape's path. A stroke is
	// centred on its path, so half a hair of it would fall outside the reported
	// box and every pixel of it would blend the two colours.
	//
	// A focused chip keeps the rim it has at rest and measures the same box.
	radius := min(gtx.Dp(unit.Dp(tok.radius.Lg)), h/2)
	edgeColor, edged := col.Outline, col.Outlined
	inner, innerRad := box, radius
	if edged {
		paint.FillShape(gtx.Ops, edgeColor, rrect(gtx.Ops, box, radius))
		if in := box.Inset(band); in.Dx() > 0 && in.Dy() > 0 {
			inner, innerRad = in, max(radius-band, 0)
		}
	}
	paint.FillShape(gtx.Ops, col.Fill, rrect(gtx.Ops, inner, innerRad))
	if s.Focused {
		over := col.Fill
		if edged {
			over = edgeColor
		}
		focus.Ring(gtx, box, radius, col.Ring, focus.RingColor(tok.platform, over))
	}

	// The row is laid from the leading padding rather than centred, because a chip
	// clamped narrower than its content must lose its trailing end and not both.

	// The cap band sits at the title's baseline less the band's height, and only
	// typeset's report of the baseline knows where that is. The line box is taller
	// than the glyphs and its leading is not split evenly around them, so a mark
	// centred in the chip lands a pixel low.
	//
	// A title-less chip has no band, so its mark keeps the chip's own middle.
	markY := (h - iconPx) / 2
	if title != "" {
		baseline := (h-titleDims.Size.Y)/2 + titleDims.Size.Y - titleDims.Baseline
		markY = baseline - iconPx
	}

	x := leadPad
	if lead > 0 {
		// The avatar is a picture rather than a mark on the line: it is taller than the
		// band the text occupies, so it is centred on the chip.
		leadY := markY
		if avatar {
			leadY = (h - lead) / 2
		}
		lo := op.Offset(image.Pt(x, leadY)).Push(gtx.Ops)
		switch {
		case selected:
			drawCheck(gtx, lead, stroke(gtx, tok.title), col.Mark)
		case avatar:
			// The avatar slot is corner-full, and the clip is the chip's to
			// apply: a painter handed a square box would otherwise put square
			// corners in a round slot.
			cl := clip.RRect{Rect: image.Rectangle{Max: image.Pt(lead, lead)},
				NW: lead / 2, NE: lead / 2, SE: lead / 2, SW: lead / 2}.Push(gtx.Ops)
			icon(gtx, lead, col.Mark)
			cl.Pop()
		default:
			icon(gtx, lead, col.Mark)
		}
		lo.Pop()
		x += lead + leadGap
	}
	if title != "" {
		lo := op.Offset(image.Pt(x, (h-titleDims.Size.Y)/2)).Push(gtx.Ops)
		titleCall.Add(gtx.Ops)
		lo.Pop()
		x += titleDims.Size.X
	}

	// A semantic op attaches to the innermost clip area around it, so a chip
	// without an area of its own would write its title onto the area that encloses
	// it. A purpose other than the filter is a button, because that is what
	// activating it does.
	//
	// The dismiss mark stays outside this area: a pointer area is clipped by the
	// areas above it, and the mark's target is larger than the mark.
	sem := clip.Rect{Max: size}.Push(gtx.Ops)
	if i.Selectable() {
		semantic.ClassOp(semantic.CheckBox).Add(gtx.Ops)
		semantic.SelectedOp(selected).Add(gtx.Ops)
	} else {
		semantic.ClassOp(semantic.Button).Add(gtx.Ops)
	}
	semantic.LabelOp(title).Add(gtx.Ops)
	semantic.DescriptionOp(desc).Add(gtx.Ops)
	semantic.EnabledOp(true).Add(gtx.Ops)
	sem.Pop()

	pointershape.OverSize(gtx.Ops, size, pointer.CursorPointer)

	if trail > 0 {
		origin := image.Pt(x+trailGap, markY)
		mo := op.Offset(origin).Push(gtx.Ops)
		drawCross(gtx, trail, stroke(gtx, tok.title), col.Dismiss)
		mo.Pop()
		registerDismissTarget(gtx, desc, origin, trail, dismiss)
	}
	return layout.Dimensions{Size: size}
}

func rrect(ops *op.Ops, box image.Rectangle, r int) clip.Op {
	return clip.RRect{Rect: box, NW: r, NE: r, SE: r, SW: r}.Op(ops)
}

// Never under one pixel: a zero or unset metric would erase a mark, and a
// sub-pixel width would leave it a smear.
func stroke(gtx layout.Context, style tokens.TextStyle) float32 {
	if w := MarkStrokeDp(style) * gtx.Metric.PxPerDp; w >= 1 {
		return w
	}
	return 1
}

// The foot sits below the check's own midline, so the shorter arm reads as an
// arm and not as a serif. The path runs to the box's edges and the stroke
// straddles them: that half-stroke is the whole licence the platform's own
// marks take.
func drawCheck(gtx layout.Context, size int, w float32, c color.NRGBA) {
	x0, x1 := float32(0), float32(size)
	y0, y1 := float32(0), float32(size)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(x0, (y0+y1)/2))
	p.LineTo(f32.Pt(x0+(x1-x0)*0.36, y1))
	p.LineTo(f32.Pt(x1, y0))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: w}.Op())
}

func drawCross(gtx layout.Context, size int, w float32, c color.NRGBA) {
	x0, y0 := float32(0), float32(0)
	x1, y1 := float32(size), float32(size)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(x0, y0))
	p.LineTo(f32.Pt(x1, y1))
	p.MoveTo(f32.Pt(x1, y0))
	p.LineTo(f32.Pt(x0, y1))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: w}.Op())
}

// It is registered after the body's area, so it takes the pointer where the two
// overlap. The chip's reported size is unaffected: a caller spaces the chips it
// can see, not the slop behind them.
func registerDismissTarget(gtx layout.Context, desc string, origin image.Point, mark int, dismiss *widget.Clickable) {
	if dismiss == nil {
		return
	}
	target := max(gtx.Dp(unit.Dp(DismissHitDp)), mark)
	off := op.Offset(image.Pt(origin.X-(target-mark)/2, origin.Y-(target-mark)/2)).Push(gtx.Ops)
	dismiss.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.ClassOp(semantic.Button).Add(gtx.Ops)
		// The chip's own text names the target, so a screen reader says which token
		// the mark removes.
		semantic.LabelOp(desc).Add(gtx.Ops)
		semantic.EnabledOp(true).Add(gtx.Ops)
		pointershape.OverSize(gtx.Ops, image.Pt(target, target), pointer.CursorPointer)
		return layout.Dimensions{Size: image.Pt(target, target)}
	})
	off.Pop()
}
