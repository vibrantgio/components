package icons

import (
	"embed"
	"fmt"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/svg"
	"github.com/vibrantgio/svg/parser"
)

// Every mark ships in every binary; which one a name resolves to is decided at
// run time, not by build tag. A mark is marks/<name>.svg for every platform or
// marks/<name>.<goos>.svg for one, and every mark carries the plain file.
//
// A mark file draws outlines, not strokes: Gio's clip.Stroke exposes neither
// line cap nor line join. A hole is wound against the contour that contains
// it, because Gio's outline fills by the non-zero rule only. Every contour
// needs a fill attribute, because a path with no fill is skipped.
//
//go:embed marks/*.svg
var marksFS embed.FS

const markDir = "marks"

// A name never contains the separator, so the two halves of a key stay
// separable.
const platformSep = "@"

// The drawing behind a name changes between platforms, and call sites store
// the name, so a name is stable once published.
type Name string

const (
	// The control signals which way it is about to go. The mark never morphs,
	// because a mark that morphs cannot be recognised.
	SidebarLeft Name = "sidebar-left"

	MagnifyingGlass Name = "magnifying-glass"

	XmarkCircle Name = "xmark-circle"

	Plus Name = "plus"

	Minus Name = "minus"

	ArrowClockwise Name = "arrow-clockwise"

	Folder Name = "folder"

	FolderPlus Name = "folder-plus"

	Document Name = "document"

	Check Name = "check"

	ChevronRight Name = "chevron-right"

	ChevronLeft Name = "chevron-left"

	// A pull-down draws it to say its menu of actions opens below the control,
	// which the pair cannot say.
	ChevronDown Name = "chevron-down"

	SquareAndArrowUp Name = "square-and-arrow-up"

	// It says a value can move either way and never which way a menu opens,
	// which is why the platform draws a pair where a control holds one of
	// several values.
	ChevronPair Name = "chevron-pair"
)

// Fractions of the square the mark is drawn in. They are stated rather than
// measured off the parsed file because they are magnifying-glass.svg's
// contract: it draws its lens to the round and curved allowance of 13 units,
// which with the handle puts the drawing from unit 3.9 to unit 20.095 on both
// axes, and centres its lens on unit 10.4.
// TestMagnifyingGlassMarkIsDrawnWhereAFieldExpectsIt holds the drawing to all
// three.
const (
	// From the square's leading and top edge to the drawing's first pixel.
	MagnifyingGlassDrawingOrigin = 3.9 / 24.0
	MagnifyingGlassDrawingSize   = 16.195 / 24.0
	// The point a field aligns on its centre row. The band's widening is spent
	// outward on both edges of every band, so the lens's centre stands where
	// the grid puts it at every size.
	MagnifyingGlassLensCentre = 10.4 / 24.0
)

// It is not MagnifyingGlassDrawingOrigin scaled. Below 24 dp half of the
// band's widening is spent outward on every edge, so the drawing reaches that
// much further leading and higher than the grid puts it. A control placing the
// looking glass by the platform's own measured inset places the drawing's
// first pixel and so has to ask for this.
func MagnifyingGlassDrawingOriginPx(gtx layout.Context, sizePx int) float32 {
	w := float64(widening(gtx.Metric.PxPerDp, sizePx)) / 1000
	return float32(MagnifyingGlassDrawingOrigin*float64(sizePx) - w/2)
}

// A control holding the platform's measured clear space past the symbol
// measures it from the last pixel the symbol covers, which is this.
func MagnifyingGlassDrawingSizePx(gtx layout.Context, sizePx int) float32 {
	w := float64(widening(gtx.Metric.PxPerDp, sizePx)) / 1000
	return float32(MagnifyingGlassDrawingSize*float64(sizePx) + w)
}

// Fractions of the square the mark is drawn in. A control placing the mark by
// the platform's own measured clearance needs where the disc stands inside the
// square, because the square is bigger than the disc and the measurement is
// the disc's. They are xmark-circle.svg's contract: it draws its disc to the
// round and curved allowance of 13 units, centred, from unit 5.5 to unit 18.5.
// TestXmarkCircleMarkIsDrawnWhereAFieldExpectsIt holds the drawing to both.
const (
	// From the square's leading and top edge to the disc's first pixel.
	XmarkCircleDiscOrigin = 5.5 / 24.0
	// The disc's outer extent is the set's round and curved allowance.
	XmarkCircleDiscSize = 13.0 / 24.0
)

// The xmark-circle mark draws a solid figure with another knocked out of it
// and no band at all, so it takes none of the widening the set spends on one
// and both values are the fraction scaled.
func XmarkCircleDiscOriginPx(sizePx int) float32 {
	return float32(XmarkCircleDiscOrigin * float64(sizePx))
}

// A control holding the platform's measured clearance past the mark measures
// it from the last pixel the disc covers, which is this.
func XmarkCircleDiscSizePx(sizePx int) float32 { return float32(XmarkCircleDiscSize * float64(sizePx)) }

