package scrollarea

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"

	"github.com/vibrantgio/components/attachment"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/scrollbar"
)

// The child is measured at this width: unbounded in practice, and small enough
// that a child doing arithmetic on its constraint does not overflow. It is
// gioui.org/layout's own choice for the same job in layout.List.
const inf = 1e6

// The returned width is the child's when it fits and the viewport's when it
// does not, never more, so a caller can lay the area out among siblings
// without knowing whether this frame's content overflowed. The height is the
// child's own.
func (s Style) Layout(gtx layout.Context, state *State, w layout.Widget) layout.Dimensions {
	return s.layout(gtx, state, w, nil)
}

// The bar draws nothing while the content fits, and the area then takes no
// lane. A bar that stands ([list.AnchorFor] answers [list.Occupy]) has a lane
// of its own below the content: the area is taller than its content by the
// bar's [scrollbar.Style.Width]. A bar that fades ([list.Overlay]) takes no
// lane, and the area's height is its content's.
func (s Style) LayoutScrollbar(gtx layout.Context, state *State, bar scrollbar.Style, w layout.Widget) layout.Dimensions {
	return s.layout(gtx, state, w, &bar)
}

// bar is nil for the bare area.
func (s Style) layout(gtx layout.Context, state *State, w layout.Widget, bar *scrollbar.Style) layout.Dimensions {
	viewport := gtx.Constraints.Max.X

	// Recording the child keeps its draw commands out of the ops list
	// until the clip is in place.
	//
	// The scroll offset the child is placed at is settled only after the
	// child is measured, so where gtx has the available room or an
	// attachment.Surfaces set, the child is laid out with a Surfaces of
	// its own and its floating surfaces are placed at that offset once it
	// is known.
	cgtx := gtx
	cgtx.Constraints.Min.X = 0
	cgtx.Constraints.Max.X = inf
	var surfaces *attachment.Surfaces
	if attachment.HasSurfaces(gtx) || attachment.HasAvailableRoom(gtx) {
		cgtx, surfaces = attachment.WithSurfaces(cgtx)
	}
	macro := op.Record(gtx.Ops)
	child := w(cgtx)
	call := macro.Stop()

	// Clamp against this frame's geometry before reading the pointer, so a
	// viewport that grew or content that shrank since the last frame bounds
	// the gesture rather than the other way round.
	state.content, state.viewport = child.Size.X, viewport
	state.offset = clamp(state.offset, 0, state.MaxOffset())
	dist := s.scrolled(gtx, state)
	state.offset = clamp(state.offset+dist, 0, state.MaxOffset())

	size := image.Pt(clamp(child.Size.X, gtx.Constraints.Min.X, viewport), child.Size.Y)
	lane := 0
	if bar != nil && state.Overflows() && list.AnchorFor(*bar) == list.Occupy {
		lane = gtx.Dp(bar.Width())
	}
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	state.scroll.Add(gtx.Ops)
	off := image.Pt(-state.offset, 0)
	tr := op.Offset(off).Push(gtx.Ops)
	call.Add(gtx.Ops)
	attachment.PlaceSurfacesAt(gtx, surfaces, off)
	tr.Pop()
	area.Pop()

	if bar != nil {
		s.scrollbar(gtx, state, *bar, size, lane)
	}
	return layout.Dimensions{Size: image.Pt(size.X, size.Y+lane), Baseline: child.Baseline}
}

// The result is the pixels that this frame's pointer events ask the viewport
// to move by.
//
// The vertical range is deliberately empty. A gesture.Scroll's ranges are what
// the router uses to decide whether an event is consumed here or offered to an
// ancestor, so an empty vertical range is how this area declines the vertical
// axis and lets a wheel over it scroll the column it sits in. The horizontal
// range is bounded by what is left to scroll in each direction, so an area
// already at its trailing edge declines a further rightward gesture too.
func (s Style) scrolled(gtx layout.Context, state *State) int {
	if !state.Overflows() {
		// Nothing to scroll: register no range at all, so the area is
		// transparent to the pointer on both axes.
		return 0
	}
	return state.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Horizontal,
		pointer.ScrollRange{Min: -state.offset, Max: state.MaxOffset() - state.offset},
		pointer.ScrollRange{})
}

// content is the size of the content's viewport. With a lane, the bar is drawn
// in the lane below the viewport; with none, it is drawn over the viewport's
// bottom rows.
func (s Style) scrollbar(gtx layout.Context, state *State, bar scrollbar.Style, content image.Point, lane int) {
	start, end := state.Fractions()
	h := gtx.Dp(bar.Width())
	defer op.Offset(image.Pt(0, content.Y+lane-h)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(content.X, h))
	bar.Layout(gtx, &state.sb, layout.Horizontal, start, end)
	if d := state.sb.ScrollDistance(); d != 0 {
		state.ScrollBy(int(d * float32(state.content)))
	}
}
