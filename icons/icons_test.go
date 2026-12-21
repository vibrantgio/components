package icons_test

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/components/icons"
)

var (
	white = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	black = color.NRGBA{A: 0xff}
)

func TestPlatformDrawingAnswersFirst(t *testing.T) {
	got, ok := icons.New("darwin").Resolve(icons.SidebarLeft)
	if !ok {
		t.Fatalf("%q does not resolve on darwin", icons.SidebarLeft)
	}
	if want := "sidebar-left@darwin"; got != want {
		t.Errorf("resolved to %q, want %q", got, want)
	}
}

func TestFallbackAnswersWhereThereIsNoPlatformDrawing(t *testing.T) {
	for _, goos := range []string{"windows", "linux", "freebsd", "js"} {
		got, ok := icons.New(goos).Resolve(icons.SidebarLeft)
		if !ok {
			t.Errorf("%s: %q does not resolve", goos, icons.SidebarLeft)
			continue
		}
		if want := string(icons.SidebarLeft); got != want {
			t.Errorf("%s: resolved to %q, want %q", goos, got, want)
		}
	}
}

func TestTheSetResolvesForTheRunningSystem(t *testing.T) {
	if !icons.Has(icons.SidebarLeft) {
		t.Fatalf("%q does not resolve on %s", icons.SidebarLeft, runtime.GOOS)
	}
	if icons.Mark(icons.SidebarLeft) == nil {
		t.Fatalf("no painter for %q on %s", icons.SidebarLeft, runtime.GOOS)
	}
	got, _ := icons.Resolve(icons.SidebarLeft)
	want, _ := icons.New(runtime.GOOS).Resolve(icons.SidebarLeft)
	if got != want {
		t.Errorf("resolved to %q, want %q", got, want)
	}
	if len(icons.Names()) == 0 {
		t.Error("the set is empty")
	}
}

func TestUnknownNameHasNoMark(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		s := icons.New(goos)
		if s.Has("no-such-mark") {
			t.Errorf("%s: Has reports a mark that was never drawn", goos)
		}
		if s.Mark("no-such-mark") != nil {
			t.Errorf("%s: Mark returned a painter for a mark that was never drawn", goos)
		}
	}
}

func TestNamesListEachMarkOnce(t *testing.T) {
	got := icons.New("darwin").Names()
	want := []icons.Name{icons.ArrowClockwise, icons.Check, icons.ChevronDown, icons.ChevronLeft, icons.ChevronPair, icons.ChevronRight, icons.Document, icons.Folder, icons.FolderPlus, icons.MagnifyingGlass, icons.Minus, icons.Plus, icons.SidebarLeft, icons.SquareAndArrowUp, icons.XmarkCircle}
	if len(got) != len(want) {
		t.Fatalf("names = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("names = %v, want %v", got, want)
		}
	}
}

func TestRegisterFillsRegistry(t *testing.T) {
	r := icon.New()
	icons.Register(r)

	for _, key := range []string{"sidebar-left", "sidebar-left@darwin"} {
		got, ok := r.Icon(key)
		if !ok {
			t.Errorf("%q missing from the registry", key)
			continue
		}
		if got.Kind() != icon.KindSVG {
			t.Errorf("%q registered as kind %v, want KindSVG", key, got.Kind())
		}
		if got.SVG() == nil {
			t.Errorf("%q registered without a drawing", key)
		}
	}
}

// A drawing is resized in place while its ops are built, and two owners
// resizing one drawing would fight.
func TestRegistriesDoNotShareDrawings(t *testing.T) {
	a, b := icon.New(), icon.New()
	icons.Register(a)
	icons.Register(b)

	x, _ := a.Icon("sidebar-left")
	y, _ := b.Icon("sidebar-left")
	if x.SVG() == y.SVG() {
		t.Error("two registries were handed the same drawing")
	}
}

