package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/components/gallery/inventory"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/theme/tokens"
)

// The dump is a diagnostic and never a comparison: the page is far taller than
// a stored golden should be, and looking at it whole is a review step, not a
// test.
var dumpDir = flag.String("gallery.dump", "", "write the everything page to this directory as PNG tiles")

// The width is wide enough that the shell's three columns and the pricing
// tiers are not squeezed into a shape no window would show them in.
const pageWidth = 900

// The whole page is past what a headless window will allocate in one piece, so
// the dump comes out in tiles. The bound is set well clear of every group: a
// group that crosses it is stored as two files, and a group a few pixels under
// it is re-cut the day a section grows by a row.
const tileHeight = 8000

// Two things differ from the running gallery, both so that the same bytes come
// out on any machine: the shaper resolves no system fonts, and the icon set is
// pinned to one platform rather than taken from the host.
func testInventory(t *testing.T) *inventory.Inventory {
	t.Helper()
	return inventory.NewForOS(tokens.DefaultTypography.DeterministicShaper(), "darwin")
}

// The state has no window behind it: it is enough for the inventory pages and
// the sidebar, and nothing for the per-family pages, whose live components
// newGallery builds against a real window.
func testGallery(t *testing.T) *gallery {
	t.Helper()
	g := &gallery{shaper: tokens.DefaultTypography.DeterministicShaper(), drag: newDragDemo(), textSizeLists: newTextSizeLists(), sliders: newSliderDemo()}
	g.nav = make([]widget.Clickable, len(pageNames))
	g.scrollSt = make([]*list.State, len(pageNames))
	for i := range g.scrollSt {
		g.scrollSt[i] = list.NewState()
	}
	g.inv = testInventory(t)
	return g
}

type scheme struct {
	name   string
	colors tokens.PlatformColors
}

func schemes() []scheme {
	return []scheme{
		{"light", tokens.PlatformLight},
		{"dark", tokens.PlatformDark},
	}
}

// A group is the unit because a family that stopped rendering shows up in its
// group's image whether or not anyone thought to name it in a test.
func TestGroupGoldens(t *testing.T) {
	for _, sc := range schemes() {
		sc := sc
		inv := testInventory(t)
		for _, grp := range inv.Groups(sc.colors) {
			grp := grp
			name := fmt.Sprintf("%s-%s", groupSlug(grp.Name), sc.name)
			t.Run(name, func(t *testing.T) {
				w := inventory.Column(inv.GroupItems(sc.colors, grp))
				total := measure(sc.colors, w, pageWidth, 1<<20)
				// A group taller than one capture is stored in tiles
				// rather than cropped: a family that fell off the
				// bottom would be a family no image covers.
				for y, n := 0, 0; y < total.Y; y, n = y+tileHeight, n+1 {
					size := image.Pt(pageWidth, min(tileHeight, total.Y-y))
					tile := name
					if total.Y > tileHeight {
						tile = fmt.Sprintf("%s-%d", name, n)
					}
					golden.Render(t, tile, size, onBackground(sc.colors, shiftUp(w, y)))
				}
			})
		}
	}
}

// This test is the cheap standing check that the page still assembles, and it
// runs where no GPU does.
func TestEverythingRenders(t *testing.T) {
	for _, sc := range schemes() {
		inv := testInventory(t)
		var items []layout.Widget
		groups := inv.Groups(sc.colors)
		if len(groups) != 4 {
			t.Fatalf("%s: %d groups, want 4", sc.name, len(groups))
		}
		sections := 0
		for _, grp := range groups {
			if len(grp.Sections) == 0 {
				t.Errorf("%s: group %q is empty", sc.name, grp.Name)
			}
			sections += len(grp.Sections)
			items = append(items, inv.GroupItems(sc.colors, grp)...)
		}
		if sections < 30 {
			t.Errorf("%s: %d sections, want the whole published surface", sc.name, sections)
		}
		size := measure(sc.colors, inventory.Column(items), pageWidth, 1<<20)
		if size.Y < 4000 {
			t.Errorf("%s: page measured %d tall, want the whole inventory", sc.name, size.Y)
		}
	}
}

