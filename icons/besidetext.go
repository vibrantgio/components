package icons

import (
	"math"

	"gioui.org/layout"
)

// Both fields are fractions of the height of the text's capitals. Centre is
// the distance from the middle of the cap band to the middle of what the
// symbol covers, positive downward.
type BesideText struct {
	Height, Centre float32
}

// One row of the reference, in points: the text size, the measured cap height
// at that size, the height that the symbol covers, and how far the symbol
// reaches above the cap line and below the baseline.
type besideTextRow struct {
	pt, cap, height, above, below float32
}

// MEASURED, sf-symbols-vs-cap-band.txt in the macOS reference (macOS 26.5.2),
// read off an 8x supersampled offscreen bitmap.
//
// The reference also measures the bare cross. The set has no bare cross:
// XmarkCircle is a disc with a cross knocked out of it, a different symbol, so
// it takes the keyline's size.
var besideTextRows = map[Name][]besideTextRow{
	Plus: {
		{11, 7.875, 9.000, 0.625, 0.500},
		{13, 9.250, 10.500, 0.750, 0.500},
		{15, 10.625, 12.125, 0.500, 1.000},
	},
	Check: {
		{11, 7.875, 9.500, 0.625, 1.000},
		{13, 9.250, 11.000, 0.750, 1.000},
		{15, 10.625, 12.500, 0.875, 1.000},
	},
	MagnifyingGlass: {
		{11, 7.875, 11.000, 1.625, 1.500},
		{13, 9.250, 12.875, 2.125, 1.500},
		{15, 10.625, 14.500, 1.875, 2.000},
	},
}

// ok is false for a mark that the reference does not hold.
//
// DERIVED: at a size that the reference does not hold, the fractions of the
// nearest measured size apply, so the symbol scales with the text's cap
// height. A size halfway between two measured sizes takes the smaller.
func MeasureBesideText(name Name, sizePt float32) (m BesideText, ok bool) {
	rows := besideTextRows[name]
	if len(rows) == 0 {
		return BesideText{}, false
	}
	best := rows[0]
	for _, r := range rows[1:] {
		if math.Abs(float64(r.pt-sizePt)) < math.Abs(float64(best.pt-sizePt)) {
			best = r
		}
	}
	return BesideText{
		Height: best.height / best.cap,
		Centre: (best.below - best.above) / 2 / best.cap,
	}, true
}

// The extents are in grid units, and the mark files state them as their
// contracts. Each extent stands centred in the square to a tenth of a unit.
var drawnExtentUnits = map[Name]float64{
	Plus:            19.0,
	Check:           12.19,
	MagnifyingGlass: MagnifyingGlassDrawingSize * gridUnits,
}

// The height is the drawing's extent on the grid, scaled, and the band's whole
// widening, half of it past each edge. ok is false for a mark whose extent the
// set does not state.
func DrawnHeightPx(gtx layout.Context, name Name, sizePx int) (float32, bool) {
	units, ok := drawnExtentUnits[name]
	if !ok {
		return 0, false
	}
	w := float64(widening(gtx.Metric.PxPerDp, sizePx)) / 1000
	return float32(units*float64(sizePx)/gridUnits + w), true
}

// In device pixels. Half of the widening reaches past each edge of the
// drawing.
func WideningPx(gtx layout.Context, sizePx int) float32 {
	return float32(widening(gtx.Metric.PxPerDp, sizePx)) / 1000
}
