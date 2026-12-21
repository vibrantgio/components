package inventory

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

// One pixel to the dp.
func bodyHeight(c tokens.PlatformColors, body layout.Widget, width int) int {
	return bodySize(c, body, width).Y
}

// One pixel to the dp.
func bodySize(c tokens.PlatformColors, body layout.Widget, width int) image.Point {
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(width, 1<<14)},
		Now:         time.Unix(1700000000, 0),
	}
	return golden.On(SectionSurface(c), body)(gtx).Size
}

func TestTheFenceAndTheWideTableStandAtAlways(t *testing.T) {
	const width = 200
	c := tokens.PlatformLight
	windowBar := scrollbar.FromTokens(c, c.ControlBackground)
	lane := int(windowBar.Always().Width())

	unset := testInventory(t)
	fading := testInventory(t)
	fading.SetScrollbar(windowBar)
	always := testInventory(t)
	always.SetScrollbar(windowBar.Always())

	for _, tc := range []struct {
		name  string
		body  func(*Inventory) layout.Widget
		lanes int
	}{
		{"the reading sample's fence and table", func(inv *Inventory) layout.Widget { return inv.readingBody(c) }, 2},
	} {
		base := bodyHeight(c, tc.body(unset), width)
		if got := bodyHeight(c, tc.body(fading), width); got != base {
			t.Errorf("%s with the window's bar fading is %d px tall; want %d, as with no window bar", tc.name, got, base)
		}
		if got, want := bodyHeight(c, tc.body(always), width), base+tc.lanes*lane; got != want {
			t.Errorf("%s with the window's bar at Always is %d px tall; want %d, %d lane(s) of %d px under what scrolls", tc.name, got, want, tc.lanes, lane)
		}
		size := image.Pt(width, base+tc.lanes*lane)
		if n := golden.PixelDiff(
			golden.Capture(t, size, resting(c, tc.body(fading))),
			golden.Capture(t, size, resting(c, tc.body(always))),
		); n == 0 {
			t.Errorf("%s at Always drew the same pixels as with the window's bar fading; want a standing bar", tc.name)
		}
	}
}

// Nothing has scrolled the frame and nothing points at it, so a fading bar
// shows no thumb.
func resting(c tokens.PlatformColors, body layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Now = time.Unix(1700000000, 0)
		return golden.On(SectionSurface(c), body)(gtx)
	}
}
