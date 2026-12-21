package icons_test

import (
	"math"
	"testing"

	"gioui.org/layout"

	"github.com/vibrantgio/components/icons"
)

// A band is a DEVICE width rather than a unit one. The second band takes the
// same widening as the first, because the widening is an offset of every edge
// the drawing lays down.
const (
	gridUnits = 24.0
	// The band at 24 dp, where one grid unit is one device pixel, and the
	// width a band entry carries when it states none.
	bandUnits = 1.4
	// MEASURED in the reference's "What a toolbar control's symbol measures":
	// off Mail's compose at 16 px covered and Voice Memos' sidebar toggle at
	// 19.31, and off the search field's magnifier at 12.33.
	bandPxFrom20  = 1.40
	bandPxBelow20 = 1.32
	// The measured weight of the sidebar-left mark's list lines.
	secondBand = 0.93
	// A band's edges land on eighths of a pixel at these sizes and the
	// rasterizer's own rounding is well inside that, which is the slack every
	// reading here is held to.
	bandTolerance = 0.03
)

// px is in device pixels, one pixel to the dp. The function is the package's
// own rule restated, so a change to either has to move the other.
func bandPx(px int) float64 {
	switch {
	case px >= gridUnits:
		return bandUnits * float64(px) / gridUnits
	case px >= 20:
		return bandPxFrom20
	default:
		return bandPxBelow20
	}
}

// The set spends half of the widening on every edge the drawing lays down, so
// a band's leading edge stands that much below where the grid puts it and its
// trailing edge that much above.
func widen(px int) float64 {
	return bandPx(px) - bandUnits*float64(px)/gridUnits
}

// The sizes the library draws icons at, and the three the grid is chosen for.
var markPx = []int{16, 20, 24}

type axis uint8

const (
	// across: the band's length runs across the mark, so a COLUMN crosses it.
	across axis = iota
	// down: the band's length runs down the mark, so a ROW crosses it.
	down
)

// The band is as its file states it, in grid units: which way it runs, where
// its leading edge stands, how thick it is, how far it runs, and where on the
// other axis it is read. A zero width is the band the figure itself is drawn
// at.
//
// A band widened to a device width can share a device pixel with the band
// beside it: the folder's flap and the body's top face stand 1.2 units apart,
// which is under a pixel at 16 dp once both have grown. So a line is read
// against every band the mark draws that reaches that line, and the run says
// which those are.
type band struct {
	what     string
	axis     axis
	lead     float64
	width    float64
	from, to float64
	along    float64
	// Two bands in one path fill as one shape and a device pixel they share
	// holds their sum; two in different paths are painted one over the other,
	// and a shared pixel holds a + b - ab.
	drawnIn int
}

func (b band) thick() float64 {
	if b.width == 0 {
		return bandUnits
	}
	return b.width
}

func (b band) reaches(u float64) bool { return u >= b.from && u <= b.to }

