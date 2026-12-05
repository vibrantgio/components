package list

import (
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/vibrantgio/theme/tokens"
)

// contentRows is the row of a content list: one height for every row, which
// follows the text size. A zero height means the list is not a content list,
// and each row takes the height it draws.
type contentRows struct {
	// height is the row's height at the platform's text size.
	height unit.Dp
	// size is the text size the rows' text is set at.
	size tokens.TextSize
}

// px returns the row's height in pixels under m. At the platform's text size
// it is the platform's row height to the pixel.
//
// DERIVED: the row's height times [tokens.TextSize.Ratio], rounded once to
// whole pixels. No stored capture holds a content list row at another text
// size. The row keeps the proportion of its line to the space above and
// below it, as the text keeps the proportion of its roles. At the smallest
// text size the row is 32 × 10/13 ≈ 24.6 dp, at the largest 32 × 16/13 ≈
// 39.4 dp.
func (r contentRows) px(m unit.Metric) int {
	if r.size.IsPlatform() {
		return m.Dp(r.height)
	}
	return m.Dp(r.height * unit.Dp(r.size.Ratio()))
}

// SetContentRows makes the list a content list of one-line rows at the text
// size s. Every row is the content list row of d: d.ContentListRowHeight at
// the platform's text size, and that height times the text size's ratio at
// another text size. The list lays out each row at exactly that height, so all
// rows keep one height. The bar counts every row at it.
//
// Zero, the default text size, is the platform's text size. An application
// calls it before each layout, so a change of text size takes effect from one
// frame to the next. The change keeps the selected row in view. With no row
// selected, the row at the top of the viewport stays at the top.
//
// The rows draw their text at the same text size: a role from
// [tokens.DefaultTypography] through [tokens.TextStyle.AtTextSize] with s. A
// role already at another text size gets the ratio twice. What stands beside
// the text follows the text size through [State.BesideText]. The row's inset
// keeps its measured size, and the selection's fill takes the row's height.
//
// [State.SetHeightOfRow] ends the content list: each row then takes the
// height it draws.
func (s *State) SetContentRows(d tokens.Density, size tokens.TextSize) {
	s.content = contentRows{height: unit.Dp(d.ContentListRowHeight), size: size}
	s.heightOfRow = func(m unit.Metric, _ int) int { return s.content.px(m) }
}

// ContentRowHeight returns the height in pixels of each row of a content list
// under m, as [State.SetContentRows] sets it, and 0 when the list is not a
// content list.
func (s *State) ContentRowHeight(m unit.Metric) int {
	if s.content.height <= 0 {
		return 0
	}
	return s.content.px(m)
}

// BesideText returns gtx with its metric at the content list's text size,
// for what stands beside the text in a row: the completion circle, a
// trailing control, a symbol and the gap between such a mark and the text.
// A row lays these out under the returned context, and lays out its inset
// and its text under its own context. A control under it keeps its own
// measured sizes in dp, and each of them takes the text size's ratio.
//
// At the platform's text size, and in a list that is not a content list, it
// returns gtx unchanged, so every part has its measured size to the pixel.
//
// A title already scaled through [tokens.TextStyle.AtTextSize] takes the
// ratio twice under the returned context: lay it out under the row's own
// context.
//
// DERIVED: each size times [tokens.TextSize.Ratio], rounded once to whole
// pixels, as the row's height is. No stored capture holds a content list row
// at another text size. Reminders' 18 dp completion circle is 18 × 10/13 ≈
// 13.8 dp at the smallest text size, 14 px at 1x, and 18 × 16/13 ≈ 22.2 dp at
// the largest, 22 px at 1x.
func (s *State) BesideText(gtx layout.Context) layout.Context {
	if s.content.height <= 0 || s.content.size.IsPlatform() {
		return gtx
	}
	r := s.content.size.Ratio()
	gtx.Metric.PxPerDp *= r
	gtx.Metric.PxPerSp *= r
	return gtx
}

// contentRow wraps rowFn so that each row is laid out at exactly the content
// row's height h.
func contentRow(h int, rowFn layout.ListElement) layout.ListElement {
	return func(gtx layout.Context, i int) layout.Dimensions {
		gtx.Constraints.Min.Y = h
		gtx.Constraints.Max.Y = h
		d := rowFn(gtx, i)
		d.Size.Y = h
		return d
	}
}

// keepPlace keeps the reader's place when the content row's height changes
// between two layouts of n rows: the text size changed, or the metric did.
// The row at the top of the viewport stays at the top, and the offset into it
// keeps its share of the row. A selected row the viewport showed, whole or in
// part, then moves the short way into view, measured with the new height,
// because the previous frame's laid-out count no longer holds. A selected row
// out of view stays out of view. The first layout keeps nothing.
func (s *State) keepPlace(gtx layout.Context, n int) {
	if s.content.height <= 0 {
		s.rowPx = 0
		return
	}
	h := s.content.px(gtx.Metric)
	old := s.rowPx
	s.rowPx = h
	if old <= 0 || h == old || n == 0 {
		return
	}
	p := &s.l.Position
	sel := s.Selected()
	shown := sel >= 0 && sel < n && s.shows(sel, old)
	p.Offset = p.Offset * h / old
	p.BeforeEnd = true
	if !shown {
		return
	}
	pitch := h + s.l.Gap
	top := (sel-p.First)*pitch - p.Offset
	switch {
	case top < 0:
		p.First, p.Offset = sel, 0
	case top+h > s.viewport:
		// The selected row's bottom lands on the viewport's bottom.
		above := max(sel*pitch+h-s.viewport, 0)
		p.First, p.Offset = above/pitch, above%pitch
	}
}

// shows reports whether the viewport shows row i, whole or in part, when each
// row is h pixels tall.
func (s *State) shows(i, h int) bool {
	p := s.l.Position
	top := (i-p.First)*(h+s.l.Gap) - p.Offset
	return top+h > 0 && top < s.viewport
}
