package tooltip

import (
	"image"
	"image/color"
	"sync/atomic"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/attachment"
	"github.com/vibrantgio/components/internal/surface"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// It applies when Props.Delay is zero or negative.
var DefaultDelay = tokens.Motion.DurXSlow

// MEASURED: the widest text box of the platform's help tags with long text,
// finder-help-tag-view-{light,dark}.png in the macOS reference. The View tag
// is 264 px wide less 6 px of padding on each side, which is 252.
var MaxTextWidth = unit.Dp(252)

type Placement = attachment.Side

const (
	Top    = attachment.Top
	Bottom = attachment.Bottom
	Left   = attachment.Left
	Right  = attachment.Right
)

// Trigger must be non-nil unless Anchor says where the trigger already stands.
// Text may be empty: the surface still renders, at its minimum padded size.
type Props struct {
	Text      string
	Trigger   layout.Widget
	Delay     time.Duration
	Placement Placement

	// A caller that has drawn its own trigger gives where it stands inside the
	// frame. It is read once a frame, because such a place moves with the
	// wrapping and the scroll. With an anchor, Props.Trigger is optional, and
	// a trigger that is given is drawn at the anchor rather than centred.
	//
	// The component registers no area over the anchor and hit-tests nothing:
	// the caller's control is hit-tested by whatever drew it, and a second
	// area over it would be a hover that competes with the real one. A caller
	// lays an anchored tooltip out while its own trigger holds the pointer or
	// the keyboard, and gives the empty rectangle when it holds neither. An
	// empty anchor is the trigger gone, and the annotation leaves with it.
	//
	// A nil Anchor lays Props.Trigger out as layout.Center does.
	Anchor func(gtx layout.Context) image.Rectangle

	// For a button, it is the *widget.Clickable passed as its Props.Clickable.
	// The tooltip only reads the focus: Gio delivers a focus event only to the
	// tag that gains or loses the focus, so the hover area cannot observe it,
	// and a tag the tooltip registered to observe it would be a Tab stop of
	// its own. Nil is for a trigger that is not a control, which is then shown
	// on hover alone. An anchored tooltip does not read it; its anchor says
	// when the trigger holds the keyboard.
	TriggerTag event.Tag

	// If non-nil, it is asked on every frame the surface is drawn for the
	// rectangle the surface may occupy, in the coordinates the tooltip is laid
	// out in: the trigger's box, or the anchor, lies inside it.
	//
	// The caller is asked because a component cannot see past its own box: Gio
	// passes it constraints and no readback of the transform or of the clip
	// its ancestors set. The rectangle is measured where the window was laid
	// out, not picked.
	//
	// Nil leaves an unanchored surface on the side asked for, with its text
	// set up to MaxTextWidth, bounded by the window alone; an anchored one
	// with nil takes the frame it is laid out in as its room.
	AvailableRoom func(gtx layout.Context) image.Rectangle

	// Nil uses the theme's shaper. A shaper is not safe to use from two
	// goroutines; Gio lays every layout.Widget out on the one goroutine that
	// runs the event loop, which makes sharing it correct.
	Shaper *text.Shaper

	// The tooltip stands on this opaque fill. The edge and the shadow are
	// black at a coverage, and the platform composites them on this fill in
	// encoded sRGB. The zero value is the window's own plane.
	Surface color.NRGBA

	// Give each window its own. A nil Arbiter gets this tooltip one of its
	// own, so it arbitrates with nobody.
	Arbiter *Arbiter
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	style    tokens.TextStyle
	shaper   *text.Shaper // nil in the Render path
	delay    time.Duration
}

func textStyle(typ tokens.Typography) tokens.TextStyle { return typ.SmallSystemFont }

// Where a layout set [attachment.Surfaces] on the context, the trigger's
// offset inside the window is decided only after the tooltip is laid out, so
// the surface is not drawn then: the tooltip records it in the Surfaces. A
// layout between that layout and the tooltip that pushes an offset moves the
// Surfaces and the available room together with [attachment.AvailableRoomAt]
// before it lays its child out. A layout that pushes an offset without moving
// them places the surface away from its trigger.
func Tooltip(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Spacing, t.Radius, t.Typography, t.Motion),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.SpacingScale, tokens.RadiusScale, tokens.Typography, tokens.MotionScale]) resolvedTokens {
				typ := n.Fourth
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Second,
					radius:   n.Third,
					style:    textStyle(typ),
					shaper:   typ.Shaper(),
					delay:    n.Fifth.DurXSlow,
				}
			},
		)
	})
	return func(observe rx.Observer[layout.Widget], sched rx.Scheduler, sub rx.Subscriber) {
		// A subscription that goes while its tooltip is up has to say so, or
		// the arbiter it is top of would hold a tooltip nothing can hide.
		st := newState(props)
		// A stream that ran out is not a tooltip that went: the last
		// layout.Widget it emitted is still the caller's and is still laid
		// out, so only an unsubscription arriving before the completion is
		// a drop.
		var complete atomic.Bool
		sub.OnUnsubscribe(func() {
			if !complete.Load() {
				st.dropped.Store(true)
			}
		})
		widgets := rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			delay := props.Delay
			if delay <= 0 {
				delay = tok.delay
			}
			return func(gtx layout.Context) layout.Dimensions {
				return drawTooltip(gtx, shaper, props, delay, tok, st, true)
			}
		})
		widgets(func(next layout.Widget, err error, done bool) {
			if done {
				complete.Store(true)
			}
			observe(next, err, done)
		}, sched, sub)
	}
}