// A mark drawn entirely on the diagonal or the curve carries no entry in the
// slice: the rule has no edge to reach.
//
// A knocked-out figure cannot be stated here: covered composites the spans a +
// b - ab, which can only add coverage, so a hole in a solid figure has no
// entry the model could hold. The xmark-circle mark's cross and the
// folder-plus badge's plus are read by their own tests.
//
// Where a corner's round shortens a band's run, the run stated is the band's,
// and every reading is taken along a line that stands clear of the rounds.
//
// The keys are registry keys, so a platform's own drawing is held to its own
// row.
var markBands = map[string][]band{
	// plus.svg states both bars.
	"plus": {
		{"the crossbar", across, 10.6, 0, 2.5, 21.5, 6, 0},
		{"the upright", down, 10.6, 0, 2.5, 21.5, 6, 1},
	},
	// minus.svg states the crossbar.
	"minus": {
		{"the bar", across, 10.6, 0, 2.5, 21.5, 6, 0},
	},
	// Measured off voicememos-window.png. sidebar-left.svg records all five
	// bands.
	"sidebar-left": {
		{"the leading side", down, 2.5, 0, 4.5, 19.5, 12, 0},
		{"the seam", down, 8.75, 0, 5.9, 18.1, 12, 1},
		{"the trailing side", down, 20.1, 0, 4.5, 19.5, 12, 0},
		{"the pane's top", across, 4.5, 0, 2.5, 21.5, 15, 0},
		{"the pane's foot", across, 18.1, 0, 2.5, 21.5, 15, 0},
	},
	// macOS adds three list lines inside the leading column, at the second
	// band, measured at 0.93 on a period of 2.20. sidebar-left.darwin.svg
	// records all eight bands.
	"sidebar-left@darwin": {
		{"the leading side", down, 2.5, 0, 4.5, 19.5, 15, 0},
		{"the seam", down, 8.75, 0, 5.9, 18.1, 15, 1},
		{"the trailing side", down, 20.1, 0, 4.5, 19.5, 15, 0},
		{"the pane's top", across, 4.5, 0, 2.5, 21.5, 15, 0},
		{"the pane's foot", across, 18.1, 0, 2.5, 21.5, 15, 0},
		{"the first list line", across, 7.985, secondBand, 5.15, 7.68, 6.5, 2},
		{"the second list line", across, 10.185, secondBand, 5.15, 7.68, 6.5, 2},
		{"the third list line", across, 12.385, secondBand, 5.15, 7.68, 6.5, 2},
	},
	// Measured off voicememos-multi-folder-2026-09-18.png. folder.svg records
	// the bands. All six stand in one path, since the round at the figure's
	// top leading corner runs from the tab's top edge into the body's leading
	// side and the two are one contour.
	//
	// The sloped shoulder carries no entry: its run is on the diagonal, and it
	// stands between the two top bands' runs, from 8 to 10.5, which no band
	// stated here reaches. The tab's top is read at the column 5, which stands
	// clear of both the leading round and the shoulder at all three sizes.
	"folder": {
		{"the tab's top", across, 4.5, 0, 2.5, 8, 5, 0},
		{"the body's top", across, 6, 0, 10.5, 21.5, 12, 0},
		{"the flap", across, 8.6, 0, 5.15, 18.85, 12, 1},
		{"the body's foot", across, 18.1, 0, 2.5, 21.5, 12, 0},
		{"the leading side", down, 2.5, 0, 4.5, 19.5, 15, 0},
		{"the trailing side", down, 20.1, 0, 6, 19.5, 15, 0},
	},
	// folder-plus.svg records all six bands and the cut. Below 24 dp the
	// badge's round cut stands further out, so each run that it shortens ends
	// sooner there; every line read here stands clear of it at all three
	// sizes. The badge itself states no band: its disc is a measured extent
	// and its plus a hole in that disc.
	"folder-plus": {
		{"the tab's top", across, 4.5, 0, 0.5, 6, 4, 0},
		{"the body's top", across, 6, 0, 8.5, 13.51, 10, 0},
		{"the flap", across, 8.6, 0, 3.15, 13.4, 10, 1},
		{"the body's foot", across, 18.1, 0, 0.5, 19.5, 10, 0},
		{"the leading side", down, 0.5, 0, 4.5, 19.5, 15, 0},
		{"the trailing side", down, 18.1, 0, 13.8544, 19.5, 15, 0},
	},
	// Measured off finder-window-untinted-dark.png. document.svg records all
	// six bands and the cut. The cut runs at 45 degrees, and the rule reaches
	// it no more than it reaches the chevron.
	"document": {
		{"the page's top", across, 2.5, 0, 5, 13, 9, 0},
		{"the page's foot", across, 20.1, 0, 5, 19, 9, 0},
		{"the fold's crossbar", across, 9.5, 0, 11, 19, 15, 2},
		{"the leading side", down, 5, 0, 2.5, 21.5, 15, 0},
		{"the trailing side", down, 17.6, 0, 9.08, 21.5, 15, 0},
		{"the fold's upright", down, 11, 0, 3.9, 9.5, 6, 1},
	},
	// Measured off finder-window-light.png. square-and-arrow-up.svg records
	// all five bands and the air. The two stubs that the cut leaves are one
	// band stated twice, each read where it stands clear of its own round. The
	// arrow's head runs on neither axis and carries no entry.
	"square-and-arrow-up": {
		{"the box's leading stub", across, 8, 0, 4.7, 9.2, 8, 0},
		{"the box's trailing stub", across, 8, 0, 14.8, 19.3, 16, 0},
		{"the box's foot", across, 20.1, 0, 4.7, 19.3, 12, 0},
		{"the leading side", down, 4.7, 0, 8, 21.5, 15, 0},
		{"the trailing side", down, 17.9, 0, 8, 21.5, 15, 0},
		{"the arrow's shaft", down, 11.3, 0, 4, 14.8, 12, 1},
	},
	// These marks are drawn on the diagonal or the curve throughout: no edge
	// runs along the grid, so the rule reaches none of them.
	"check":            nil,
	"chevron-down":     nil,
	"chevron-left":     nil,
	"chevron-pair":     nil,
	"chevron-right":    nil,
	"xmark-circle":     nil,
	"arrow-clockwise":  nil,
	"magnifying-glass": nil,
}

