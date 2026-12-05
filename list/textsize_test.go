package list_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/input"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/theme/tokens"
)

// contentList lays out a content list of n rows whose rows draw a height of
// their own, 5 px, so a row at another height shows that the list set it.
type contentList struct {
	state  *list.State
	items  []int
	size   image.Point
	metric unit.Metric
	text   tokens.TextSize
	// drawn records the height each row was laid out at in the last frame.
	drawn map[int]int
}

func newContentList(n int, size image.Point) *contentList {
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	return &contentList{
		state:  list.NewState(),
		items:  items,
		size:   size,
		metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
}

func (c *contentList) frame() {
	c.drawn = map[int]int{}
	c.state.SetContentRows(tokens.Comfortable, c.text)
	gtx := layout.Context{
		Metric:      c.metric,
		Constraints: layout.Exact(c.size),
		Ops:         new(op.Ops),
	}
	list.LayoutSelectable(gtx, c.state, c.items, func(gtx layout.Context, i int, _ bool) layout.Dimensions {
		c.drawn[i] = gtx.Constraints.Min.Y
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 5)}
	})
}

// selectedTop is the selected row's top edge in the viewport, in pixels.
func (c *contentList) selectedTop() int {
	p := c.state.Position()
	h := c.state.ContentRowHeight(c.metric)
	return (c.state.Selected()-p.First)*h - p.Offset
}

func TestContentRowHeightFollowsTheTextSize(t *testing.T) {
	m1 := unit.Metric{PxPerDp: 1, PxPerSp: 1}
	m2 := unit.Metric{PxPerDp: 2, PxPerSp: 2}
	for _, tc := range []struct {
		size   tokens.TextSize
		at1x   int
		at2x   int
		reason string
	}{
		{tokens.TextSizeSmallest, 25, 49, "32 × 10/13 = 24.6 dp"},
		{0, 32, 64, "the platform's row, measured off Reminders"},
		{tokens.TextSizeLargest, 39, 79, "32 × 16/13 = 39.4 dp"},
	} {
		s := list.NewState()
		s.SetContentRows(tokens.Comfortable, tc.size)
		if got := s.ContentRowHeight(m1); got != tc.at1x {
			t.Errorf("text size %d at 1x: row %d px, want %d (%s)", tc.size, got, tc.at1x, tc.reason)
		}
		if got := s.ContentRowHeight(m2); got != tc.at2x {
			t.Errorf("text size %d at 2x: row %d px, want %d (%s)", tc.size, got, tc.at2x, tc.reason)
		}
		s.SetContentRows(tokens.Compact, tc.size)
		if got := s.ContentRowHeight(m1); got != tc.at1x {
			t.Errorf("text size %d at Compact: row %d px, want %d: the one measured row stands at both densities", tc.size, got, tc.at1x)
		}
	}
	// Every step makes the row taller, so no two text sizes share a row.
	prev := 0
	for i := range tokens.TextSizeSteps {
		s := list.NewState()
		s.SetContentRows(tokens.Comfortable, tokens.TextSizeAt(i))
		h := s.ContentRowHeight(m1)
		if h <= prev {
			t.Errorf("text size %d: row %d px, not taller than the step before (%d px)", tokens.TextSizeAt(i), h, prev)
		}
		prev = h
	}
	// The smallest row still holds the regular control and the row's 18 px
	// control, as Reminders' row holds them.
	s := list.NewState()
	s.SetContentRows(tokens.Comfortable, tokens.TextSizeSmallest)
	if h := s.ContentRowHeight(m1); h < int(tokens.ComfortableControlHeight) {
		t.Errorf("smallest row %d px is under the regular control's %v px", h, tokens.ComfortableControlHeight)
	}
}

