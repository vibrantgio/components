package list

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/vibrantgio/components/scrollbar"
)

// Allocate one State for each list and reuse it on every frame.
//
// For reorderable rows that hold interactive Gio components, pair the list
// with keyed.Defer from components/keyed to keep per-row state stable across
// reorders.
type State struct {
	l layout.List
	// A scrollbar.State and not a widget.Scrollbar, so &sb can be passed to
	// scrollbar.Style.Layout while ScrollDistance remains reachable through
	// promotion.
	sb scrollbar.State

	// One tag for the whole list, never one per row: a row that virtualisation
	// skipped has no tag, so per-row tags can only ever reach what is on
	// screen.
	focus focusTag
	// Both are stored offset by one, so the zero State means "nothing
	// selected, nothing pending".
	selPlusOne    int
	scrollPlusOne int

	// In pixels, for the most recent layout. It is recorded so that a caller
	// can move the list by a viewport without a layout.Context of its own.
	viewport int

	// The bar reads its thumb's length and offset from these heights when
	// heightOfRow is nil.
	heights rowHeights
	// In pixels under metric m.
	heightOfRow func(m unit.Metric, i int) int

	content contentRows
	rowPx   int

	// In pixels, for the most recent scrollbar layout.
	lane int
}

// In pixels, for the most recent [LayoutScrollbar] or
// [LayoutSelectableScrollbar], and 0 when the bar took no lane. A caller that
// aligns something above the rows with them reads the lane here and does not
// compute the fit again.
func (s *State) Lane() int {
	return s.lane
}

// Heights are in pixels under metric m. heightOf must return the height rowFn
// draws row i at. After SetHeightOfRow(nil) the bar counts each row laid out
// at its recorded height and each row not yet laid out at the mean of those.
//
// It ends a content list that [State.SetContentRows] set.
func (s *State) SetHeightOfRow(heightOf func(m unit.Metric, i int) int) {
	s.content = contentRows{}
	s.heightOfRow = heightOf
}

// focusTag is a non-zero-size type so its address is a unique event tag for
// the list's keyboard focus target. A zero-size struct{} field could share an
// address with a neighbouring field, which would break tag identity.
type focusTag struct{ _ byte }

// A caller passes the tag to hand the list the keyboard, or to key.Filter to
// read keys the list does not consume, such as Enter and Space: activating a
// selection is the caller's semantics and not the list's. It is stable for the
// lifetime of the State and independent of which rows are laid out.
func (s *State) Focus() event.Tag { return &s.focus }

// -1 means that nothing is selected. It is an index into the caller's item
// slice, so it stays meaningful for rows the current frame never laid out. A
// selection that the item slice no longer has is dropped, not moved, so a
// caller driving a detail pane off it never shows a row the user did not
// choose.
func (s *State) Selected() int { return s.selPlusOne - 1 }

// A negative i clears the selection. The viewport does not move: pair it with
// [State.Reveal] when the row may be offscreen.
//
// i is not bounded here: the item count is not known until layout. The next
// [LayoutSelectable] drops a selection its slice does not carry; it does not
// clamp it to the last row.
func (s *State) Select(i int) {
	if i < 0 {
		s.selPlusOne = 0
		return
	}
	s.selPlusOne = i + 1
}

// The next layout scrolls row i into view, whichever of the four entry points
// the caller uses. It does not change the selection. Keyboard traversal calls
// it for every move it makes, so callers need it only when they select
// programmatically.
func (s *State) Reveal(i int) {
	if i < 0 {
		s.scrollPlusOne = 0
		return
	}
	s.scrollPlusOne = i + 1
}

func NewState() *State {
	return &State{l: layout.List{Axis: layout.Vertical}}
}

// For golden-image tests: production code uses NewState and lets pointer
// events drive scrolling.
func NewStateAt(first int) *State {
	return &State{l: layout.List{
		Axis:     layout.Vertical,
		Position: layout.Position{First: first},
	}}
}

// rowFn must not retain gtx past its call.
func Layout[T any](
	gtx layout.Context,
	state *State,
	items []T,
	rowFn func(gtx layout.Context, item T) layout.Dimensions,
) layout.Dimensions {
	state.record(gtx, len(items))
	state.scrollIntoView(len(items))
	return state.layoutRows(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions {
		return rowFn(gtx, items[i])
	})
}