// Coverage is linearised before it is read, because Gio mixes the mark into
// the surface in linear light and the capture stores the result encoded, so
// the stored byte is not the share of the pixel the mark took.
func TestEveryBandLandsWhereItsFileSaysItDoes(t *testing.T) {
	read := map[string]bool{}
	for _, goos := range []string{"windows", "darwin"} {
		set := icons.New(goos)
		for _, name := range set.Names() {
			key, ok := set.Resolve(name)
			if !ok {
				t.Errorf("%s: the set lists a name it cannot resolve", name)
				continue
			}
			if read[key] {
				continue
			}
			read[key] = true
			bands, stated := markBands[key]
			if !stated {
				t.Errorf("%s: the set carries a mark whose bands no entry states; a mark that lands nothing says so with an empty one", key)
				continue
			}
			mark := set.Mark(name)
			if mark == nil {
				t.Errorf("%s: no painter", key)
				continue
			}
			for _, px := range markPx {
				img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
				cov := coverage(img)
				for i := range bands {
					checkLanding(t, key, bands, i, px, cov)
				}
			}
		}
	}
	for key := range markBands {
		if !read[key] {
			t.Errorf("%s: a stated mark the set does not carry", key)
		}
	}
}

func checkLanding(t *testing.T, key string, bands []band, i, px int, cov plane) {
	t.Helper()
	b := bands[i]
	scale, w := float64(px)/gridUnits, widen(px)
	lo, hi := b.span(scale, w)
	line := cov.col(at(px, b.along/gridUnits))
	if b.axis == down {
		line = cov.row(at(px, b.along/gridUnits))
	}
	onLine := map[int][][2]float64{}
	for _, o := range bands {
		if o.axis == b.axis && o.reaches(b.along) {
			l, h := o.span(scale, w)
			onLine[o.drawnIn] = append(onLine[o.drawnIn], [2]float64{l, h})
		}
	}
	for p := int(math.Floor(lo)); p < int(math.Ceil(hi)); p++ {
		if p < 0 || p >= len(line) {
			t.Errorf("%s at %d px: %s crosses pixel %d, off the mark's own square", key, px, b.what, p)
			continue
		}
		want := covered(onLine, p)
		if got := line[p]; math.Abs(got-want) > bandTolerance {
			t.Errorf("%s at %d px: %s covers pixel %d to %.3f, want the %.3f its own %.3f-to-%.3f span gives",
				key, px, b.what, p, got, want, lo, hi)
		}
	}
}

// In device pixels: the grid's own placement with half the widening spent
// outward on each edge.
func (b band) span(scale, w float64) (lo, hi float64) {
	return b.lead*scale - w/2, (b.lead+b.thick())*scale + w/2
}

// The spans of one path count once between them, and one path is laid over
// another the way the rasterizer lays it, a + b - ab.
func covered(byPath map[int][][2]float64, p int) float64 {
	clear := 1.0
	for _, spans := range byPath {
		clear *= 1 - fill(spans, p)
	}
	return 1 - clear
}

func fill(spans [][2]float64, p int) float64 {
	const steps = 512
	var n int
	for i := range steps {
		x := float64(p) + (float64(i)+0.5)/steps
		for _, s := range spans {
			if x >= s[0] && x <= s[1] {
				n++
				break
			}
		}
	}
	return float64(n) / steps
}