// The returned layout.Widget performs no input handling or arbitration: pass
// shown=true to render the trigger plus the floating surface, shown=false to
// render only the trigger. Production code uses Tooltip, which reads the
// shaper and the same text style off the theme.
//
// Pass tokens.DefaultTypography.SmallSystemFont as style for the default
// desktop look. There is no density parameter: a tooltip surface wraps its
// text and sizes no control.
func Render(
	shaper *text.Shaper,
	props Props,
	shown bool,
	colors tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	style tokens.TextStyle,
) layout.Widget {
	tok := resolvedTokens{platform: colors, spacing: sp, radius: rad, style: style}
	return func(gtx layout.Context) layout.Dimensions {
		return drawStatic(gtx, shaper, props, tok, shown)
	}
}

// One instance is owned by each Tooltip subscription. Its address is the
// tooltip's identity inside the Arbiter. A tooltip is visible exactly while it
// holds top, so that identity is the whole of its visible state: no shown flag
// here can fall out of step with the arbiter.
type tooltipState struct {
	arb *Arbiter

	// It is set from whichever goroutine unsubscribed: a caller that rebuilds
	// its tooltip for every value it says does so from its own stream. It is
	// read on the frame goroutine, which then drops the arbitration this
	// tooltip was holding when it went. The flag is an atomic because the two
	// ends are two goroutines; the Arbiter's top stays a plain field written
	// only during layout.
	dropped atomic.Bool

	// entryAt is zero while the trigger has neither hover nor focus. It is
	// both the dwell timer's start and the edge detector for entry and exit.
	entryAt time.Time
	// The dwell test is a level, "entryAt + delay is in the past", which stays
	// true for as long as the pointer sits still. So without a latch a tooltip
	// hidden by a later claimant would take top straight back on its next
	// layout, and the two would trade the register every frame. One dwell buys
	// one show; a fresh entry buys the next.
	claimed bool

	hov gesture.Hover
}

func newState(props Props) *tooltipState {
	arb := props.Arbiter
	if arb == nil {
		arb = NewArbiter()
	}
	return &tooltipState{arb: arb}
}

