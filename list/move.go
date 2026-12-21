package list

import "gioui.org/layout"

// layout.List.ScrollBy divides the estimated content length by the number of
// rows, so over rows of very different heights "one page" resolves to the
// average row. Pixels are exact where that average is not, so the movement
// below is in pixels and leaves rows to [State.Reveal].

// The next layout clamps a leading offset that would show empty space past the
// end back to the exact trailing edge, so an unreachable offset is how a
// caller says "as far as this goes" without knowing the content's height.
const endOffset = 1 << 30

// Every entry point calls it before laying out.
func (s *State) record(gtx layout.Context, n int) {
	s.viewport = s.l.Axis.Convert(gtx.Constraints.Max).X
	s.keepPlace(gtx, n)
}

// In pixels, for the most recent layout, and zero before the first layout.
func (s *State) Viewport() int { return s.viewport }

// It is a snapshot: writing to the returned value moves nothing.
func (s *State) Position() layout.Position { return s.l.Position }

// Positive dy moves toward the end, negative toward the start. The move takes
// effect on the next layout, which also bounds it at the first row's leading
// edge and the last row's trailing edge, so a caller may ask for more than
// there is.
func (s *State) ScrollPixels(dy int) {
	if dy == 0 {
		return
	}
	s.l.Position.Offset += dy
	// Without this the list ignores Offset while it is pinned at the end, and
	// a caller cannot page back up from the last screen.
	s.l.Position.BeforeEnd = true
}

func (s *State) ScrollToStart() { s.l.ScrollTo(0) }

// A negative i means the start. [State.Reveal] moves the short way and leaves
// a row that is already visible alone, which is what a selection wants.
// ScrollTo puts the row at the top whether it was on screen or not, which is
// what following a table of contents wants.
//
// The move takes effect on the next layout, which also bounds it: an i past
// the last row lands on the content's end. The selection is untouched.
func (s *State) ScrollTo(i int) {
	if i < 0 {
		i = 0
	}
	s.l.ScrollTo(i)
}

// n is the caller's item count, the same number the next layout is given.
//
// It is not layout.List.ScrollToEnd, which pins the list to the end for as
// long as it is set. This moves the viewport once, and the reader can page
// back.
func (s *State) ScrollToEnd(n int) {
	if n <= 0 {
		s.ScrollToStart()
		return
	}
	s.l.Position.First = n - 1
	s.l.Position.Offset = endOffset
	s.l.Position.BeforeEnd = true
}