// A nav slot that outran its slice, or a page constant that no longer names
// the page it used to, is a panic here and not a crash on someone's first
// click. The per-family pages are left out because their state belongs to the
// live components newGallery builds against a window, which a test has none
// of.
func TestFrameDraws(t *testing.T) {
	g := testGallery(t)

	context := func() layout.Context {
		return layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1100, 800)),
			Ops:         new(op.Ops),
		}
	}
	for _, dark := range []bool{false, true} {
		g.dark = dark
		for page := range pageNames {
			g.page = page
			if d := g.sidebar(context()); d.Size.X == 0 {
				t.Errorf("page %q: the sidebar drew nothing", pageNames[page])
			}
		}
		for _, page := range []int{pageEverything, pagePatterns, pageMarkdown, pageDragDrop, pageTextSize, pageSlider} {
			g.page = page
			if d := g.frame(context()); d.Size.X == 0 {
				t.Errorf("page %q drew nothing", pageNames[page])
			}
		}
	}
}

// Two sections sharing a name would share a file, and the second would
// silently overwrite the first.
func TestSectionNamesUnique(t *testing.T) {
	inv := testInventory(t)
	seen := map[string]bool{}
	for _, grp := range inv.Groups(tokens.PlatformLight) {
		for _, s := range grp.Sections {
			if s.Name == "" {
				t.Errorf("group %q: a section has no name", grp.Name)
			}
			if s.Title == "" {
				t.Errorf("section %q has no title", s.Name)
			}
			if seen[s.Name] {
				t.Errorf("section name %q is used twice", s.Name)
			}
			seen[s.Name] = true
		}
	}
}

// It skips unless -gallery.dump names a directory.
func TestEverythingDump(t *testing.T) {
	if *dumpDir == "" {
		t.Skip("gallery: pass -gallery.dump=DIR to write the page out")
	}
	if err := os.MkdirAll(*dumpDir, 0o755); err != nil {
		t.Fatalf("gallery: %v", err)
	}
	for _, sc := range schemes() {
		g := testGallery(t)
		g.dark = sc.name == "dark"
		// The banner leads, exactly as it does in the window: a review of
		// the page has to see the switch the page is judged with, or it
		// reports the page as having no way to change scheme.
		items := []layout.Widget{g.pageBanner(sc.colors, "Everything",
			"Every published family in one column, in the current theme.")}
		items = append(items, g.inv.Items(sc.colors)...)
		w := inventory.Column(items)
		total := measure(sc.colors, w, pageWidth, 1<<20)
		for y, n := 0, 0; y < total.Y; y, n = y+tileHeight, n+1 {
			h := min(tileHeight, total.Y-y)
			shifted := shiftUp(w, y)
			img := golden.Capture(t, image.Pt(pageWidth, h), onBackground(sc.colors, shifted))
			path := filepath.Join(*dumpDir, fmt.Sprintf("everything-%s-%d.png", sc.name, n))
			if err := golden.Save(path, img); err != nil {
				t.Fatalf("gallery: save %s: %v", path, err)
			}
			t.Logf("wrote %s", path)
		}
	}
}

// The window plane goes under w, so a captured image shows what the page shows
// rather than whatever the framebuffer held.
func onBackground(c tokens.PlatformColors, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, c.WindowBackground, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return golden.OnWindow(c, w)(gtx)
	}
}

func shiftUp(w layout.Widget, dy int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
		defer op.Offset(image.Pt(0, -dy)).Push(gtx.Ops).Pop()
		gtx.Constraints.Min.Y = 0
		gtx.Constraints.Max.Y = 1 << 20
		w(gtx)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
}

// The text is told the fill the capture paints, so it measures at the stem
// weight it draws at.
func measure(c tokens.PlatformColors, w layout.Widget, width, maxHeight int) image.Point {
	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(width, 1<<20)},
		Ops:         &ops,
	}
	h := golden.OnWindow(c, w)(gtx).Size.Y
	return image.Pt(width, min(max(h, 1), maxHeight))
}

func groupSlug(name string) string {
	out := make([]rune, 0, len(name))
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			out = append(out, r+('a'-'A'))
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
		default:
			out = append(out, '-')
		}
	}
	return string(out)
}
