package list

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/vibrantgio/components/internal/focus"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// w is the list's own layout, [LayoutSelectable] or
// [LayoutSelectableScrollbar] over state, so the box that the ring is drawn
// around is the list's viewport.
//
// A list in the content or at the front of a dialog is wrapped in FocusRing. A
// list where the platform shows focus another way is not: a chrome rail shows
// it in the pill's colour and a menu in the held row, so neither is wrapped.
// The layout entry points do not draw the ring themselves, because a ring
// around a rail or a menu would show a focus that the platform does not draw
// there.
//
// The ring is drawn outside the dimensions that FocusRing reports, so the
// caller's frame keeps [RingWidth] clear on every side of the list.
//
// standsOn is the opaque fill that the list stands on, which is the fill under
// every pixel of the ring.
//
// No sink of its own is published: a ring that a control inside a row draws
// must stay inside the list's viewport, and collecting it here would draw it
// past the viewport's edge.
func FocusRing(
	gtx layout.Context,
	state *State,
	p tokens.PlatformColors,
	standsOn color.NRGBA,
	w layout.Widget,
) layout.Dimensions {
	dims := w(gtx)
	if !gtx.Focused(state.Focus()) {
		return dims
	}
	ring := focus.RingColor(p, standsOn)
	// The band is stroked centred on its outline, so an outline half the
	// band's width past the box puts the band's inner edge on the box's outer
	// edge. The half is rounded up, so at an odd band width the half pixel
	// left over is left clear outside the box and not drawn over a row.
	focus.Ring(gtx, focus.Footprint(gtx, image.Rectangle{Max: dims.Size}), 0, ring, ring)
	return dims
}

// The part of the ring over a group's hairline, so the hairline is under the
// ring and the rest of [RingWidth] lies past it. DERIVED from the field's ring
// and the checkbox's, which the platform draws over the control's own edge:
// the checkbox's placement, 1 dp over and 3 dp past, is the one a 1 dp edge
// takes.
const GroupRingOver = unit.Dp(1)

// w lays out the group, whose box is the group's hairline, cornered at radius.
// standsOn is the opaque fill the group stands on. The hairline is the
// platform's separator flattened onto that fill, so the part of the ring over
// the hairline is the keyboard focus indicator at its coverage over that line.
func FocusRingRadius(
	gtx layout.Context,
	state *State,
	p tokens.PlatformColors,
	standsOn color.NRGBA,
	radius unit.Dp,
	w layout.Widget,
) layout.Dimensions {
	dims := w(gtx)
	if !gtx.Focused(state.Focus()) {
		return dims
	}
	hairline := vgcolor.Flatten(p.Separator, standsOn)
	focus.RingOver(gtx, GroupRingOver, image.Rectangle{Max: dims.Size}, gtx.Dp(radius),
		focus.RingColor(p, standsOn), focus.RingColor(p, hairline))
	return dims
}

// The platform's measured 4 dp. A caller's frame keeps this much clear around
// the list on every side.
const RingWidth = focus.Width
