package list_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/attachment"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/tooltip"
	"github.com/vibrantgio/theme/tokens"
)

// Row 6 is at -15..25, row 7 at 25..65, and row 11 at 185..225, crossing the
// window's bottom edge.
var rowTipFrame = image.Pt(300, 200)

const (
	rowTipH      = 40
	rowTipFirst  = 6
	rowTipScroll = 15
)

// With collected set, the list is laid out under an attachment.Surfaces, as a
// layout that places its children after measuring them does. Without it, the
// window sets its room as a shell does and no caller sets a Surfaces.
func rowTipWindow(t *testing.T, tipRow int, shown, collected bool) *image.RGBA {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	return golden.Capture(t, rowTipFrame, func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, color.NRGBA{R: 245, G: 245, B: 245, A: 255}, clip.Rect{Max: rowTipFrame}.Op())
		window := gtx
		var s *attachment.Surfaces
		if collected {
			gtx, s = attachment.WithSurfaces(gtx)
		} else {
			gtx = attachment.WithAvailableRoom(gtx, image.Rectangle{Max: rowTipFrame})
		}
		state := list.NewStateAt(rowTipFirst)
		state.ScrollPixels(rowTipScroll)
		list.Layout(gtx, state, makeItems(20), func(gtx layout.Context, item int) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, rowTipH)
			if item == tipRow {
				gtx.Constraints = layout.Exact(size)
				tooltip.Render(shaper, tooltip.Props{
					Text:          "Where this goes",
					Placement:     tooltip.Bottom,
					AvailableRoom: attachment.AvailableRoom,
					Anchor:        func(layout.Context) image.Rectangle { return image.Rectangle{Max: size} },
				}, shown, tokens.PlatformLight, tokens.Spacing, tokens.RadiusScale{}, tokens.DefaultTypography.SmallSystemFont)(gtx)
			}
			return layout.Dimensions{Size: size}
		})
		if collected {
			attachment.PlaceSurfaces(window, s, image.Rectangle{Max: rowTipFrame})
		}
		return layout.Dimensions{Size: rowTipFrame}
	})
}

// -1 where no pixel row differs. The tooltip's edge and shadow are outside its
// surface and do not count.
func paintedRows(shown, hidden *image.RGBA) (top, bottom int) {
	top, bottom = -1, -1
	b := shown.Bounds()
	w := tokens.PlatformLight.WindowBackground
	fill := color.RGBA{R: w.R, G: w.G, B: w.B, A: 255}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if shown.RGBAAt(x, y) != hidden.RGBAAt(x, y) && shown.RGBAAt(x, y) == fill {
				if top < 0 {
					top = y
				}
				bottom = y
				break
			}
		}
	}
	return top, bottom
}

func TestAScrolledRowsTooltipIsPlacedInTheWindowsRoom(t *testing.T) {
	for _, collected := range []bool{true, false} {
		// Row 7 is at 25..65, with room below it.
		foot := 2*rowTipH - rowTipScroll
		top, bottom := paintedRows(rowTipWindow(t, 7, true, collected), rowTipWindow(t, 7, false, collected))
		if top < 0 {
			t.Fatalf("collected %v: row 7's tooltip painted nothing", collected)
		}
		if top < foot || bottom >= rowTipFrame.Y {
			t.Errorf("collected %v: row 7's tooltip spans rows %d..%d; want it below the row's foot at %d and inside the window", collected, top, bottom, foot)
		}
		// Row 11 is at 185..225, crossing the window's bottom edge: the
		// tooltip takes the side with room, above it.
		head := 5*rowTipH - rowTipScroll
		top, bottom = paintedRows(rowTipWindow(t, 11, true, collected), rowTipWindow(t, 11, false, collected))
		if top < 0 {
			t.Fatalf("collected %v: row 11's tooltip painted nothing", collected)
		}
		if bottom >= head {
			t.Errorf("collected %v: row 11's tooltip spans rows %d..%d; want it above the row's top at %d, inside the window", collected, top, bottom, head)
		}
	}
}