// The second pass renders from ops built during the first, in a later frame
// with a different op list, which is the case the cache exists for.
func TestMarkRendersAtEverySizeItIsDrawnAt(t *testing.T) {
	set := icons.New("darwin")
	for _, name := range set.Names() {
		mark := set.Mark(name)
		if mark == nil {
			t.Fatalf("no painter for %q", name)
		}
		first := map[int]int{}
		for pass := range 2 {
			for _, px := range []int{16, 20, 24} {
				img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
				covered := painted(img)
				if covered == 0 {
					t.Errorf("%q, %d px, pass %d: nothing was drawn", name, px, pass)
				}
				if covered == px*px {
					t.Errorf("%q, %d px, pass %d: the whole square was covered, so the drawing is not a mark", name, px, pass)
				}
				if pass == 0 {
					first[px] = covered
					continue
				}
				if covered != first[px] {
					t.Errorf("%q, %d px: replaying the built drawing covered %d pixels, and building it covered %d", name, px, covered, first[px])
				}
			}
		}
	}
}

// A mark drawn differently moves its entry with it, which is the point: the
// set may not quietly lose weight.
func TestEveryMarkComesOutAtTheStrengthItsBandGives(t *testing.T) {
	// A shade this near the colour asked for is that colour: 0x14 of 0xff is
	// under a hundredth of the light a white surface gives back.
	const solid = 0x14

	// A control's mark is not a symbol filling the mark box: the chevron pair
	// is drawn at its MEASURED eight by eleven, which the library draws at 24
	// dp and nowhere else, and eight units of a 24-unit grid cannot hold a
	// whole device pixel at 16 or 20.
	oneSize := map[icons.Name]bool{icons.ChevronPair: true}

	// What each mark reaches where the band lands no whole device pixel, read
	// off the render.
	//
	// The diagonals are phase, not weight: a 45-degree band covers a whole
	// device pixel only where a pixel's own centre lies on its centre line.
	// The xmark-circle mark carries no band at all, so it arrives at the
	// colour at every size.
	reaches := map[icons.Name]map[int]int{
		icons.Check:           {16: 0x80, 20: 0x5d},
		icons.ChevronDown:     {20: 0x38},
		icons.ChevronLeft:     {16: 0x5f, 20: 0x55},
		icons.ChevronPair:     {24: 0x2c},
		icons.ChevronRight:    {16: 0x5f, 20: 0x58},
		icons.Document:        {16: 0x5a},
		icons.MagnifyingGlass: {16: 0x48},
		icons.SidebarLeft:     {16: 0x45, 20: 0x46},
	}

	set := icons.New("darwin")
	for _, name := range set.Names() {
		mark := set.Mark(name)
		if mark == nil {
			t.Fatalf("no painter for %q", name)
		}
		sizes := []int{16, 20, 24}
		if oneSize[name] {
			sizes = []int{24}
		}
		for _, px := range sizes {
			img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
			darkest := 0xff
			for y := range px {
				for x := range px {
					if v := int(img.RGBAAt(x, y).R); v < darkest {
						darkest = v
					}
				}
			}
			want := solid
			if m, ok := reaches[name]; ok {
				if v, ok := m[px]; ok {
					want = v
				}
			}
			// One 255th of slack: the rasterizer rounds, and the readings
			// above are what it rounded to.
			if darkest > want+1 {
				t.Errorf("%q at %d px: the darkest pixel came out at %#02x, and this mark's own bands reach %#02x — it has lost weight",
					name, px, darkest, want)
			}
		}
	}
}

