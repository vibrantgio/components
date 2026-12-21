// Package controlface is internal because it is a seam and not a component: a
// caller uses components/picker or components/button.
package controlface

import (
	"image"
	"image/color"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"

	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
)

// One hair at every density. It is a width rather than a token because no scale
// in the system carries line weights.
const edgeDp = unit.Dp(1)

// MEASURED, finder-window-light.png: the Finder toolbar's view pop-up draws
// the pair 8 px wide and 11 px tall (x 726-733, upper y 21-25, lower y 27-31)
// in a control 36 px tall, which is the same eight by eleven the Save panel's
// pop-up draws in one 24 px tall. The mark does not scale with the control it
// stands in, so this trigger draws no ratio of its own. The single chevron
// beside it in that capture (x 792-799, y 24-28) is the group control's, a
// PULL-DOWN — a menu of actions rather than a choice — and this component has
// no pull-down: a picker is single-choice by contract, so both of its
// triggers are drawn in the pop-up's pair.

// The zero value is a resting control.
type State struct {
	Hovered bool
	Pressed bool
	Focused bool

	// A focused control's ring lies half past its own box, so the half out
	// there has to be flattened onto what is actually there. Alpha zero is no
	// answer, and the ring takes the control's own fill on both halves.
	StandsOn color.NRGBA

	// The state of a control that records a yes, such as a toolbar toggle. It
	// is not an interaction: it outlives the pointer, and the control draws it
	// as the platform draws the chosen segment of a segmented control.
	Checked bool
}

// Press wins over hover, because a pressed control is under the pointer by
// definition and the deeper walk is the one that has something to say.
func (s State) state() tokens.State {
	switch {
	case s.Pressed:
		return tokens.StatePressed
	case s.Hovered:
		return tokens.StateHover
	}
	return tokens.StateNormal
}

// The control is a figure on its band and not part of it. MEASURED,
// finder-window-untinted-dark.png, a frontmost window: every bordered control
// in its toolbar reads #262626 against a band of #1e1e1e, eight levels
// lighter than what it stands on, and finder-window.png's view pop-up agrees
// in direction with #242d32 on a #232a2e band. The light value is that same
// control's #ffffff in finder-window-light.png, where the band beneath it is
// the content's own white and the control is told from it by its shadow; on
// the chrome material this library paints it stands eight levels lighter,
// which is the dark appearance's step to the level.
//
// The fill does not depend on what the control stands on, which is why this
// takes no surface: the platform gives its toolbar control a fill of its own.
//
// The light hover value equals the capture's value to the byte:
// control-hover-light.png holds the #f2f2f2 that the hover overlay makes over
// #ffffff.
func Fill(p tokens.PlatformColors, state tokens.State) color.NRGBA {
	switch state {
	case tokens.StatePressed:
		return vgcolor.Flatten(p.PressOverlay, p.ToolbarControlFill)
	case tokens.StateHover:
		return vgcolor.Flatten(p.HoverOverlay, p.ToolbarControlFill)
	}
	return p.ToolbarControlFill
}

// MEASURED, save-panel-untinted-{light,dark}.png: the sheet's "Cancel" is
// filled #ececec light and #2f2f2f dark, which is
// [tokens.PlatformColors.PushButtonFill]. It is a step off the sheet in both
// appearances, which is what lets a body control stand without the band's
// drop shadow under it and without a rim the platform draws around neither.
//
// MEASURED, save-panel-cancel-{rest,hover}-{light,dark}.png: "Cancel" under
// the pointer and at rest differ in 0 pixels in both appearances, so the
// platform lays no hover overlay on the push button. Held, the same button
// reads #d5d5d5 light and #434343 dark, which is the press overlay over this
// fill (save-panel-cancel-pressed-light.png and
// save-panel-cancel-pressed-untinted-dark.png).
func FormFill(p tokens.PlatformColors, state tokens.State) color.NRGBA {
	if state == tokens.StatePressed {
		return vgcolor.Flatten(p.PressOverlay, p.PushButtonFill)
	}
	return p.PushButtonFill
}

// MEASURED, save-dialog-{light,dark}.png: the "File Format:" pop-up's mark
// reads 36 light and (224,225,226) dark on fills of #ececec and #333a3f, which
// is ControlText's 216 of 255 flattened onto each to the byte.
func FormForeground(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	return vgcolor.Flatten(p.ControlText, beneath)
}

// It is no colour in the light appearance, where the platform draws no rim.
func Rim(p tokens.PlatformColors) color.NRGBA {
	return control.ToolbarControlRim(p)
}

