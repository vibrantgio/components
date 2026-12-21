package icons_test

import (
	"math"
	"testing"

	"gioui.org/layout"

	"github.com/vibrantgio/components/icons"
)

// The numbers are square-and-arrow-up.svg's own.
const (
	shareTopLead    = 8.0  // the box's top band's leading edge
	shareStubEnd    = 9.2  // where the leading stub is cut
	shareStubStart  = 14.8 // where the trailing stub takes up again
	shareBandBottom = 9.4  // the top band's inner face
	shareShaftLead  = 11.3 // the shaft's leading edge
	shareShaftTrail = 12.7 // its trailing edge
	shareArmEnd     = 5.9  // where the head's two arms are cut
	shareAir        = 2.1  // the air the file draws between any two of them
)

// The air across the shaft and the air under the head's arm ends are the same
// gap drawn twice, so a change to either has to move the other.
func TestTheShareMarkDrawsOneAirEverywhere(t *testing.T) {
	gaps := map[string]float64{
		"the leading stub to the shaft":    shareShaftLead - shareStubEnd,
		"the shaft to the trailing stub":   shareStubStart - shareShaftTrail,
		"the head's arm ends to the box":   shareTopLead - shareArmEnd,
		"the shaft inside the two of them": shareShaftTrail - shareShaftLead,
	}
	for what, got := range gaps {
		want := shareAir
		if what == "the shaft inside the two of them" {
			want = bandUnits
		}
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s comes to %.3f units, want %.3f", what, got, want)
		}
	}
}

// The air is DRAWN rather than opened by the renderer. holdClear opens air
// only between a band and a figure knocked out of a solid one; here the air
// stands between two bands of one mark, and every edge of both is offset
// outward by half the widening, so the gap closes by the whole of it at the
// small sizes. The file draws 2.1 units for that reason.
func TestTheShareMarkKeepsItsAirAtEverySize(t *testing.T) {
	// A reading summed over whole pixels each of which the rasterizer rounds
	// to a 255th. This is the slack that leaves.
	const airSlack = 0.03
	mark := icons.New("darwin").Mark(icons.SquareAndArrowUp)
	if mark == nil {
		t.Fatal("no painter for the square-and-arrow-up mark")
	}
	for _, px := range []int{16, 20, 24, 48} {
		scale, w := float64(px)/gridUnits, widen(px)
		want := max(1, shareAir*scale-w)
		cov := coverage(shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) }))
		top, bottom := shareTopLead*scale-w/2, shareBandBottom*scale+w/2
		y := int((shareTopLead + shareBandBottom) / 2 * scale)
		band := min(bottom, float64(y+1)) - max(top, float64(y))
		line := cov.row(y)

		centre := int(math.Round((shareShaftLead + shareShaftTrail) / 2 * scale))
		for _, side := range []struct {
			what string
			edge float64 // the stub's own end, in device pixels
			lead bool
		}{
			{"the leading stub", shareStubEnd*scale + w/2, true},
			{"the trailing stub", shareStubStart*scale - w/2, false},
		} {
			from, to := centre, int(math.Ceil(side.edge))
			stub := float64(to) - side.edge
			if side.lead {
				from, to = int(math.Floor(side.edge)), centre
				stub = side.edge - float64(from)
			}
			var clear float64
			for x := from; x < to; x++ {
				clear += 1 - line[x]
			}
			// What the band leaves uncovered in this row over the stub's own
			// run inside the window, which is not air.
			air := clear - (1-band)*stub
			if air+airSlack < want {
				t.Errorf("square-and-arrow-up at %d px: %s stands %.3f px clear of the shaft, want the %.3f its own drawn air gives, and never under a device pixel",
					px, side.what, air, want)
			}
		}
	}
}