func TestContentRowsKeepOneHeight(t *testing.T) {
	for _, size := range []tokens.TextSize{tokens.TextSizeSmallest, 0, tokens.TextSizeLargest} {
		c := newContentList(40, image.Pt(200, 300))
		c.text = size
		c.frame()
		want := c.state.ContentRowHeight(c.metric)
		if len(c.drawn) == 0 {
			t.Fatalf("text size %d: no row laid out", size)
		}
		for i, h := range c.drawn {
			if h != want {
				t.Errorf("text size %d: row %d laid out at %d px, want %d", size, i, h, want)
			}
		}
		// The rows in view fill the viewport at the row's pitch.
		if got, wantN := c.state.Position().Count, (300+want-1)/want; got != wantN {
			t.Errorf("text size %d: %d rows laid out in 300 px, want %d at %d px", size, got, wantN, want)
		}
	}
}

func TestContentRowsEndWithHeightOfRow(t *testing.T) {
	c := newContentList(10, image.Pt(200, 100))
	c.frame()
	c.state.SetHeightOfRow(nil)
	if got := c.state.ContentRowHeight(c.metric); got != 0 {
		t.Errorf("after SetHeightOfRow the content row is %d px, want 0", got)
	}
}

func TestTextSizeChangeKeepsTheTopRow(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to tokens.TextSize
	}{
		{"grow", 0, tokens.TextSizeLargest},
		{"shrink", 0, tokens.TextSizeSmallest},
		{"shrink from the largest", tokens.TextSizeLargest, tokens.TextSizeSmallest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newContentList(100, image.Pt(200, 300))
			c.text = tc.from
			c.frame()
			old := c.state.ContentRowHeight(c.metric)
			// Row 20 leads the viewport, its top part scrolled off by more than
			// the smallest row is tall when the change shrinks the rows.
			offset := old - 4
			c.state.ScrollTo(20)
			c.state.ScrollPixels(offset)
			c.frame()
			if p := c.state.Position(); p.First != 20 || p.Offset != offset {
				t.Fatalf("before the change: first %d offset %d, want 20 and %d", p.First, p.Offset, offset)
			}
			c.text = tc.to
			c.frame()
			h := c.state.ContentRowHeight(c.metric)
			p := c.state.Position()
			if p.First != 20 {
				t.Errorf("after the change row %d leads the viewport, want 20", p.First)
			}
			if want := offset * h / old; p.Offset != want {
				t.Errorf("offset into the top row %d px of %d, want %d: the share of %d of %d", p.Offset, h, want, offset, old)
			}
		})
	}
}

func TestTextSizeChangeKeepsTheSelectedRowInView(t *testing.T) {
	t.Run("last whole row grows", func(t *testing.T) {
		c := newContentList(100, image.Pt(200, 320))
		c.frame()
		// Ten 32 px rows fill 320 px; row 9 is the last whole row.
		c.state.Select(9)
		c.frame()
		if top := c.selectedTop(); top != 288 {
			t.Fatalf("before: selected row's top at %d, want 288", top)
		}
		c.text = tokens.TextSizeLargest
		c.frame()
		h := c.state.ContentRowHeight(c.metric)
		top := c.selectedTop()
		if top < 0 || top+h > 320 {
			t.Errorf("after: selected row at %d–%d, outside the 320 px viewport", top, top+h)
		}
		if top+h != 320 {
			t.Errorf("after: selected row's bottom at %d, want 320: it moves the short way", top+h)
		}
	})
	t.Run("first row in view shrinks", func(t *testing.T) {
		c := newContentList(100, image.Pt(200, 320))
		c.state.Select(30)
		c.state.Reveal(30)
		c.frame()
		c.state.ScrollPixels(10)
		c.frame()
		c.text = tokens.TextSizeSmallest
		c.frame()
		h := c.state.ContentRowHeight(c.metric)
		top := c.selectedTop()
		if top < 0 || top+h > 320 {
			t.Errorf("after: selected row at %d–%d, outside the 320 px viewport", top, top+h)
		}
	})
	t.Run("row out of view stays out of view", func(t *testing.T) {
		c := newContentList(100, image.Pt(200, 320))
		c.frame()
		c.state.Select(80)
		c.state.ScrollTo(10)
		c.frame()
		c.text = tokens.TextSizeLargest
		c.frame()
		if p := c.state.Position(); p.First != 10 || p.Offset != 0 {
			t.Errorf("after: first %d offset %d, want 10 and 0: the top row stays at the top", p.First, p.Offset)
		}
	})
}