// The toolbar label is opaque, so beneath does not change it. beneath is in the
// signature that [Mark] and every other face colour here shares, for the day a
// coverage is measured.
func Label(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	return p.ToolbarLabel
}

// A chrome control's mark is in the colour its text is in: one control, one
// foreground, and one name for everything a toolbar shows.
//
// MEASURED, finder-window-light.png: the group pull-down's grid symbol
// (x 769-786, y 17-34) plateaus at #4d4d4d over 24 pixels and the search
// capsule's magnifier (x 965-980, y 18-34) over 15 — the same plateau the
// band's title holds, so it is the drawn colour and not the partial coverage
// a thin stroke reaches. finder-window-untinted-dark.png reads #e9e9e9 for the
// same symbols. A FORM control is a different reading: the Save panel's pop-up
// draws its mark at ControlText exactly (36 light and (224,225,226) dark on
// fills of #ececec and #333a3f), which is why components/picker's form trigger
// keeps that name and this one answers for the toolbar.
func Mark(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	return p.ToolbarLabel
}

// Only the horizontal axis is pinned, because the vertical one is already
// settled by whatever row the shape stands in.
//
// The seam exists because a shape alone can be placed by its container and
// one handed on to a container that centres whatever it is given cannot: the
// reserved cap and the drawn shape then part company by half the slack, and
// the only place both widths are known is inside the layout.Widget. A pin
// says it there, once.
//
// It costs the container the drawn rect, which is the whole box as far as it
// can tell, so say it only where nothing upstream needs that rect. A
// container that aligns what it is given needs no pin at all, and a pinned
// shape would leave it aiming at a box nothing was drawn in.
type Pin uint8

const (
	// The zero value reports only the shape drawn, so a row of them is laid out
	// at their own scale and the box around them is the container's business.
	PinNone Pin = iota

	// The shape is drawn at the leading edge of the offered box.
	PinLeading

	// The shape is drawn at the trailing edge of the offered box.
	PinTrailing
)

// It reports the offered box, the horizontal half of gtx.Constraints.Max,
// rather than w's own size, which is what lets a caller upstream find the
// pinned edge where it asked for it.
//
// The whole of w is offset, so the pointer area registered over it travels
// with the shape it belongs to.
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

func Draw(
	gtx layout.Context,
	shaper *text.Shaper,
	title string,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	titleStyle tokens.TextStyle,
	d tokens.Density,
	s State,
) layout.Dimensions {
	// The control carries an opaque fill of its own in every state, so every
	// coverage it draws over that fill is flattened onto it and nothing it
	// draws depends on the band beneath.
	fill := Fill(p, s.state())
	titleForeground := Label(p, fill)
	markForeground := Mark(p, fill)

	lead := gtx.Dp(control.PopupLeadDp)
	trail := gtx.Dp(control.PopupMarkTrailDp)
	minH := gtx.Dp(unit.Dp(d.ToolbarControlHeight))
	gap := gtx.Dp(unit.Dp(sp.S3))
	mark := gtx.Dp(control.MarkWDp)

	// The line box is capped to the control's height, as the form trigger's
	// is: a pop-up is not sized by the text it carries, and a Compact control
	// is shorter than the line box its role declares.
	titleGtx := typeset.WithFill(gtx, fill)
	titleGtx.Constraints.Min = image.Point{}
	titleGtx.Constraints.Max.Y = minH
	if maxTitleW := gtx.Constraints.Max.X - lead - gap - mark - trail; maxTitleW > 0 {
		titleGtx.Constraints.Max.X = maxTitleW
	}
	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(titleGtx, shaper, title, titleStyle, titleForeground, 1)
	titleCall := mTitle.Stop()

	// Sized to content across, not to the width it was given: the control
	// names a choice, and one that stretched would be a banner. Down, it is
	// the density's TOOLBAR control height and nothing else. That is a
	// different number from the form trigger's control height —
	// tokens.Density.ToolbarControlHeight's 36 against ControlHeight's 24 —
	// because the platform draws it as a different control: every bordered
	// control in the stored Finder toolbars measures 36 where the same
	// window's dialog pop-up measures 24. The two variants are one component
	// drawn in two places, and the place settles the height.
	w := lead + titleDims.Size.X + gap + mark + trail
	w = min(w, gtx.Constraints.Max.X)
	h := min(minH, gtx.Constraints.Max.Y)
	size := image.Pt(w, h)
	box := image.Rectangle{Max: size}

	// MEASURED, finder-window.png: the view pop-up is a capsule too, 36 px
	// tall, its edge 12 columns in on its first row against a capsule's 13.8.
	outer := Capsule(gtx, box, p, fill, s)

	// The title is clipped to the control's shape so a line box taller than the
	// control is cut by the control rather than drawn past it.
	area := outer.Push(gtx.Ops)
	lo := op.Offset(image.Pt(lead, (h-titleDims.Size.Y)/2)).Push(gtx.Ops)
	titleCall.Add(gtx.Ops)
	lo.Pop()
	area.Pop()

	control.DrawMark(gtx, image.Rect(w-trail-mark, 0, w-trail, h), markForeground)

	pointershape.OverSize(gtx.Ops, size, pointer.CursorPointer)
	return layout.Dimensions{Size: size}
}

