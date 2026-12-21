package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/layout"

	"github.com/vibrantgio/components/golden"
)

// The size holds the slider page's grid with its margin.
var sliderGridSize = image.Pt(904, 176)

// The size holds the banner and the grid.
var sliderPageSize = image.Pt(920, 300)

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
			golden.Compare(t, name, img)
		})
	}
}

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