func TestMarkTakesTheColourItIsGiven(t *testing.T) {
	mark := icons.New("windows").Mark(icons.SidebarLeft)
	if mark == nil {
		t.Fatal("no painter for the sidebar")
	}
	const px = 24
	red := color.NRGBA{R: 0xff, A: 0xff}
	img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, red) })

	// A curve's outermost pixels are barely tinted, so how much colour a pixel
	// carries is not the test; that the colour is the right one is.
	var seen, solid int
	for y := range px {
		for x := range px {
			c := img.RGBAAt(x, y)
			if c.R == 0xff && c.G == 0xff && c.B == 0xff {
				continue
			}
			seen++
			if c.G != c.B || c.R < c.G {
				t.Fatalf("pixel at %d,%d is %v, not a shade of the colour asked for", x, y, c)
			}
			if c.G < 0x40 {
				solid++
			}
		}
	}
	if seen == 0 {
		t.Error("nothing was drawn")
	}
	if solid == 0 {
		t.Error("no pixel took the colour at full strength")
	}
}

// At 24 px one grid unit is one pixel: the bar spans x 5.25 to 8.25 and y 7.5
// to 9.
var listLine = image.Pt(6, 8)

func TestPlatformDrawingsDifferOnScreen(t *testing.T) {
	const px = 24
	shot := func(goos string) color.RGBA {
		mark := icons.New(goos).Mark(icons.SidebarLeft)
		if mark == nil {
			t.Fatalf("%s: no painter for the sidebar", goos)
		}
		img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
		return img.RGBAAt(listLine.X, listLine.Y)
	}

	if c := shot("windows"); c.R != 0xff || c.G != 0xff || c.B != 0xff {
		t.Errorf("the fallback pane has something where the list lines would be: %v", c)
	}
	if c := shot("darwin"); c.R == 0xff && c.G == 0xff && c.B == 0xff {
		t.Error("the drawing for macOS is missing its list lines")
	}
}

func TestFaintElementStaysFaint(t *testing.T) {
	const px = 24
	mark := icons.New("darwin").Mark(icons.SidebarLeft)
	if mark == nil {
		t.Fatal("no painter for the sidebar")
	}
	img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })

	line := img.RGBAAt(listLine.X, listLine.Y)
	if line.R != line.G || line.G != line.B {
		t.Fatalf("the faint list line is not a shade of the colour asked for: %v", line)
	}
	if line.R < 0x50 || line.R > 0xe0 {
		t.Errorf("the faint list line came out at %d, which is neither faint nor absent", line.R)
	}
}

// The drawing behind a name is resized in place, so two sizes in one frame
// would fight over it if they shared one.
func TestOneMarkAtTwoSizesInOneFrame(t *testing.T) {
	mark := icons.New("darwin").Mark(icons.SidebarLeft)
	if mark == nil {
		t.Fatal("no painter for the sidebar")
	}
	const big, small = 24, 16
	size := image.Pt(big+small, big)
	img := golden.Capture(t, size, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, white)
		mark(gtx, big, black)
		off := op.Offset(image.Pt(big, 0)).Push(gtx.Ops)
		mark(gtx, small, black)
		off.Pop()
		return layout.Dimensions{Size: size}
	})

	left := painted(img.SubImage(image.Rect(0, 0, big, big)).(*image.RGBA))
	right := painted(img.SubImage(image.Rect(big, 0, big+small, small)).(*image.RGBA))
	if left == 0 {
		t.Error("the larger drawing is missing")
	}
	if right == 0 {
		t.Error("the smaller drawing is missing")
	}
	if left <= right {
		t.Errorf("the larger drawing covers %d pixels and the smaller %d, so they did not keep their own sizes", left, right)
	}
}

func shoot(t *testing.T, px int, draw func(gtx layout.Context)) *image.RGBA {
	t.Helper()
	size := image.Pt(px, px)
	return golden.Capture(t, size, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, white)
		draw(gtx)
		return layout.Dimensions{Size: size}
	})
}

func painted(img *image.RGBA) int {
	var n int
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R != 0xff || c.G != 0xff || c.B != 0xff {
				n++
			}
		}
	}
	return n
}

