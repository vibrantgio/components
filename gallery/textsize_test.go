package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/list"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// textSizeNames name the goldens of the text sizes the page shows.
var textSizeNames = [len(textSizeShown)]string{"smallest", "platform", "largest"}

// textSizePageSize is the size the whole page is written out at for a look
// with fresh eyes: the banner and the three lists with the page's margin.
var textSizePageSize = image.Pt(920, 500)

// TestContentListTextSizeGoldens stores the content list at the smallest, the
// platform's and the largest text size, in both schemes. Every row has one
// height at each text size, and the selected row's fill spans that height.
func TestContentListTextSizeGoldens(t *testing.T) {
	for _, sc := range schemes() {
		for i, size := range textSizeShown {
			name := "textsize-content-list-" + textSizeNames[i] + "-" + sc.name
			t.Run(name, func(t *testing.T) {
				g := testGallery(t)
				st := list.NewState()
				gtx := layout.Context{Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
				st.SetContentRows(tokens.Comfortable, size)
				rowH := st.ContentRowHeight(gtx.Metric)
				w := int(textSizeListW)
				capture := image.Pt(w, contentListHeight(gtx))
				img := golden.Capture(t, capture, func(gtx layout.Context) layout.Dimensions {
					return g.contentList(gtx, sc.colors, st, size)
				})
				plane := sc.colors.WindowBackground
				sel := vgcolor.Flatten(sc.colors.ContentListSelection, plane)
				// Read down the last column, past every row's text: the
				// selected row's fill runs from rowH to 2·rowH, and the
				// plane is above and below it.
				x := w - 1
				for y := range capture.Y {
					want := plane
					if y >= contentListSelected*rowH && y < (contentListSelected+1)*rowH {
						want = sel
					}
					if px := img.RGBAAt(x, y); !sameRGB(px, want) {
						t.Fatalf("pixel (%d, %d) = %v, want %v: the selected row is rows %d–%d", x, y, px, want, rowH, 2*rowH-1)
					}
				}
				golden.Compare(t, name, img)
			})
		}
	}
}

// TestTextSizePageDump writes the whole page out for a look with fresh eyes.
// It skips unless -gallery.dump names a directory.
func TestTextSizePageDump(t *testing.T) {
	if *dumpDir == "" {
		t.Skip("gallery: pass -gallery.dump=DIR to write the page out")
	}
	if err := os.MkdirAll(*dumpDir, 0o755); err != nil {
		t.Fatalf("gallery: %v", err)
	}
	for _, sc := range schemes() {
		g := testGallery(t)
		g.dark = sc.name == "dark"
		img := golden.Capture(t, textSizePageSize, onBackground(sc.colors, g.pageTextSize))
		path := filepath.Join(*dumpDir, "textsize-"+sc.name+".png")
		if err := golden.Save(path, img); err != nil {
			t.Fatalf("gallery: save %s: %v", path, err)
		}
		t.Logf("wrote %s", path)
	}
}