func drawTooltip(
	gtx layout.Context,
	shaper *text.Shaper,
	props Props,
	delay time.Duration,
	tok resolvedTokens,
	st *tooltipState,
	live bool,
) layout.Dimensions {
	frame := gtx.Constraints.Max

	triggerDims, triggerPos, triggerOps, size := placeTrigger(gtx, props, frame)
	triggerRect := image.Rectangle{Min: triggerPos, Max: triggerPos.Add(triggerDims.Size)}

	// The drain happens before the hit-area registration below, so the gesture
	// reflects this frame's state. An anchored trigger is hit-tested by
	// nothing here: the caller owns it, and the anchor standing is the whole
	// of what this component knows about it.
	var active bool
	switch {
	case !live:
	case props.Anchor != nil:
		active = !triggerRect.Empty()
	default:
		hovered := st.hov.Update(gtx.Source)
		focused := props.TriggerTag != nil && gtx.Focused(props.TriggerTag)
		active = hovered || focused
	}

	// Nothing polls "am I still top": losing top is not an event this tooltip
	// has to notice, because holding it is the only thing that makes it paint.
	if live {
		switch {
		case active && st.entryAt.IsZero():
			// The redraw at entry+delay wakes the tooltip to show even when no
			// other input arrives.
			st.entryAt = gtx.Now
			st.claimed = false
			gtx.Execute(op.InvalidateCmd{At: st.entryAt.Add(delay)})
		case !active && !st.entryAt.IsZero():
			st.entryAt = time.Time{}
			st.claimed = false
			st.arb.release(st)
		}
		// The guard is claimed rather than "am I visible": the dwell test is a
		// level, and one dwell buys exactly one show.
		if active && !st.claimed && !gtx.Now.Before(st.entryAt.Add(delay)) {
			st.claimed = true
			st.arb.claim(st)
		}
	}

	// Registered after the trigger, the hover area is above the trigger's own
	// areas in the hit order, so Enter and Leave are delivered to the tooltip.
	// It passes through, so every pointer event is also delivered to the
	// control drawn under it. An anchored trigger gets no area: it is the
	// caller's own control, already hit-tested.
	{
		triggerOff := op.Offset(triggerPos).Push(gtx.Ops)
		triggerOps.Add(gtx.Ops)
		if live && props.Anchor == nil {
			pass := pointer.PassOp{}.Push(gtx.Ops)
			triggerClip := clip.Rect{Max: triggerDims.Size}.Push(gtx.Ops)
			st.hov.Add(gtx.Ops)
			triggerClip.Pop()
			pass.Pop()
		}
		triggerOff.Pop()
	}

	if st.arb.isTop(st) {
		placeSurface(gtx, shaper, props, tok, triggerRect, frame)
	}

	return layout.Dimensions{Size: size}
}

// It mirrors the layout math of drawTooltip, so the static frame matches the
// live frame at shown=true.
func drawStatic(
	gtx layout.Context,
	shaper *text.Shaper,
	props Props,
	tok resolvedTokens,
	shown bool,
) layout.Dimensions {
	frame := gtx.Constraints.Max
	triggerDims, triggerPos, triggerOps, size := placeTrigger(gtx, props, frame)
	triggerRect := image.Rectangle{Min: triggerPos, Max: triggerPos.Add(triggerDims.Size)}

	triggerOff := op.Offset(triggerPos).Push(gtx.Ops)
	triggerOps.Add(gtx.Ops)
	triggerOff.Pop()

	if shown {
		placeSurface(gtx, shaper, props, tok, triggerRect, frame)
	}
	return layout.Dimensions{Size: size}
}

// Centred in the minimum size, the tooltip reports the larger of the minimum
// and the trigger, as layout.Center does, so a tooltip wrapped around a
// control takes exactly the control's place. An anchored tooltip reports the
// whole frame. An anchored trigger takes the anchor's size whether or not
// there is a Props.Trigger to draw at it, because the anchor is the box the
// pointer is tested against and the annotation is placed beside.
func placeTrigger(gtx layout.Context, props Props, frame image.Point) (layout.Dimensions, image.Point, op.CallOp, image.Point) {
	var anchor image.Rectangle
	if props.Anchor != nil {
		anchor = props.Anchor(gtx)
	}
	triggerGtx := gtx
	triggerGtx.Constraints = layout.Constraints{Max: frame}
	if props.Anchor != nil {
		triggerGtx.Constraints = layout.Exact(anchor.Size())
	}
	macro := op.Record(gtx.Ops)
	var dims layout.Dimensions
	if props.Trigger != nil {
		dims = props.Trigger(triggerGtx)
	}
	call := macro.Stop()
	if props.Anchor != nil {
		dims.Size = anchor.Size()
		return dims, anchor.Min, call, frame
	}
	size := image.Pt(max(gtx.Constraints.Min.X, dims.Size.X), max(gtx.Constraints.Min.Y, dims.Size.Y))
	return dims, image.Pt((size.X-dims.Size.X)/2, (size.Y-dims.Size.Y)/2), call, size
}

// A surface with no available room reported is laid out in this extent: wide
// and tall enough that a one-line annotation is never shortened by it.
const unbounded = 1 << 20

// The room is in the tooltip's own coordinates. The bool reports whether any
// bound is known.
func availableRoom(gtx layout.Context, props Props, frame image.Point) (image.Rectangle, bool) {
	switch {
	case props.AvailableRoom != nil:
		return props.AvailableRoom(gtx), true
	case props.Anchor != nil:
		return image.Rectangle{Max: frame}, true
	}
	return image.Rect(-unbounded, -unbounded, unbounded, unbounded), false
}