// The lens's centre is read off the pixels the only way a raster offers it:
// the lens's leftmost pixel stands on the row through its centre, and its
// topmost pixel on the column through it. A drawing that moved the lens would
// move both, and a field aligning the mark on a field's centre row would put
// the symbol high or low without anything else noticing.
func TestMagnifyingGlassMarkIsDrawnWhereAFieldExpectsIt(t *testing.T) {
	mark := icons.New("darwin").Mark(icons.MagnifyingGlass)
	if mark == nil {
		t.Fatal("the set carries no magnifying-glass mark")
	}
	for _, px := range []int{16, 20, 24} {
		img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
		drawn := drawnBounds(img)
		want := image.Rect(
			int(icons.MagnifyingGlassDrawingOrigin*float64(px)),
			int(icons.MagnifyingGlassDrawingOrigin*float64(px)),
			int((icons.MagnifyingGlassDrawingOrigin+icons.MagnifyingGlassDrawingSize)*float64(px)+0.999),
			int((icons.MagnifyingGlassDrawingOrigin+icons.MagnifyingGlassDrawingSize)*float64(px)+0.999),
		)
		if drawn != want {
			t.Errorf("at %d px the drawing covered %v and the allowance it is authored to fill is %v", px, drawn, want)
		}
		centre := icons.MagnifyingGlassLensCentre * float64(px)
		if row := leftmostDrawnRow(img); !within(float64(row)+0.5, centre, 1) {
			t.Errorf("at %d px the lens's leftmost pixel is on row %d, and its centre is stated at %.2f", px, row, centre)
		}
		if col := topmostDrawnColumn(img); !within(float64(col)+0.5, centre, 1) {
			t.Errorf("at %d px the lens's topmost pixel is in column %d, and its centre is stated at %.2f", px, col, centre)
		}
	}
}

// The field places the mark by the disc and not by the square, because the
// clearance the platform leaves past it is measured to the disc's own last
// pixel. A mark that filled its disc solid would still land the bounds, so the
// knockout is read too.
func TestXmarkCircleMarkIsDrawnWhereAFieldExpectsIt(t *testing.T) {
	mark := icons.New("darwin").Mark(icons.XmarkCircle)
	if mark == nil {
		t.Fatal("the set carries no xmark-circle mark")
	}
	for _, px := range []int{16, 20, 24} {
		img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
		drawn := drawnBounds(img)
		want := image.Rect(
			int(icons.XmarkCircleDiscOrigin*float64(px)),
			int(icons.XmarkCircleDiscOrigin*float64(px)),
			int((icons.XmarkCircleDiscOrigin+icons.XmarkCircleDiscSize)*float64(px)+0.999),
			int((icons.XmarkCircleDiscOrigin+icons.XmarkCircleDiscSize)*float64(px)+0.999),
		)
		if drawn != want {
			t.Errorf("at %d px the disc covered %v and the allowance it is authored to fill is %v", px, drawn, want)
		}
		// At 24 dp the arms are 1.18 px across and the crossing is the one
		// place a whole pixel stands inside them.
		mid := px / 2
		if px == 24 {
			if c := img.RGBAAt(mid, mid); c.R < 0xf0 {
				t.Errorf("at %d px the crossing reads %#02x, and the cross is knocked out to the surface under the mark", px, c.R)
			}
		}
		if c := img.RGBAAt(0, mid); c.R != 0xff {
			t.Errorf("at %d px the square's leading edge reads %#02x on the mark's centre row, and the disc does not reach it", px, c.R)
		}
	}
}

func drawnBounds(img *image.RGBA) image.Rectangle {
	out := image.Rectangle{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R == 0xff && c.G == 0xff && c.B == 0xff {
				continue
			}
			p := image.Rect(x, y, x+1, y+1)
			if out.Empty() {
				out = p
				continue
			}
			out = out.Union(p)
		}
	}
	return out
}

