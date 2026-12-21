package button

import (
	"image"
	"image/color"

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
	"github.com/vibrantgio/components/internal/controlface"
)

// MEASURED at 1x, the back/forward pair in finder-window-light.png and
// finder-window-untinted-dark.png: the control runs y 8–43, 36 px tall, and its
// seam runs y 16–35 in both appearances, twenty rows, eight clear at each end.
// The pixel itself is one column wide, #f2f2f2 over the light control's #ffffff
// and #3a3a3a over the dark one's #262626.
const SegmentSeamClearDp unit.Dp = 8

// MEASURED, textedit-find-empty-{light,dark}.png and
// textedit-find-match-{light,dark}.png: the previous and next control spans x
// 421-453 at y 38-57, two segments of 16 with the seam at x=437. Each chevron
// covers 6 by 10, x 426-431 and y 43-52: 5 clear columns at each side and 5
// clear rows above it inside its segment. Its darkest pixel is #292929-#373737
// light. The set's chevron does not fill its square. In a 14 dp square it
// covers 6 by 10 and its darkest pixel is #2e2e2e light. The seam runs y 42-53,
// four rows clear of each end, in #d5d5d5 light and #474c51 dark: the separator
// flattened over the fill to the byte.
const (
	findBarSegmentDp   unit.Dp = 16
	findBarMarkDp      unit.Dp = 14
	findBarSeamClearDp unit.Dp = 4
)

// One column in both stored Finder captures, which is the width every seam in
// this library is drawn at.
const segmentSeamDp unit.Dp = 1

// Room enough that no single-line title this library draws is broken or elided
// by it, so the measured width is the title's own.
const segmentTitleRoom = 1 << 20

type BorderedSegment struct {
	// A nil Icon draws an empty segment. It is not reached while Title carries
	// a word: a segment carries one or the other.
	Icon func(gtx layout.Context, sizePx int, col color.NRGBA)

	// NOT MEASURED: not one control in the five stored toolbar bands carries a
	// word (controls.md, "What a toolbar control's symbol measures"), so no
	// capture says what a worded segment insets its word by. A worded segment
	// is drawn at its title plus the clearance the symbol path spends at either
	// side ([control.ChromeMarkSideDp]), which is the nearest measured number
	// this control holds.
	Title string

	// Hovered and Pressed tint this segment and not the control, which is what
	// the platform draws: the pointer is on one segment at a time. Focused is
	// read off the whole control, since the ring the platform draws is the
	// control's.
	State RenderState

	// Target, if non-nil, is where the caller's widget.Clickable, the segment's
	// semantics and its cursor go. It is laid out after the face is painted, so
	// it takes the pointer; nothing it draws is expected to show. The cursor
	// belongs to it because a cursor is set for the clip area in force, and the
	// area that ends at the segment's own edges is the caller's clickable.
	Target layout.Widget
}