func TestFirstLayoutKeepsNothing(t *testing.T) {
	c := newContentList(100, image.Pt(200, 320))
	c.text = tokens.TextSizeLargest
	c.state.ScrollTo(5)
	c.frame()
	if p := c.state.Position(); p.First != 5 || p.Offset != 0 {
		t.Errorf("first layout: first %d offset %d, want 5 and 0", p.First, p.Offset)
	}
}

// TestBesideTextFollowsTheTextSize checks the parts beside a row's text at
// the smallest, the platform's and the largest text size. Reminders' 18 dp
// completion circle and its 18 dp trailing control, the 10 dp gap before the
// text and a checkbox's 22 dp footprint take the text size's ratio, rounded
// once. The row's 16 dp inset, laid out under the row's own context, keeps
// its measured size.
func TestBesideTextFollowsTheTextSize(t *testing.T) {
	for _, tc := range []struct {
		size                   tokens.TextSize
		pxPerDp                float32
		circle, gap, checkSize int
	}{
		{tokens.TextSizeSmallest, 1, 14, 8, 17},  // 18, 10 and 22 × 10/13
		{0, 1, 18, 10, 22},                       // the measured sizes
		{tokens.TextSizeLargest, 1, 22, 12, 27},  // 18, 10 and 22 × 16/13
		{tokens.TextSizeSmallest, 2, 28, 15, 34}, // the same at 2x
		{0, 2, 36, 20, 44},
		{tokens.TextSizeLargest, 2, 44, 25, 54},
	} {
		s := list.NewState()
		s.SetContentRows(tokens.Comfortable, tc.size)
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: tc.pxPerDp, PxPerSp: tc.pxPerDp},
			Constraints: layout.Exact(image.Pt(400, 400)),
			Ops:         new(op.Ops),
		}
		beside := s.BesideText(gtx)
		if got := beside.Dp(18); got != tc.circle {
			t.Errorf("text size %d at %gx: circle and trailing control %d px, want %d", tc.size, tc.pxPerDp, got, tc.circle)
		}
		if got := beside.Dp(10); got != tc.gap {
			t.Errorf("text size %d at %gx: gap before the text %d px, want %d", tc.size, tc.pxPerDp, got, tc.gap)
		}
		if got, want := gtx.Dp(16), int(16*tc.pxPerDp); got != want {
			t.Errorf("text size %d at %gx: the row's inset %d px, want the measured %d", tc.size, tc.pxPerDp, got, want)
		}
		dims := input.RenderCheckbox(nil, tokens.PlatformLight, tokens.Spacing,
			tokens.DefaultTypography.SystemFont, input.CheckboxRenderState{})(beside)
		if dims.Size != image.Pt(tc.checkSize, tc.checkSize) {
			t.Errorf("text size %d at %gx: checkbox in the row %v, want %d px square", tc.size, tc.pxPerDp, dims.Size, tc.checkSize)
		}
	}
}

// TestBesideTextOutsideAContentList checks that a list that is not a content
// list leaves the parts beside a row's text at the platform's sizes, at every
// text size: before SetContentRows and after SetHeightOfRow ends it.
func TestBesideTextOutsideAContentList(t *testing.T) {
	gtx := layout.Context{Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}}
	s := list.NewState()
	if got := s.BesideText(gtx).Metric; got != gtx.Metric {
		t.Errorf("no content list: metric %v, want %v", got, gtx.Metric)
	}
	s.SetContentRows(tokens.Comfortable, tokens.TextSizeLargest)
	s.SetHeightOfRow(func(unit.Metric, int) int { return 20 })
	if got := s.BesideText(gtx).Metric; got != gtx.Metric {
		t.Errorf("after SetHeightOfRow: metric %v, want %v", got, gtx.Metric)
	}
}
