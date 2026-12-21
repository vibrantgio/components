package list

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

const (
	sbRowPx = 30  // fixed row height in pixels
	sbViewW = 200 // viewport width in pixels
	sbViewH = 150 // viewport height in pixels; fits exactly 5 rows
)

func sbTestContext() layout.Context {
	return layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(sbViewW, sbViewH)),
		Ops:         new(op.Ops),
	}
}

func sbItems(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func sbRowFn(seenWidth *int) func(gtx layout.Context, item int) layout.Dimensions {
	return func(gtx layout.Context, item int) layout.Dimensions {
		*seenWidth = gtx.Constraints.Max.X
		size := image.Pt(gtx.Constraints.Max.X, sbRowPx)
		paint.FillShape(gtx.Ops, color.NRGBA{R: 128, G: 128, B: 128, A: 255}, clip.Rect{Max: size}.Op())
		return layout.Dimensions{Size: size}
	}
}

func TestLayoutScrollbarOccupyNarrowsRows(t *testing.T) {
	bar := scrollbar.FromTokens(tokens.PlatformLight, tokens.PlatformLight.ControlBackground)
	state := NewState()
	gtx := sbTestContext()
	barWidth := gtx.Dp(bar.Width())
	if barWidth <= 0 {
		t.Fatalf("bar width = %d px; want > 0 for a meaningful test", barWidth)
	}

	var seenWidth int
	dims := LayoutScrollbar(gtx, state, bar, Occupy, sbItems(100), sbRowFn(&seenWidth))

	if want := sbViewW - barWidth; seenWidth != want {
		t.Errorf("Occupy row width = %d; want %d (viewport %d - bar %d)", seenWidth, want, sbViewW, barWidth)
	}
	if dims.Size.X != sbViewW {
		t.Errorf("Occupy reported width = %d; want %d (re-widened by gutter)", dims.Size.X, sbViewW)
	}
	if dims.Size.Y != sbViewH {
		t.Errorf("Occupy reported height = %d; want %d", dims.Size.Y, sbViewH)
	}
}

// 100 rows of 30px in a 150px viewport: a delta of 0.5, half the content,
// should scroll by 50 rows.
func TestApplyScrollDeltaAdvancesPosition(t *testing.T) {
	bar := scrollbar.FromTokens(tokens.PlatformLight, tokens.PlatformLight.ControlBackground)
	state := NewState()
	items := sbItems(100)

	var seenWidth int
	LayoutScrollbar(sbTestContext(), state, bar, Occupy, items, sbRowFn(&seenWidth))
	if got := state.l.Position.First; got != 0 {
		t.Fatalf("Position.First after initial layout = %d; want 0", got)
	}

	state.applyScrollDelta(0.5, len(items))

	// ScrollBy takes effect on the next layout.
	LayoutScrollbar(sbTestContext(), state, bar, Occupy, items, sbRowFn(&seenWidth))
	if got := state.l.Position.First; got <= 0 {
		t.Errorf("Position.First after drag = %d; want > 0 (position should advance)", got)
	}

	before := state.l.Position.First
	state.applyScrollDelta(0, len(items))
	LayoutScrollbar(sbTestContext(), state, bar, Occupy, items, sbRowFn(&seenWidth))
	if got := state.l.Position.First; got != before {
		t.Errorf("Position.First after zero delta = %d; want %d (unchanged)", got, before)
	}
}

func TestLayoutScrollbarRevealsAPendingRow(t *testing.T) {
	bar := scrollbar.FromTokens(tokens.PlatformLight, tokens.PlatformLight.ControlBackground)
	state := NewState()
	items := sbItems(40)
	seen := 0
	frame := func() {
		LayoutScrollbar(sbTestContext(), state, bar, Overlay, items, sbRowFn(&seen))
	}

	frame()
	if pos := state.Position(); pos.First != 0 {
		t.Fatalf("the list starts at row %d, want its leading edge", pos.First)
	}

	state.Reveal(30)
	frame()
	pos := state.Position()
	if pos.First == 0 {
		t.Fatal("a pending Reveal moved nothing; the barred list never consumed it")
	}
	if last := pos.First + pos.Count - 1; 30 < pos.First || 30 > last {
		t.Errorf("after revealing row 30 the window shows rows %d to %d", pos.First, last)
	}

	was := state.Position()
	state.Reveal(was.First + 1)
	frame()
	if got := state.Position(); got.First != was.First || got.Offset != was.Offset {
		t.Errorf("revealing a row already in view moved the list from %+v to %+v", was, got)
	}
}

func TestLayoutRevealsAPendingRow(t *testing.T) {
	state := NewState()
	items := sbItems(40)
	seen := 0
	frame := func() { Layout(sbTestContext(), state, items, sbRowFn(&seen)) }

	frame()
	if pos := state.Position(); pos.First != 0 {
		t.Fatalf("the list starts at row %d, want its leading edge", pos.First)
	}

	state.Reveal(30)
	frame()
	pos := state.Position()
	if pos.First == 0 {
		t.Fatal("a pending Reveal moved nothing; the bare list never consumed it")
	}
	if last := pos.First + pos.Count - 1; 30 < pos.First || 30 > last {
		t.Errorf("after revealing row 30 the window shows rows %d to %d", pos.First, last)
	}

	was := state.Position()
	state.Reveal(was.First + 1)
	frame()
	if got := state.Position(); got.First != was.First || got.Offset != was.Offset {
		t.Errorf("revealing a row already in view moved the list from %+v to %+v", was, got)
	}
}

func TestAnchorForOccupiesAStandingBarsLane(t *testing.T) {
	c := tokens.PlatformLight
	fading := scrollbar.FromTokens(c, c.ControlBackground)
	if got := AnchorFor(fading.Always()); got != Occupy {
		t.Errorf("a standing bar is anchored %v, want Occupy", got)
	}
	if got := AnchorFor(fading); got != Overlay {
		t.Errorf("a fading bar is anchored %v, want Overlay", got)
	}
}

func TestLaneReportsTheLaneTaken(t *testing.T) {
	fading := scrollbar.FromTokens(tokens.PlatformLight, tokens.PlatformLight.ControlBackground)
	standing := fading.Always()
	for _, tc := range []struct {
		name string
		bar  scrollbar.Style
		rows int
		want func(gtx layout.Context) int
	}{
		{"standing over rows that overflow", standing, 100, func(gtx layout.Context) int { return gtx.Dp(standing.Width()) }},
		{"standing over rows that fit", standing, 3, func(layout.Context) int { return 0 }},
		{"fading over rows that overflow", fading, 100, func(layout.Context) int { return 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := NewState()
			gtx := sbTestContext()
			var seenWidth int
			LayoutScrollbar(gtx, state, tc.bar, AnchorFor(tc.bar), sbItems(tc.rows), sbRowFn(&seenWidth))
			want := tc.want(gtx)
			if got := state.Lane(); got != want {
				t.Errorf("Lane() = %d; want %d", got, want)
			}
			if seenWidth != sbViewW-want {
				t.Errorf("rows laid out %d wide; want %d, the width short of the lane", seenWidth, sbViewW-want)
			}
		})
	}
}