func placeSurface(
	gtx layout.Context,
	shaper *text.Shaper,
	props Props,
	tok resolvedTokens,
	triggerRect image.Rectangle,
	frame image.Point,
) {
	if attachment.Record(gtx, func(gtx layout.Context, room image.Rectangle) {
		drawSurface(gtx, shaper, props, tok, triggerRect, room, true)
	}) {
		return
	}
	area, bounded := availableRoom(gtx, props, frame)
	drawSurface(gtx, shaper, props, tok, triggerRect, area, bounded)
}

// area is the available room, and bounded says whether area is a bound at all.
//
// Everything it draws is recorded and handed to op.Defer, so the annotation
// paints above every sibling the window lays out after the trigger's slot. A
// trigger clipped out of view is no longer hit-tested, so the hover ends there
// and takes the annotation with it.
func drawSurface(
	gtx layout.Context,
	shaper *text.Shaper,
	props Props,
	tok resolvedTokens,
	triggerRect image.Rectangle,
	area image.Rectangle,
	bounded bool,
) {
	floating := op.Record(gtx.Ops)

	r := gtx.Dp(unit.Dp(tok.radius.Sm))
	padH := gtx.Dp(unit.Dp(tok.spacing.S2))
	padV := gtx.Dp(unit.Dp(tok.spacing.S1))
	gap := gtx.Dp(unit.Dp(tok.spacing.S1))

	textMax := image.Pt(gtx.Dp(MaxTextWidth), unbounded)
	if bounded {
		textMax.X = max(min(textMax.X, area.Dx()-2*padH-2*gap), 0)
	}
	textGtx := typeset.WithFill(gtx, tok.platform.WindowBackground)
	textGtx.Constraints = layout.Constraints{Max: textMax}
	fg := vgcolor.Flatten(tok.platform.Label, tok.platform.WindowBackground)
	mText := op.Record(gtx.Ops)
	textDims := typeset.Text(textGtx, shaper, props.Text, tok.style, fg, 0)
	textCall := mText.Stop()

	surfW := textDims.Size.X + 2*padH
	surfH := textDims.Size.Y + 2*padV
	minW := gtx.Dp(unit.Dp(24))
	minH := gtx.Dp(unit.Dp(16))
	if surfW < minW {
		surfW = minW
	}
	if surfH < minH {
		surfH = minH
	}

	// Above or below a trigger near a side of the room, a surface centred on
	// that trigger is shifted inward until it is inside, as the platform does
	// with an annotation against a word near a margin. It keeps the step from
	// the room's side that it keeps from its own trigger, since a surface laid
	// flush against the edge reads as a thing cut off by it.
	size := image.Pt(surfW, surfH)
	side := attachment.TakeSide(triggerRect, size, props.Placement, gap, area)
	placed := attachment.Beside(triggerRect, size, side, gap)
	if bounded && side.Vertical() {
		placed = attachment.ShiftInward(placed, side, area, gap)
	}
	pos := placed.Min

	surfOff := op.Offset(pos).Push(gtx.Ops)
	// The edge and the shadow are outside the bounds and go first. The rim
	// is on the bounds' first pixels inwards, white over the fill, so each
	// rim pixel is flattened onto the fill and painted opaque.
	//
	// The tooltip is drawn inside the window, so the window cuts its edge
	// and its shadow: nothing of them is painted past the available room.
	// With no room reported, area is wide enough that it cuts nothing.
	edgeSt := clip.Rect(area.Sub(pos)).Push(gtx.Ops)
	drawEdgeAndShadow(gtx, size, r, tok.platform, surface.Or(props.Surface, tok.platform.WindowBackground))
	edgeSt.Pop()
	fill := tok.platform.WindowBackground
	edgePx := max(gtx.Dp(1), 1)
	inset := 0
	for _, rim := range tok.platform.HelpTagEdge.Rim {
		if rim.A == 0 {
			break
		}
		paint.FillShape(gtx.Ops, vgcolor.Flatten(rim, fill), roundedInset(size, r, inset).Op(gtx.Ops))
		inset += edgePx
	}
	paint.FillShape(gtx.Ops, fill, roundedInset(size, r, inset).Op(gtx.Ops))
	textOff := op.Offset(image.Pt(padH, padV)).Push(gtx.Ops)
	textCall.Add(gtx.Ops)
	textOff.Pop()
	surfOff.Pop()

	op.Defer(gtx.Ops, floating.Stop())
}

func roundedInset(size image.Point, r, inset int) clip.RRect {
	ri := max(r-inset, 0)
	return clip.RRect{
		Rect: image.Rectangle{Max: size}.Inset(inset),
		SE:   ri, SW: ri, NE: ri, NW: ri,
	}
}
