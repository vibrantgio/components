package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/layout"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/theme/tokens"
)

// sliderGridSize holds the slider page's grid with its margin.
var sliderGridSize = image.Pt(904, 176)

// sliderPageSize is the size the whole page is written out at for a look
// with fresh eyes: the banner and the grid.
var sliderPageSize = image.Pt(920, 300)

// TestSliderGoldens stores the slider page's grid in both schemes: a slider
// without steps, a slider with steps and the text size slider with its
// symbols, enabled and disabled, with the knob at the high end and in the
// middle. The middle of the text size slider is the platform's text size.
func TestSliderGoldens(t *testing.T) {
	for _, sc := range schemes() {
		name := "slider-" + sc.name
		t.Run(name, func(t *testing.T) {
			g := testGallery(t)
			var dims layout.Dimensions
			img := golden.Capture(t, sliderGridSize, onBackground(sc.colors, func(gtx layout.Context) layout.Dimensions {
				dims = g.sliderGrid(gtx, sc.colors)
				return dims
			}))
			if dims.Size.X > sliderGridSize.X || dims.Size.Y > sliderGridSize.Y {
				t.Errorf("the grid is %v, larger than the golden's %v", dims.Size, sliderGridSize)
			}
			for col := range sliderCols {
				want := tokens.TextSize(0)
				if sliderAtEnd(col) {
					want = tokens.TextSizeLargest
				}
				if got := g.sliders.text[col].Value; got != float32(want.Position()) {
					t.Errorf("column %d: the text size slider's knob is at %v, want %d", col, got, want.Position())
				}
			}
			golden.Compare(t, name, img)
		})
	}
}

// TestSliderPageDump writes the whole page out for a look with fresh eyes.
// It skips unless -gallery.dump names a directory.
func TestSliderPageDump(t *testing.T) {
	if *dumpDir == "" {
		t.Skip("gallery: pass -gallery.dump=DIR to write the page out")
	}
	if err := os.MkdirAll(*dumpDir, 0o755); err != nil {
		t.Fatalf("gallery: %v", err)
	}
	for _, sc := range schemes() {
		g := testGallery(t)
		g.dark = sc.name == "dark"
		img := golden.Capture(t, sliderPageSize, onBackground(sc.colors, g.pageSlider))
		path := filepath.Join(*dumpDir, "slider-"+sc.name+".png")
		if err := golden.Save(path, img); err != nil {
			t.Fatalf("gallery: save %s: %v", path, err)
		}
		t.Logf("wrote %s", path)
	}
}