// Fractions of the square the mark is drawn in. macOS adds the list lines
// inside the leading column and moves nothing, so the pane, the band and the
// seam are the contract for every drawing behind the name. They are stated
// rather than measured off the parsed file because a reading off a rendered
// mark is checked against them; TestSidebarLeftMarkKeepsTheMeasuredPane holds
// both drawings to all five. The two mark files carry the capture the numbers
// come from and where each band's whole device pixel lands.
const (
	// The pane's leading edge is on the set's square keyline.
	SidebarLeftPaneLeading = 2.5 / 24.0
	SidebarLeftPaneTop     = 4.5 / 24.0
	// A landscape rectangle in the proportion a window with a sidebar has: the
	// width drawn to the keyline and the height to the capture's own 15.12.
	SidebarLeftPaneWidth  = 19.0 / 24.0
	SidebarLeftPaneHeight = 15.0 / 24.0
	// The set's band at 24 dp. Below that the band is drawn at the device
	// width the size's own capture gives and comes out wider than this in
	// units.
	SidebarLeftBand = 1.4 / 24.0
	// The seam leaves the leading column just under half the width of the
	// trailing one: the measured 4.99 against 10.21, one to 2.05 over an inner
	// pane of 16.2.
	SidebarLeftSeamLeading = 8.75 / 24.0
	// SidebarLeftListPeriod is the distance between the centres of two list
	// lines. Both are measured off the same toggle; only the macOS drawing
	// carries them.
	SidebarLeftListBand   = 0.93 / 24.0
	SidebarLeftListPeriod = 2.20 / 24.0
)

// One grid unit is one device pixel at 24 dp. The BAND is not a unit width: it
// is a DEVICE width, read off the platform's own symbol standing at the size
// the mark is drawn at, so the units it comes to move with the size.
//
// MEASURED at 1x in the reference's "What a toolbar control's symbol
// measures", each symbol read against its own drawn plateau, band against
// covered extent:
//
//	a symbol 12.33 px across   1.32 px   the search field's magnifier, in
//	                                     mail-window.png (x 878-890) and
//	                                     voicememos-window.png (x 657-669)
//	a symbol 16 px across      1.40 px   Mail's compose (mail-window.png,
//	                                     x 415-430)
//	a symbol 19.31 px across   1.39 px   Voice Memos' sidebar toggle
//	                                     (voicememos-window.png, x 106-125)
//
// The platform holds one weight across a symbol four times another's size, so
// the band is drawn as the device width each size's own capture gives and not
// as a share of the mark.
const (
	gridUnits = 24.0
	// At 24 dp one unit is one device pixel, so the device width and the unit
	// width are the same number. Every mark's file states its own placements
	// in it.
	bandUnitsAt24 = 1.4
	// From 20 dp up a square mark drawn to the 19-unit keyline covers 15.83 px
	// and more, the size Mail's compose and Voice Memos' sidebar toggle stand
	// at. At 24 dp it is bandUnitsAt24 to the hundredth, so the two meet
	// there.
	bandPxFrom20 = 1.40
	// Below 20 dp a square mark covers under 15.83 px, the size the search
	// field's magnifier stands at. Nothing is captured between 12.33 px and
	// 16, so the set steps at 20 dp rather than running a line between the
	// two.
	bandPxBelow20 = 1.32
)

// Above 24 dp no symbol is captured, and the unit band is what the set falls
// back to, which meets the device rule exactly at 24.
func bandUnits(dp float64) float64 {
	switch {
	case !(dp > 0) || dp >= gridUnits:
		return bandUnitsAt24
	case dp >= 20:
		return bandPxFrom20 * gridUnits / dp
	default:
		return bandPxBelow20 * gridUnits / dp
	}
}

// The result is in thousandths of a device pixel. pxPerDp is the window's own
// scale: the size in POINTS picks the reading and the size in PIXELS is what
// it is spent at.
func widening(pxPerDp float32, px int) int {
	scale := float64(pxPerDp)
	if !(scale > 0) {
		scale = 1
	}
	extra := (bandUnits(float64(px)/scale) - bandUnitsAt24) * float64(px) / gridUnits
	if extra <= 0 {
		return 0
	}
	return int(math.Round(extra * 1000))
}

// In device pixels for a mark drawn at sizePx, and never less than one device
// pixel.
//
// MEASURED at 1x off voicememos-multi-folder-2026-09-18.png: the platform
// holds 0.97 to 1.12 px of air between the new-folder control's outline and
// the badge's disc, one device pixel at the size that capture stands at. A gap
// under a device pixel is a gap the rasterizer can only report as part
// coverage of the band beside it, and the two figures read as one. So one
// device pixel is the floor.
//
// It is a DEVICE width, like the band itself, so it holds at every scale.
func clearancePx(px int) float64 {
	return max(1, bandUnitsAt24*float64(px)/gridUnits)
}

// The painter draws into a square of sizePx at the current origin, the drawing
// centred and its aspect kept. It leaves col selected when it returns, as
// paint.Fill does.
type Painter func(gtx layout.Context, sizePx int, col color.NRGBA)

// A Set caches the ops it builds, so keep the one New returns rather than
// making a fresh one per frame.
type Set struct {
	goos  string
	reg   *icon.Registry
	names []Name

	// The goroutines of several windows draw from one Set. It is a cache of
	// derived values and holds no application state.
	mu    sync.Mutex
	cache map[cacheKey]op.CallOp
}

