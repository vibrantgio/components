package golden

import (
	"image"
	"image/color"
	"math"
)

// These readers are not in a test file because more than one package reads a
// corner the same way. A capture is rendered onto a CLEAR window, so the
// alpha channel of a premultiplied capture IS the rasterizer's coverage, on
// the full 255 steps and in linear light. That makes a capture readable to a
// hundredth of a pixel where the stored macOS reference's own boxes, thirteen
// steps of grey from their sheet, are readable to a tenth. A capture with
// something painted under the shape carries no coverage at all: lay the
// shape out bare when a corner is to be read.

func CoverageRow(img *image.RGBA, y, width int) []float64 {
	c := make([]float64, width)
	for x := range c {
		c[x] = float64(img.RGBAAt(x, y).A) / 255
	}
	return c
}

func LeadingEdge(cov []float64) (float64, bool) {
	for x, v := range cov {
		if v > 0.995 {
			lead := 0.0
			for _, u := range cov[:x] {
				lead += u
			}
			return float64(x) - lead, true
		}
	}
	return 0, false
}

func TrailingEdge(cov []float64) (float64, bool) {
	for x := len(cov) - 1; x >= 0; x-- {
		if cov[x] > 0.995 {
			trail := 0.0
			for _, u := range cov[x+1:] {
				trail += u
			}
			return float64(x+1) + trail, true
		}
	}
	return 0, false
}

// x0 and y0 are the corner's extremes. The edge is the mean over pixel row y,
// not the value at the row's middle: a corner's arc turns fastest in the row
// nearest its extreme, which is the row carrying most of the signal, and
// reading it at one height there is wrong by a tenth of a pixel.
func ArcEdge(y, x0, y0, r float64) float64 {
	const steps = 400
	sum := 0.0
	for k := range steps {
		d := y + (float64(k)+0.5)/steps - y0
		if d >= r {
			sum += x0
			continue
		}
		sum += x0 + r - math.Sqrt(math.Max(0, r*r-(r-d)*(r-d)))
	}
	return sum / steps
}

// The corner's extremes are pinned at (x0, y0). The scan runs one to eight
// pixels at a hundredth of a pixel, which covers every corner this design
// system draws on a control.
func FitCorner(profile map[int]float64, x0, y0 float64) (r, rms float64) {
	rms = math.Inf(1)
	for n := 100; n <= 800; n++ {
		try := float64(n) / 100
		s := 0.0
		for y, e := range profile {
			d := e - ArcEdge(float64(y), x0, y0, try)
			s += d * d
		}
		if got := math.Sqrt(s / float64(len(profile))); got < rms {
			r, rms = try, got
		}
	}
	return r, rms
}

// The coverage from which a column counts as covered by text on an opaque
// capture. MEASURED, save-dialog-light.png, the "File Format:" pop-up: its
// fill begins at x=264, and the title's first covered column, x=276, reads
// #cccccc on the fill #ececec at row 350, 16 % of the way to the text's
// #242424. The column before it reads the fill. MEASURED in the library's
// picker trigger: Roboto at the darker text's stem weight draws a 7 % fringe
// in the column before the title's first 10 % column, so the floor reads the
// same column as the platform's.
const ColumnCoverageFloor = 0.10

// It reads an opaque capture where the text stands on fill, over the columns
// [x0, x1) and the rows [y0, y1], and answers false when no column reaches
// the floor.
func FirstTextColumn(img *image.RGBA, fill color.RGBA, x0, x1, y0, y1 int) (int, bool) {
	dist := func(c color.RGBA) int {
		return abs(int(c.R)-int(fill.R)) + abs(int(c.G)-int(fill.G)) + abs(int(c.B)-int(fill.B))
	}
	text, far := fill, 0
	for y := y0; y <= y1; y++ {
		for x := x0; x < x1; x++ {
			if c := img.RGBAAt(x, y); dist(c) > far {
				text, far = c, dist(c)
			}
		}
	}
	if far == 0 {
		return 0, false
	}
	for x := x0; x < x1; x++ {
		for y := y0; y <= y1; y++ {
			if textCoverage(img.RGBAAt(x, y), fill, text) >= ColumnCoverageFloor {
				return x, true
			}
		}
	}
	return 0, false
}

func textCoverage(c, fill, text color.RGBA) float64 {
	var sum float64
	n := 0
	for _, ch := range [][3]uint8{{c.R, fill.R, text.R}, {c.G, fill.G, text.G}, {c.B, fill.B, text.B}} {
		if ch[1] == ch[2] {
			continue
		}
		sum += (float64(ch[1]) - float64(ch[0])) / (float64(ch[1]) - float64(ch[2]))
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