// It reports the rounded shape it drew, which a caller pushes to clip whatever
// stands inside that box.
//
// MEASURED, finder-window-untinted-light.png: the toolbar's group pull-down
// spans y 34-69 and its sub-pixel left edge reaches its extreme over rows
// 50-53, the control's own middle, which is a capsule; circular fits to that
// edge run 17.4 to 19.1 about the half-height's 18. So the corner is half the
// control's own height and the caller names no radius.
//
// The shadow the control casts on its band is NOT drawn here: it falls
// outside the box and so outside the clip a widget.Clickable puts around
// whatever it wraps. [Cast] draws it, in the band's own pass.
func Capsule(gtx layout.Context, box image.Rectangle, p tokens.PlatformColors, fill color.NRGBA, s State) clip.RRect {
	return face(gtx, box, box.Dy()/2, Rim(p), p, fill, s)
}

// The find button is drawn through it: its edge is a value of its own in both
// schemes. An alpha-zero edge draws no edge at all.
func EdgedCapsule(gtx layout.Context, box image.Rectangle, p tokens.PlatformColors, fill, edge color.NRGBA, width unit.Dp, s State) clip.RRect {
	return edgedFace(gtx, box, box.Dy()/2, edge, width, p, fill, s)
}

// It reports the rounded shape it drew, as [Capsule] does.
//
// MEASURED, save-dialog-{light,dark}.png: the sheet's "Cancel" fits r = 6.11
// light and 6.17 dark, which is [tokens.RadiusScale.Md], and the radius is
// the caller's because that scale is the theme's. The same captures give the
// rim: the push button and both pop-ups meet the sheet in one step with no
// edge column, the "Tags:" text field being the one control on that sheet
// that draws an edge at all.
//
// A form control casts no drop shadow: the shadow was measured on a band and
// belongs to the chrome variant.
func PushButton(gtx layout.Context, box image.Rectangle, radius int, p tokens.PlatformColors, fill color.NRGBA, s State) clip.RRect {
	return face(gtx, box, radius, color.NRGBA{}, p, fill, s)
}

// An alpha-zero rim is no edge at all.
//
// The control keeps its own rim whatever the keyboard is doing: focus is the
// ring laid on the outline and not a second answer to what the edge is.
func face(gtx layout.Context, box image.Rectangle, radius int, rim color.NRGBA, p tokens.PlatformColors, fill color.NRGBA, s State) clip.RRect {
	return edgedFace(gtx, box, radius, rim, edgeDp, p, fill, s)
}

func edgedFace(gtx layout.Context, box image.Rectangle, radius int, rim color.NRGBA, width unit.Dp, p tokens.PlatformColors, fill color.NRGBA, s State) clip.RRect {
	band := max(gtx.Dp(width), 1)
	if rim.A == 0 {
		band = 0
	}

	// The fill as the control's whole shape, and the edge as a band laid ON
	// that shape rather than as a shape beneath it: the band is a stroke of
	// twice the edge's width centred on the shape's outline and clipped to
	// that shape, which puts every pixel of it inside the box this control
	// reports where a stroke of the edge's own width would fall half outside.
	// Drawn that way both of the band's sides follow the corner, which four
	// rectangles could not.
	outer := clip.RRect{Rect: box, SE: radius, SW: radius, NE: radius, NW: radius}
	paint.FillShape(gtx.Ops, fill, outer.Op(gtx.Ops))
	if s.Checked {
		CheckedPatch(gtx, box, p, fill)
	}
	if band > 0 {
		edgePath := outer.Path(gtx.Ops)
		edgeArea := outer.Push(gtx.Ops)
		paint.FillShape(gtx.Ops, rim, clip.Stroke{Path: edgePath, Width: float32(2 * band)}.Op())
		edgeArea.Pop()
	}
	if s.Focused {
		standsOn := surface.Or(s.StandsOn, fill)
		focus.Ring(gtx, box, radius, focus.RingColor(p, standsOn), focus.RingColor(p, fill))
	}
	return outer
}