// lo and hi are in pixels from the mark's own edge.
func wholePixelIn(lo, hi float64) (int, bool) {
	const slack = 1e-6
	k := int(math.Ceil(lo - slack))
	return k, float64(k+1) <= hi+slack
}

func TestTheBandLandingRuleIsTheArithmetic(t *testing.T) {
	for i := 0; i <= 10*(gridUnits-bandUnits); i++ {
		lead := float64(i) / 10
		for _, px := range markPx {
			lo := lead*float64(px)/gridUnits - widen(px)/2
			_, whole := wholePixelIn(lo, lo+bandPx(px))
			if want := landsByRule(lo, bandPx(px)); whole != want {
				t.Errorf("a band at %.1f at %d px: whole pixel inside = %v, want %v", lead, px, whole, want)
			}
		}
	}
	for _, px := range markPx {
		if bandPx(px) < 1 {
			t.Errorf("the band is %.2f px at %d dp, under a whole device pixel", bandPx(px), px)
		}
		var landed int
		for lead := 0.0; lead <= gridUnits-bandUnits; lead++ {
			if landsByRule(lead*float64(px)/gridUnits-widen(px)/2, bandPx(px)) {
				landed++
			}
		}
		if landed == 0 {
			t.Errorf("no whole unit lands a device pixel at %d dp", px)
		}
	}
	// At 24 dp one grid unit is one device pixel and the widening is nothing,
	// so every whole unit lands.
	for lead := 0.0; lead <= gridUnits-bandUnits; lead++ {
		if !landsByRule(lead, bandUnits) {
			t.Errorf("a band at the whole unit %.0f lands nothing at 24 dp", lead)
		}
	}
}

func landsByRule(lo, w float64) bool {
	const slack = 1e-9
	if w < 1-slack {
		return false
	}
	f := lo - math.Floor(lo)
	if f < slack || 1-f < slack {
		return true
	}
	return 1-f <= w-1+slack
}

func bestPixelIn(lo, hi float64) float64 {
	var best float64
	for i := int(math.Floor(lo)); i < int(math.Ceil(hi)); i++ {
		best = max(best, min(hi, float64(i+1))-max(lo, float64(i)))
	}
	return best
}

// A later change to either number has to move this claim with it.
//
// Where the sidebar's three list lines stand, the second band holds a whole
// device pixel at no size. That is the point of it rather than a miss: a line
// carried beside the figure reads as part coverage of the control's own
// colour.
func TestWhatTheKeylineAndTheSecondBandLand(t *testing.T) {
	const keyline = 19.0
	lead := (gridUnits - keyline) / 2
	reach := map[int]float64{24: 0.900, 20: 1.000, 16: 0.793}
	lands := map[int]bool{24: false, 20: true, 16: false}
	for _, edge := range []float64{lead, gridUnits - lead - bandUnits} {
		for _, px := range markPx {
			lo := edge*float64(px)/gridUnits - widen(px)/2
			hi := lo + bandPx(px)
			if _, whole := wholePixelIn(lo, hi); whole != lands[px] {
				t.Errorf("the keyline's band at %.1f at %d px: whole device pixel inside = %v, want %v", edge, px, whole, lands[px])
			}
			if got := bestPixelIn(lo, hi); math.Abs(got-reach[px]) > bandTolerance {
				t.Errorf("the keyline's band at %.1f at %d px reaches %.3f of its best pixel, want the stated %.3f", edge, px, got, reach[px])
			}
		}
	}
	for _, px := range markPx {
		w := secondBand*float64(px)/gridUnits + widen(px)
		if w >= bandPx(px) {
			t.Errorf("the second band is %.2f px at %d dp, which is the first band's own %.2f or more", w, px, bandPx(px))
		}
		for _, b := range markBands["sidebar-left@darwin"] {
			if b.width != secondBand {
				continue
			}
			lo := b.lead*float64(px)/gridUnits - widen(px)/2
			if _, whole := wholePixelIn(lo, lo+w); whole {
				t.Errorf("%s holds a whole device pixel at %d dp, where the second band is drawn to hold none", b.what, px)
			}
		}
	}
}