// On a magnifier the darkest pixel of the drawing's leading column is the
// lens's left extreme.
func leftmostDrawnRow(img *image.RGBA) int {
	b := img.Bounds()
	x := drawnBounds(img).Min.X
	row, darkest := b.Min.Y, 0x100
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if v := int(img.RGBAAt(x, y).R); v < darkest {
			row, darkest = y, v
		}
	}
	return row
}

// On a magnifier the darkest pixel of the drawing's top row is the lens's top
// extreme.
func topmostDrawnColumn(img *image.RGBA) int {
	b := img.Bounds()
	y := drawnBounds(img).Min.Y
	col, darkest := b.Min.X, 0x100
	for x := b.Min.X; x < b.Max.X; x++ {
		if v := int(img.RGBAAt(x, y).R); v < darkest {
			col, darkest = x, v
		}
	}
	return col
}

// got is a pixel's own centre, so a lens centred on a pixel boundary is within
// a pixel of either neighbour.
func within(got, want, slack float64) bool {
	d := got - want
	return d <= slack && -d <= slack
}

// The sizes the library draws icons at.
var sidebarPx = []int{16, 20, 24}

// The reading is taken from the drawing that serves every platform.
// TestTheMacDrawingIsTheSamePane holds the macOS drawing to the same pane,
// which is why the list lines do not have to be read around here.
//
// Coverage is linearised before it is read, because Gio mixes the mark into
// the surface in linear light and the capture stores the result encoded.
func TestSidebarLeftMarkKeepsTheMeasuredPane(t *testing.T) {
	const (
		paneTrailing = icons.SidebarLeftPaneLeading + icons.SidebarLeftPaneWidth
		paneBottom   = icons.SidebarLeftPaneTop + icons.SidebarLeftPaneHeight
		// The square's own centre stands inside the pane on both axes: below
		// the top corners and above the bottom ones, and in the trailing
		// column clear of the seam.
		paneMiddle = 0.5
	)
	mark := icons.New("windows").Mark(icons.SidebarLeft)
	if mark == nil {
		t.Fatal("no painter for the sidebar")
	}
	for _, px := range sidebarPx {
		img := shoot(t, px, func(gtx layout.Context) { mark(gtx, px, black) })
		cov := coverage(img)

		// The row runs below the top corners and above the bottom ones, so it
		// crosses the two sides and the seam and nothing else.
		rows := runs(cov.row(at(px, paneMiddle)))
		if len(rows) != 3 {
			t.Fatalf("%d px: a row through the pane crossed %d bands, want the two sides and the seam", px, len(rows))
		}
		checkBand(t, px, "the leading side", rows[0], icons.SidebarLeftPaneLeading)
		checkBand(t, px, "the seam", rows[1], icons.SidebarLeftSeamLeading)
		checkBand(t, px, "the trailing side", rows[2], paneTrailing-icons.SidebarLeftBand)

		// A column through the pane's trailing half crosses neither the seam
		// nor the list lines.
		cols := runs(cov.col(at(px, paneMiddle)))
		if len(cols) != 2 {
			t.Fatalf("%d px: a column through the pane crossed %d bands, want the top and the bottom", px, len(cols))
		}
		checkBand(t, px, "the top", cols[0], icons.SidebarLeftPaneTop)
		checkBand(t, px, "the bottom", cols[1], paneBottom-icons.SidebarLeftBand)
	}
}

// The pane, the band and the seam are one figure on both drawings, so a
// control swapping platforms swaps no geometry.
func TestTheMacDrawingIsTheSamePane(t *testing.T) {
	fallback := icons.New("windows").Mark(icons.SidebarLeft)
	mac := icons.New("darwin").Mark(icons.SidebarLeft)
	if fallback == nil || mac == nil {
		t.Fatal("no painter for the sidebar")
	}
	for _, px := range sidebarPx {
		a := shoot(t, px, func(gtx layout.Context) { fallback(gtx, px, black) })
		b := shoot(t, px, func(gtx layout.Context) { mac(gtx, px, black) })
		// The leading column is the only place the two drawings are allowed to
		// differ.
		lo := at(px, icons.SidebarLeftPaneLeading+icons.SidebarLeftBand)
		hi := at(px, icons.SidebarLeftSeamLeading) + 1
		for y := range px {
			for x := range px {
				if x >= lo && x < hi {
					continue
				}
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					t.Fatalf("%d px: the two drawings differ at %d,%d, outside the leading column",
						px, x, y)
				}
			}
		}
	}
}