// The widening is in thousandths of a device pixel. Colour is not part of the
// key, because the painter applies colour outside the recorded ops.
type cacheKey struct {
	entry string
	px    int
	widen int
}

// Any goos string is accepted, and a system no mark is drawn for gets the
// fallback drawing throughout. There is no build-tag fan-out, so a test or a
// preview can ask for another system's answer on this one.
func New(goos string) *Set {
	s := &Set{
		goos:  goos,
		reg:   icon.New(),
		cache: make(map[cacheKey]op.CallOp),
	}
	marks := mustLoadMarks()
	for _, key := range marks.keys() {
		s.reg.Register(key, icon.FromSVG(marks[key]))
		if !strings.Contains(key, platformSep) {
			s.names = append(s.names, Name(key))
		}
	}
	return s
}

// The icons registered are freshly parsed, so a registry an application owns
// shares nothing with this package's own state.
func Register(r *icon.Registry) {
	for key, parsed := range mustLoadMarks() {
		r.Register(key, icon.FromSVG(parsed))
	}
}

// The key is name@goos when the set carries that platform's own drawing, and
// name when it falls back to the drawing every platform shares. ok is false
// for a name the set does not carry at all.
func (s *Set) Resolve(name Name) (key string, ok bool) {
	if k := string(name) + platformSep + s.goos; s.carries(k) {
		return k, true
	}
	if k := string(name); s.carries(k) {
		return k, true
	}
	return "", false
}

func (s *Set) Has(name Name) bool {
	_, ok := s.Resolve(name)
	return ok
}

// A name appears once however many drawings stand behind it.
func (s *Set) Names() []Name {
	return slices.Clone(s.names)
}

func (s *Set) GOOS() string { return s.goos }

// Nil means the set carries no such mark, which a control's icon slot reads as
// no icon. A painter is cheap: it looks the mark up once and closes over the
// set's shared cache, so building one per frame costs nothing worth avoiding.
func (s *Set) Mark(name Name) Painter {
	entry, ok := s.Resolve(name)
	if !ok {
		return nil
	}
	return func(gtx layout.Context, sizePx int, col color.NRGBA) {
		if sizePx <= 0 {
			return
		}
		call := s.drawing(entry, sizePx, widening(gtx.Metric.PxPerDp, sizePx))
		paint.ColorOp{Color: col}.Add(gtx.Ops)
		call.Add(gtx.Ops)
	}
}

func (s *Set) carries(key string) bool {
	_, ok := s.reg.Icon(key)
	return ok
}

var (
	hostOnce sync.Once
	hostSet  *Set
)

// The set is built on first use, so that importing this package parses
// nothing.
func host() *Set {
	hostOnce.Do(func() { hostSet = New(runtime.GOOS) })
	return hostSet
}

// Nil means the set carries no such mark.
func Mark(name Name) Painter { return host().Mark(name) }

func Has(name Name) bool { return host().Has(name) }

func Names() []Name { return host().Names() }

func Resolve(name Name) (key string, ok bool) { return host().Resolve(name) }

type markSet map[string]*svg.Icon

func (m markSet) keys() []string {
	out := make([]string, 0, len(m))
	for key := range m {
		out = append(out, key)
	}
	slices.Sort(out)
	return out
}

// Each call parses again: a build resizes a parsed drawing in place, so two
// owners must not share one.
func loadMarks() (markSet, error) {
	entries, err := marksFS.ReadDir(markDir)
	if err != nil {
		return nil, err
	}
	out := make(markSet, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		key, err := registryKey(e.Name())
		if err != nil {
			return nil, err
		}
		f, err := marksFS.Open(markDir + "/" + e.Name())
		if err != nil {
			return nil, err
		}
		parsed, err := parser.NewParser(parser.StrictErrorMode).ParseStream(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		out[key] = parsed
	}
	return out, nil
}

// A failure means a mark file in this package is malformed or misnamed, which
// is a broken build rather than a runtime condition. The package's own tests
// parse and name-check every file.
func mustLoadMarks() markSet {
	set, err := loadMarks()
	if err != nil {
		panic("icons: " + err.Error())
	}
	return set
}

func registryKey(file string) (string, error) {
	base := strings.TrimSuffix(file, ".svg")
	name, goos, hasVariant := strings.Cut(base, ".")
	if err := checkName(name); err != nil {
		return "", fmt.Errorf("%s: %w", file, err)
	}
	if !hasVariant {
		return name, nil
	}
	if goos == "" || strings.Contains(goos, ".") {
		return "", fmt.Errorf("%s: expected <name>.svg or <name>.<goos>.svg", file)
	}
	return name + platformSep + goos, nil
}

func checkName(name string) error {
	if name == "" {
		return fmt.Errorf("empty mark name")
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
		default:
			return fmt.Errorf("mark name %q: only lowercase letters, digits and %q are allowed", name, "-")
		}
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return fmt.Errorf("mark name %q: %q is a word separator, not an edge", name, "-")
	}
	return nil
}