// MEASURED at 1x, Finder's back/forward pair: x 326–398 in
// finder-window-untinted-dark.png, where the control's rim reads at both ends
// and the seam at x=362: two segments of 36 px with one column between them, at
// the toolbar control's own 36 px height. The light window draws the same pair
// at the same columns.
//
// EVERY SEGMENT OF ONE CONTROL IS THE SAME WIDTH. MEASURED,
// finder-window-untinted-dark.png: the four-segment view control spans x
// 796–943, 148 px over four segments, 37 each; Mail's three-segment groups
// divide to the same 37.3. So a caller asking for a wider control through
// gtx.Constraints.Min.X gets that width divided evenly rather than a ragged
// row.
//
// The seam is a MEASURED value of the toolbar and not the Language's separator
// flattened: the two Finder captures read #f2f2f2 light over the control's
// #ffffff and #3a3a3a dark over its #262626, and the separator over those fills
// gives #e6e6e6 and #3b3b3b, twelve of 255 short in the light appearance and
// one over in the dark.
//
// The first segment's [RenderState.Variant] says which variant the control is.
// The shadow falls outside the box this reports, so callers in a band wrap this
// in [BorderedShadow]; a form control casts none.
func BorderedSegments(gtx layout.Context, shaper *text.Shaper, p tokens.PlatformColors, rad tokens.RadiusScale, titleStyle tokens.TextStyle, d tokens.Density, segs []BorderedSegment) layout.Dimensions {
	if len(segs) == 0 {
		return layout.Dimensions{}
	}
	// Every segment of one control stands in one setting, so the first
	// segment's answer is the control's.
	variant := segs[0].State.Variant
	h := min(gtx.Dp(unit.Dp(variant.Height(d))), gtx.Constraints.Max.Y)
	mark, markTop := gtx.Dp(control.ChromeMarkDp), 0
	switch variant {
	case Chrome:
		markTop = (h - mark) / 2
	case FindBar:
		mark = gtx.Dp(findBarMarkDp)
		markTop = (h - mark) / 2
	default:
		mark, markTop = control.FormMarkBox(gtx, h)
	}
	side := gtx.Dp(control.ChromeMarkSideDp)
	rule := max(gtx.Dp(segmentSeamDp), 1)

	// The widest segment sets the width of every segment, so nothing can be
	// placed until all of them have been measured.
	fills := make([]color.NRGBA, len(segs))
	titles := make([]op.CallOp, len(segs))
	titleSize := make([]image.Point, len(segs))
	segW := mark + 2*side
	if variant == FindBar {
		segW = gtx.Dp(findBarSegmentDp)
	}
	rest := variantRestingFill(p, variant)
	for i, s := range segs {
		fills[i] = rest
		if !s.State.Disabled {
			if st := controlState(s.State); st == tokens.StateHover || st == tokens.StatePressed {
				fills[i] = segmentFill(p, variant, st)
			}
		}
		if s.Title == "" {
			continue
		}
		fg := variantForeground(p, variant, fills[i])
		if s.State.Disabled {
			fg = vgcolor.Flatten(p.DisabledControlText, fills[i])
		}
		titleFill := fills[i]
		if s.State.Checked && variant != FindBar {
			titleFill = vgcolor.Flatten(p.ToolbarCheckedOverlay, fills[i])
		}
		titles[i], titleSize[i] = shapeSegmentTitle(typeset.WithFill(gtx, titleFill), shaper, titleStyle, s.Title, fg)
		if w := titleSize[i].X + 2*side; w > segW {
			segW = w
		}
	}

	total := len(segs)*segW + (len(segs)-1)*rule
	if total < gtx.Constraints.Min.X {
		total = gtx.Constraints.Min.X
	}
	if total > gtx.Constraints.Max.X {
		total = gtx.Constraints.Max.X
	}
	size := image.Pt(total, h)
	box := image.Rectangle{Max: size}

	// The segments are divisions of one box and not boxes of their own, which
	// is why the rim runs round the pair and not round each half, and why only
	// the control's outer corners are rounded.
	focused := false
	for _, s := range segs {
		focused = focused || (s.State.Focused && !s.State.Disabled)
	}
	faceState := controlface.State{
		Focused: focused,
		// Every segment of one control stands on one band, so the first
		// segment's answer is the control's.
		StandsOn: segs[0].State.Surface,
	}
	var outer clip.RRect
	if variant == Chrome {
		outer = controlface.Capsule(gtx, box, p, rest, faceState)
	} else {
		outer = controlface.PushButton(gtx, box, variant.corner(gtx, rad), p, rest, faceState)
	}

	// The segments divide what the control ended up at, so a control asked for
	// a width its natural segments do not add up to spreads the difference
	// rather than leaving it at one end.
	inner := total - (len(segs)-1)*rule
	edgeAt := func(i int) int { return i*inner/len(segs) + i*rule }

	clear := min(gtx.Dp(SegmentSeamClearDp), h/2)
	seam := p.ToolbarControlSeam
	if variant == FindBar {
		clear = gtx.Dp(findBarSeamClearDp)
		seam = vgcolor.Flatten(p.Separator, rest)
	}
	for i, s := range segs {
		x, xEnd := edgeAt(i), edgeAt(i)+inner*(i+1)/len(segs)-inner*i/len(segs)
		seg := image.Rect(x, 0, xEnd, h)
		fill := fills[i]
		if fill != rest {
			// Clipped to the capsule, so a tint on an end segment follows the
			// corner rather than squaring it off.
			area := outer.Push(gtx.Ops)
			paint.FillShape(gtx.Ops, fill, clip.Rect(seg).Op())
			area.Pop()
		}
		if s.State.Checked && variant != FindBar {
			// The patch is inset inside the SEGMENT and cornered at half its
			// height: the 32 by 26 measured inside Finder's 37 by 36 view
			// segment. It is clipped to the capsule so it follows the corner,
			// as the tint does.
			area := outer.Push(gtx.Ops)
			controlface.CheckedPatch(gtx, seg, p, fill)
			area.Pop()
		}
		if i > 0 {
			line := image.Rect(x-rule, clear, x, h-clear)
			paint.FillShape(gtx.Ops, seam, clip.Rect(line).Op())
		}
		switch {
		case s.Title != "":
			area := outer.Push(gtx.Ops)
			off := op.Offset(image.Pt(
				x+(seg.Dx()-titleSize[i].X)/2,
				(h-titleSize[i].Y)/2,
			)).Push(gtx.Ops)
			titles[i].Add(gtx.Ops)
			off.Pop()
			area.Pop()
		case s.Icon != nil && mark > 0:
			fg := variantForeground(p, variant, fill)
			if s.State.Disabled {
				fg = vgcolor.Flatten(p.DisabledControlText, fill)
			}
			area := outer.Push(gtx.Ops)
			off := op.Offset(image.Pt(x+(seg.Dx()-mark)/2, markTop)).Push(gtx.Ops)
			s.Icon(gtx, mark, fg)
			off.Pop()
			area.Pop()
		}
		if s.Target != nil {
			off := op.Offset(seg.Min).Push(gtx.Ops)
			tgtx := gtx
			tgtx.Constraints = layout.Exact(seg.Size())
			s.Target(tgtx)
			off.Pop()
		}
	}
	return layout.Dimensions{Size: size}
}

// gtx carries the fill the title stands on.
func shapeSegmentTitle(gtx layout.Context, shaper *text.Shaper, style tokens.TextStyle, title string, fg color.NRGBA) (op.CallOp, image.Point) {
	lg := gtx
	lg.Constraints.Min = image.Point{}
	lg.Constraints.Max.X = segmentTitleRoom

	m := op.Record(gtx.Ops)
	dims := typeset.Text(lg, shaper, title, style, fg, 1)
	return m.Stop(), dims.Size
}

// The form variant's segmented control lays the hover overlay over the push
// button's fill: the reference measures no hover on the push button only, and
// holds no segmented control under the pointer.
func segmentFill(p tokens.PlatformColors, v Variant, st tokens.State) color.NRGBA {
	if v == Form && st == tokens.StateHover {
		return vgcolor.Flatten(p.HoverOverlay, p.PushButtonFill)
	}
	return variantFill(p, v, st)
}
