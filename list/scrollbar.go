package list

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/vibrantgio/components/attachment"
	"github.com/vibrantgio/components/scrollbar"
)

type Anchor int

const (
	// The bar takes a lane of bar.Width() at the trailing edge while the rows
	// overflow, and the rows stop short of it.
	Occupy Anchor = iota
	// The bar lies over the rows' trailing edge and takes no lane.
	Overlay
)

// A style with no fade delay is a bar that stands, which is what a style is
// once [scrollbar.Style.Always] has been applied to it for the platform's
// "Show scroll bars" setting Always.
func AnchorFor(bar scrollbar.Style) Anchor {
	if bar.FadeDelay == 0 {
		return Occupy
	}
	return Overlay
}

func LayoutScrollbar[T any](
	gtx layout.Context,
	state *State,
	bar scrollbar.Style,
	anchor Anchor,
	items []T,
	rowFn func(gtx layout.Context, item T) layout.Dimensions,
) layout.Dimensions {
	state.record(gtx, len(items))
	state.scrollIntoView(len(items))
	return state.scrolled(gtx, bar, anchor, len(items), func(gtx layout.Context, i int) layout.Dimensions {
		return rowFn(gtx, items[i])
	})
}

// A list long enough to need keyboard traversal is long enough to scroll, and
// a column that can scroll and does not say so reads as truncated.
func LayoutSelectableScrollbar[T any](
	gtx layout.Context,
	state *State,
	bar scrollbar.Style,
	anchor Anchor,
	items []T,
	rowFn func(gtx layout.Context, item T, selected bool) layout.Dimensions,
) layout.Dimensions {
	n := len(items)
	state.record(gtx, n)
	state.dropStaleSelection(n)
	state.processKeys(gtx, n)
	state.scrollIntoView(n)

	// The focus target covers the whole viewport, the bar's gutter included:
	// the gutter is part of the list to a reader, and the bar's own pointer
	// areas are registered above this one either way.
	area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &state.focus)
	area.Pop()

	sel := state.Selected()
	return state.scrolled(gtx, bar, anchor, n, func(gtx layout.Context, i int) layout.Dimensions {
		return rowFn(gtx, items[i], i == sel)
	})
}

// n is the item count.
func (state *State) scrolled(
	gtx layout.Context,
	bar scrollbar.Style,
	anchor Anchor,
	n int,
	rowFn func(gtx layout.Context, i int) layout.Dimensions,
) layout.Dimensions {
	originalConstraints := gtx.Constraints
	barWidth := 0
	var listDims layout.Dimensions
	if anchor == Occupy {
		barWidth = gtx.Dp(bar.Width())
		listDims, barWidth = state.occupied(gtx, n, rowFn, barWidth)
	} else {
		listDims = state.layoutRows(gtx, n, rowFn)
	}
	state.lane = barWidth
	gtx.Constraints = originalConstraints

	// layout.Direction respects the minimum, so the minimum is pinned to the
	// laid-out list size, re-widened by the lane for Occupy, to land the bar
	// on the trailing edge even when the incoming minimum constraint was zero.
	start, end := state.span(gtx.Metric, listDims.Size.Y)
	gtx.Constraints.Min = listDims.Size
	gtx.Constraints.Min.X += barWidth
	layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return bar.Layout(gtx, &state.sb, layout.Vertical, start, end)
	})

	state.applyScrollDelta(state.sb.ScrollDistance(), n)

	listDims.Size.X += barWidth
	return listDims
}

// lane and the returned lane are in pixels. Rows laid out wider are never
// taller, so rows that fit short of the lane fit across the full width too.
//
// The first layout is recorded, with its floating surfaces collected apart, so
// a layout that is discarded leaves no paint and places no surface.
func (state *State) occupied(gtx layout.Context, n int, rowFn func(gtx layout.Context, i int) layout.Dimensions, lane int) (layout.Dimensions, int) {
	full := gtx
	gtx.Constraints.Max.X = max(gtx.Constraints.Max.X-lane, 0)
	gtx.Constraints.Min.X = max(gtx.Constraints.Min.X-lane, 0)
	var surfaces *attachment.Surfaces
	if attachment.HasSurfaces(gtx) || attachment.HasAvailableRoom(gtx) {
		gtx, surfaces = attachment.WithSurfaces(gtx)
	}
	macro := op.Record(gtx.Ops)
	dims := state.layoutRows(gtx, n, rowFn)
	call := macro.Stop()
	if start, end := state.span(gtx.Metric, dims.Size.Y); start <= 0 && end >= 1 {
		return state.layoutRows(full, n, rowFn), 0
	}
	call.Add(full.Ops)
	attachment.PlaceSurfacesAt(full, surfaces, image.Point{})
	return dims, lane
}

// visible is in pixels. The bar and the lane's fit check both read the span,
// so the two always agree.
func (state *State) span(m unit.Metric, visible int) (start, end float32) {
	var heightOf func(i int) int
	if f := state.heightOfRow; f != nil {
		heightOf = func(i int) int { return f(m, i) }
	}
	return state.heights.span(state.l.Position, state.l.Gap, visible, heightOf)
}

// delta is a fraction of the total content in [-1, 1]. The new position takes
// effect on the next layout.
func (s *State) applyScrollDelta(delta float32, elements int) {
	if delta != 0 {
		s.l.ScrollBy(delta * float32(elements))
	}
}