// MEASURED, finder-window-untinted-dark.png, the four-segment view control at
// x 796-943, y 46-81 with its list segment chosen: the patch spans x 836-867,
// y 51-76 — 32 by 26 in a segment 37 wide and a control 36 tall, so five rows
// clear above and below and two and a half columns clear at either end — and
// reads #494949 against the control's own #262626.
// finder-window-untinted-light.png draws the same 32 by 26 (x 814-845,
// y 39-64) against its #f7f7f7. The coverage between patch and fill is
// tokens.PlatformColors.ToolbarCheckedOverlay; the insets are here, being
// lengths.
//
// The corner fits the patch's own half-height: the per-row coverage of its top
// runs 8, 6, 5, 4, 3, 2, 1 columns of inset against a capsule's 9.4, 7.7, 6.5,
// 5.5, 4.7, 4.0, 3.3 at r = 13 — the spread the platform's continuous corner
// puts on a circular fit everywhere in the reference, and the same shape the
// control around it is drawn with.
//
// beneath is the fill the patch is laid over, so the coverage lands on
// whatever the control carries in its interaction state: a checked control
// still tints under the pointer.
func CheckedPatch(gtx layout.Context, box image.Rectangle, p tokens.PlatformColors, beneath color.NRGBA) {
	insetY, insetX := gtx.Dp(control.ToolbarCheckedInsetYDp), gtx.Dp(control.ToolbarCheckedInsetXDp)
	patch := image.Rect(box.Min.X+insetX, box.Min.Y+insetY, box.Max.X-insetX, box.Max.Y-insetY)
	if patch.Dx() <= 0 || patch.Dy() <= 0 {
		return
	}
	radius := patch.Dy() / 2
	paint.FillShape(gtx.Ops, vgcolor.Flatten(p.ToolbarCheckedOverlay, beneath), clip.RRect{
		Rect: patch, SE: radius, SW: radius, NE: radius, NW: radius,
	}.Op(gtx.Ops))
}

func Shadow(p tokens.PlatformColors) tokens.DropShadow {
	return control.ToolbarShadowOf(p)
}

// The shadow is handed to [op.Defer], which is what makes a band's shadows
// one pass: every one of them is painted after every column of the window has
// laid out, so a control's shadow is not covered over one column and left
// standing over another — the defect a chrome row's control shows against a
// note column that paints its own fill, where the same control's neighbour
// over a chrome column keeps its whole ramp. Defer resets the clip stack and
// restores the transform, so the reach past the band is cut by the window and
// never by the column the control happens to stand in.
//
// The control's own ops stay where they are, which is what keeps the band
// ahead of the columns in the reading order. Only the shadow moves, and it is
// drawn with the control's box cut out of it, so painting it after the control
// lands what painting it under the control landed.
//
// WHILE THE CONTROL IS FOCUSED the cut is the focus ring's footprint instead —
// the control's box grown by [focus.OutsidePx], which is the half of the band
// that lies past the box. The ring is drawn inside this call and the shadow
// after it, so without the larger cut the ramp runs over the band: the find
// recess measured up to 11 of 255 of shadow lying on its own ring. The state
// the control is drawn in is what says which cut answers, and it is the state
// this call already receives.
//
// The radius is half the reported height: every bordered control in a stored
// toolbar band is a capsule. The reach and the offset are the appearance's
// own, which is why the whole reading is passed rather than its peak alone.
//
// shadow is [Shadow]'s reading, or a copy of it whose coverage the caller has
// faded with the control it belongs to.
func Cast(gtx layout.Context, shadow tokens.DropShadow, focused bool, w layout.Widget) layout.Dimensions {
	// This is also the call outside the control's Clickable, so it is where
	// the focus band w drew is painted: the band straddles the control's own
	// box and a Clickable clips what it wraps to that box.
	dims := focus.Around(gtx, w)
	box := image.Rectangle{Max: dims.Size}
	radius := dims.Size.Y / 2
	cut, cutRadius := box, radius
	if focused {
		cut = focus.Footprint(gtx, box)
		cutRadius = radius + focus.OutsidePx(gtx)
	}
	macro := op.Record(gtx.Ops)
	control.DrawToolbarShadowAround(gtx, box, radius, cut, cutRadius, shadow)
	op.Defer(gtx.Ops, macro.Stop())
	return dims
}