// rowFn is told whether the row it draws is the selected one; the list draws
// no selection, so the caller draws it.
//
// Keys the list does not consume, such as Enter and Space, are left for the
// caller to filter on [State.Focus].
//
// The focus target is registered beneath the rows, so per-row pointer handlers
// keep priority over it. Nothing here moves focus on its own: a caller that
// wants a pointer click to hand the list the keyboard executes
// key.FocusCmd{Tag: state.Focus()}.
func LayoutSelectable[T any](
	gtx layout.Context,
	state *State,
	items []T,
	rowFn func(gtx layout.Context, item T, selected bool) layout.Dimensions,
) layout.Dimensions {
	n := len(items)
	state.record(gtx, n)
	state.dropStaleSelection(n)
	state.processKeys(gtx, n)
	state.scrollIntoView(n)

	area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &state.focus)
	area.Pop()

	sel := state.Selected()
	return state.layoutRows(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
		return rowFn(gtx, items[i], i == sel)
	})
}

// A selection past the end is cleared, not clamped. A clamped index is a
// valid-looking row the user never chose, which a caller driving a detail pane
// off Selected() cannot tell from a real selection. Clearing also keeps the
// stale index from reappearing as an unrelated row when the slice grows back.
//
// The pending [State.Reveal] target is not dropped here: scrollIntoView clamps
// it to the last row, because moving the viewport to the nearest row still has
// a sensible answer once the named row is gone.
func (s *State) dropStaleSelection(n int) {
	if s.selPlusOne > n {
		s.selPlusOne = 0
	}
}

// Without the FocusFilter the router refuses to hold focus on the list, and
// every key.Filter below is dead.
func (s *State) processKeys(gtx layout.Context, n int) {
	tag := &s.focus
	for {
		e, ok := gtx.Event(
			key.FocusFilter{Target: tag},
			key.Filter{Focus: tag, Name: key.NameUpArrow},
			key.Filter{Focus: tag, Name: key.NameDownArrow},
			key.Filter{Focus: tag, Name: key.NameHome},
			key.Filter{Focus: tag, Name: key.NameEnd},
		)
		if !ok {
			return
		}
		ke, ok := e.(key.Event)
		if !ok || ke.State != key.Press || n == 0 {
			continue
		}
		sel := s.Selected()
		switch ke.Name {
		case key.NameUpArrow:
			switch {
			case sel < 0:
				sel = n - 1
			case sel > 0:
				sel--
			}
		case key.NameDownArrow:
			switch {
			case sel < 0:
				sel = 0
			case sel < n-1:
				sel++
			}
		case key.NameHome:
			sel = 0
		case key.NameEnd:
			sel = n - 1
		default:
			continue
		}
		s.Select(sel)
		s.Reveal(sel)
	}
}

// The window it measures against is the previous frame's. That is enough,
// because only the edge to land the target on is decided here; the layout then
// derives everything from First.
func (s *State) scrollIntoView(n int) {
	if s.scrollPlusOne == 0 || n == 0 {
		return
	}
	target := s.scrollPlusOne - 1
	s.scrollPlusOne = 0
	if target >= n {
		target = n - 1
	}
	p := s.l.Position
	// Position.Count is one more than the whole rows whenever the trailing
	// child is only partly visible, which OffsetLast < 0 shows. The window
	// test needs the whole-row count, because a target that is the clipped
	// trailing row must still scroll. The landing needs it too, because a
	// target placed Count-1 rows below the new first row would arrive clipped.
	//
	// A partly visible leading child is not subtracted. It is still a row this
	// window covers, so it must not shift the trailing edge; the case below
	// catches it by index instead (target == First && Offset > 0).
	visible := p.Count
	if p.OffsetLast < 0 {
		visible--
	}
	if visible < 1 {
		// A single row taller than the viewport: no row shows whole, and the
		// window is one row wide regardless.
		visible = 1
	}
	switch {
	case p.Count == 0, target < p.First, target == p.First && p.Offset > 0:
		// Above the window, or scrolled part-way off its leading edge — and on
		// the first frame there is no window yet. Land it at the leading edge.
		s.l.ScrollTo(target)
	case target >= p.First+visible:
		// Below the window, or the clipped row at its trailing edge: land it at
		// the trailing edge with visible-1 whole rows above it.
		first := target - visible + 1
		if first < 0 {
			first = 0
		}
		s.l.ScrollTo(first)
	}
}
