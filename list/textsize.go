package list

import (
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/vibrantgio/theme/tokens"
)

// A zero height means the list is not a content list, and each row takes the
// height it draws.
type contentRows struct {
	// At the platform's text size.
	height unit.Dp
	size   tokens.TextSize
}

// DERIVED: the row's height times [tokens.TextSize.Ratio], rounded once to
// whole pixels. No stored capture holds a content list row at another text
// size. The row keeps the proportion of its line to the space above and below
// it, as the text keeps the proportion of its roles. At the smallest text size
// the row is 32 × 10/13 ≈ 24.6 dp, at the largest 32 × 16/13 ≈ 39.4 dp.
func (r contentRows) px(m unit.Metric) int {
	if r.size.IsPlatform() {
		return m.Dp(r.height)
	}
	return m.Dp(r.height * unit.Dp(r.size.Ratio()))
}

// A list in the content of one-line rows calls it with the window's density
// and the application's text size before each layout, so a change of text size
// takes effect from one frame to the next. Zero, the default text size, is the
// platform's text size.
//
// The rows draw their text at the same text size: a role from
// [tokens.DefaultTypography] through [tokens.TextStyle.AtTextSize] with s. A
// role already at another text size gets the ratio twice.
//
// [State.SetHeightOfRow] ends the content list.
func (s *State) SetContentRows(d tokens.Density, size tokens.TextSize) {
	s.content = contentRows{height: unit.Dp(d.ContentListRowHeight), size: size}
	s.heightOfRow = func(m unit.Metric, _ int) int { return s.content.px(m) }
}

// In pixels under m, and 0 when the list is not a content list.
func (s *State) ContentRowHeight(m unit.Metric) int {
	if s.content.height <= 0 {
		return 0
	}
	return s.content.px(m)
}

// A row lays out what stands beside its text under the returned context, and
// its inset and its text under its own context. A title already scaled through
// [tokens.TextStyle.AtTextSize] takes the ratio twice under the returned
// context: lay it out under the row's own context.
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

func contentRow(h int, rowFn layout.ListElement) layout.ListElement {
	return func(gtx layout.Context, i int) layout.Dimensions {
		gtx.Constraints.Min.Y = h
		gtx.Constraints.Max.Y = h
		d := rowFn(gtx, i)
		d.Size.Y = h
		return d
	}
}

// A selected row that the viewport showed, whole or in part, moves the short
// way into view, measured with the new height, because the previous frame's
// laid-out count no longer holds.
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
		above := max(sel*pitch+h-s.viewport, 0)
		p.First, p.Offset = above/pitch, above%pitch
	}
}

// Whole or in part, with each row h pixels tall.
func (s *State) shows(i, h int) bool {
	p := s.l.Position
	top := (i-p.First)*(h+s.l.Gap) - p.Offset
	return top+h > 0 && top < s.viewport
}