// Truncating is what puts the square's centre on the pixel that straddles it
// at every size the set is drawn at.
func at(px int, fraction float64) int { return int(fraction * float64(px)) }

// lead is a fraction of the mark's square.
//
// A run of ONE covered pixel pins its width and nothing else: a band can fall
// entirely inside a single device pixel. Such a run is held to its width and
// to both edges lying within the pixel, which is all the raster offers.
func checkBand(t *testing.T, px int, what string, r run, lead float64) {
	t.Helper()
	// A band's edges land on eighths of a pixel at these sizes, and the
	// rasterizer's own rounding is well inside that.
	const tolerance = 0.03
	w := widen(px)
	want := struct{ lead, trail, width float64 }{
		lead:  lead*float64(px) - w/2,
		trail: (lead+icons.SidebarLeftBand)*float64(px) + w/2,
		width: bandPx(px),
	}
	if math.Abs(r.width-want.width) > tolerance {
		t.Errorf("%d px: %s covers %.3f px, want %.3f — the band is not the set's weight",
			px, what, r.width, want.width)
	}
	if r.n == 1 {
		lo, hi := float64(r.first), float64(r.first+1)
		if want.lead < lo-tolerance || want.trail > hi+tolerance {
			t.Errorf("%d px: %s covers pixel %d alone, and the band stated at %.3f to %.3f does not fit inside it",
				px, what, r.first, want.lead, want.trail)
		}
		return
	}
	if math.Abs(r.lead-want.lead) > tolerance {
		t.Errorf("%d px: %s starts at %.3f px, want %.3f", px, what, r.lead, want.lead)
	}
	if math.Abs(r.trail-want.trail) > tolerance {
		t.Errorf("%d px: %s ends at %.3f px, want %.3f", px, what, r.trail, want.trail)
	}
}

// Its ends are in pixels from the line's origin.
type run struct {
	lead, trail, width float64
	first, n           int
}

func runs(line []float64) []run {
	var out []run
	for i := 0; i < len(line); i++ {
		if line[i] <= 0 {
			continue
		}
		j := i
		var sum float64
		for j < len(line) && line[j] > 0 {
			sum += line[j]
			j++
		}
		out = append(out, run{
			lead:  float64(i) + 1 - line[i],
			trail: float64(j-1) + line[j-1],
			width: sum,
			first: i,
			n:     j - i,
		})
		i = j
	}
	return out
}

// A mark drawn in black on white, read as the share of each pixel the mark
// covers.
type plane struct {
	v    []float64
	size int
}

func (p plane) row(y int) []float64 { return p.v[y*p.size : (y+1)*p.size] }

func (p plane) col(x int) []float64 {
	out := make([]float64, p.size)
	for y := range out {
		out[y] = p.v[y*p.size+x]
	}
	return out
}

// Each channel is linearised first: the rasterizer mixes the mark into the
// surface in linear light and the capture stores the result encoded.
func coverage(img *image.RGBA) plane {
	b := img.Bounds()
	p := plane{size: b.Dx(), v: make([]float64, b.Dx()*b.Dy())}
	for y := range b.Dy() {
		for x := range b.Dx() {
			p.v[y*p.size+x] = 1 - linear(img.RGBAAt(b.Min.X+x, b.Min.Y+y).R)
		}
	}
	return p
}

func linear(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
