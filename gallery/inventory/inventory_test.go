package inventory

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/markdown"
	themecolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// Wide enough that the shell's three columns and the pricing tiers lay out in a
// shape a window would actually show them in.
const sampleWidth = 900

// The shaper resolves no system fonts and the control marks are pinned to one
// platform, so the same bytes come out on any machine.
func testInventory(t *testing.T) *Inventory {
	t.Helper()
	return NewForOS(tokens.DefaultTypography.DeterministicShaper(), "darwin")
}

func shot(t *testing.T, c tokens.PlatformColors, s Section) *image.RGBA {
	t.Helper()
	return golden.Capture(t, image.Pt(sampleWidth, int(s.Height)+40), sectionBody(c, s))
}

// As a percentage.
func changed(a, b *image.RGBA) float64 {
	bounds := a.Bounds()
	return 100 * float64(golden.PixelDiff(a, b)) / float64(bounds.Dx()*bounds.Dy())
}

// As a percentage. Alpha is ignored: a capture is opaque.
func share(img *image.RGBA, want color.NRGBA) float64 {
	b := img.Bounds()
	hit := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R == want.R && c.G == want.G && c.B == want.B {
				hit++
			}
		}
	}
	return 100 * float64(hit) / float64(b.Dx()*b.Dy())
}

// The test asks in two ways. The platform reports one accent and one set of
// system colours for both appearances, so a specimen that is largely accent
// fill holds that share still by the platform's own answer, and the area floor
// is low. The second question closes that gap: the other appearance's own
// content surface may not survive into this one, and a pane drawn from a
// default set is exactly that surface.
func TestNoSectionIsPinnedToAnAppearance(t *testing.T) {
	inv := testInventory(t)
	light, dark := tokens.PlatformLight, tokens.PlatformDark
	lit, drk := inv.Groups(light), inv.Groups(dark)
	for g := range lit {
		for i := range lit[g].Sections {
			s := lit[g].Sections[i]
			t.Run(s.Name, func(t *testing.T) {
				lit, drk := shot(t, light, s), shot(t, dark, drk[g].Sections[i])
				if lit == nil || drk == nil {
					return // headless unavailable; Capture called t.Skip
				}
				if !schemeFixedSections[s.Name] {
					pct := changed(lit, drk)
					t.Logf("%s: %.3f%% of the slot follows the appearance", s.Name, pct)
					if pct < schemeFloor {
						t.Errorf("%s changed %.1f%% between the two appearances, want at least %.0f%% — part of it is drawn from something other than the set it was handed",
							s.Name, pct, schemeFloor)
					}
				}
				if got := share(drk, light.ControlBackground); got > planeFloor {
					t.Errorf("%s: %.2f%% of the dark slot is the light set's own content plane, over the %.1f%% symbols and marks account for — something in it is drawn from a default set",
						s.Name, got, planeFloor)
				}
				if got := share(lit, dark.ControlBackground); got > planeFloor {
					t.Errorf("%s: %.2f%% of the light slot is the dark set's own content plane, over the %.1f%% symbols and marks account for — something in it is drawn from a default set",
						s.Name, got, planeFloor)
				}
			})
		}
	}
}

// Both sections show something that does not follow the appearance: the pinned
// row carries a fill the caller chose from outside the set, and the
// platform-set section prints both appearances at once. They are excused from
// the area half only: a default-set pane inside either would still be caught.
var schemeFixedSections = map[string]bool{
	"components-button-pinned": true,
	"foundations-platform":     true,
}

func sectionNamed(t *testing.T, inv *Inventory, c tokens.PlatformColors, name string) Section {
	t.Helper()
	for _, s := range inv.Components(c) {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no section named %q", name)
	return Section{}
}

// The platform draws one default-button fill in both appearances, so the test
// cannot assert that the theme's own fill moved. It asserts instead that the
// cell reads the fill of the set it was drawn from.
func TestThePinnedFillHoldsWhileTheAppearanceFlips(t *testing.T) {
	inv := testInventory(t)
	light, dark := tokens.PlatformLight, tokens.PlatformDark
	lit := shot(t, light, sectionNamed(t, inv, light, "components-button-pinned"))
	drk := shot(t, dark, sectionNamed(t, inv, dark, "components-button-pinned"))
	if lit == nil || drk == nil {
		return // headless unavailable; Capture called t.Skip
	}

	// A pixel inside each cell's button and left of its title: the row is laid
	// out from the section's own margin, one cell wide with the gap between,
	// and the button is the full cell width and 36 dp tall.
	y := int(SectionPadY) + 18
	stockX := int(SectionPadX) + 10
	pinnedX := int(SectionPadX+ButtonCellW+ButtonCellGap) + 10

	opaque := func(v color.NRGBA) color.RGBA {
		return color.RGBA{R: v.R, G: v.G, B: v.B, A: 0xff}
	}
	for _, c := range []struct {
		name string
		img  *image.RGBA
		set  tokens.PlatformColors
	}{{"light", lit, light}, {"dark", drk, dark}} {
		if got, want := c.img.RGBAAt(stockX, y), opaque(c.set.DefaultButtonFill); got != want {
			t.Errorf("%s: the theme's own cell at (%d,%d) = %v, want the set's own default-button fill %v — this half of the row is not drawn from the set it was handed",
				c.name, stockX, y, got, want)
		}
		if got, want := c.img.RGBAAt(pinnedX, y), opaque(PinnedFill); got != want {
			t.Errorf("%s: the pinned cell at (%d,%d) = %v, want the colour it was pinned to %v",
				c.name, pinnedX, y, got, want)
		}
	}
}

const (
	// Not the whole slot: the platform's accent and its system colours are one
	// value in both appearances, so a specimen that is largely accent fill
	// holds that share still. The row of five filled buttons is the lowest at
	// 88.7%, the recommended pricing tier next at 96.3%, and every section
	// without a large accent fill measures over 99.9%.
	schemeFloor = 85.0

	// This floor keeps the loosened area floor from letting a pinned surface
	// hide. White and near-black occur legitimately: the foreground the
	// platform pairs with an accent fill is white, and a syntax highlighter
	// style may name either. So the floor stands above what symbols and marks
	// account for and far below what a pane would put there.
	planeFloor = 2.0
)

func TestTheMarkdownGroupIsOneDocument(t *testing.T) {
	inv := testInventory(t)
	c := tokens.PlatformLight

	sections := inv.Reading(c)
	if len(sections) != 1 {
		t.Fatalf("the Markdown group has %d sections, want 1", len(sections))
	}
	blocks := inv.doc.Blocks()
	if len(blocks) < 2 {
		t.Fatalf("the reading sample has %d blocks, want prose and a fence", len(blocks))
	}
	cb, ok := blocks[len(blocks)-1].(*markdown.CodeBlock)
	if !ok {
		t.Fatalf("the reading sample's last block is %T, want a fenced code block", blocks[len(blocks)-1])
	}
	if cb.Language != "go" || !strings.Contains(cb.Code, "package berth") {
		t.Errorf("the fence is %q and does not hold the berth package", cb.Language)
	}

	measure := int(readingMeasure)
	for _, width := range []int{700, sampleWidth - 2*int(SectionPadX), 1200} {
		got := bodySize(c, sections[0].Body, width)
		if got.X > measure {
			t.Errorf("at %d px the reading body is %d px wide, wider than the %d px measure", width, got.X, measure)
		}
		if want := int(sections[0].Height); got.Y != want {
			t.Errorf("at %d px the reading body is %d px tall, its slot %d px", width, got.Y, want)
		}
	}

	fill := inv.markdownStyle(c).CodeBackground
	img := golden.Capture(t, image.Pt(1200, int(sections[0].Height)), resting(c, sections[0].Body))
	right := -1
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := img.RGBAAt(x, y); p.R == fill.R && p.G == fill.G && p.B == fill.B && x > right {
				right = x
			}
		}
	}
	if right < 0 {
		t.Fatal("no pixel carries the fence's fill")
	}
	if right >= measure {
		t.Errorf("the fence's fill reaches x = %d, past the %d px measure", right, measure)
	}
}

func TestTheCodeSpecimenIsLast(t *testing.T) {
	inv := testInventory(t)
	c := tokens.PlatformLight

	groups := inv.Groups(c)
	last := groups[len(groups)-1].Sections
	if got := last[len(last)-1].Name; got != CodeSectionName() {
		t.Errorf("the page ends on section %q, want %q", got, CodeSectionName())
	}

	// Items lays out a banner per group, a heading and a body per section, and
	// one closing row under the lot, so the code's heading is the third row
	// from the end.
	items := inv.Items(c)
	row := inv.ItemIndex(c, CodeSectionName())
	if want := len(items) - 3; row != want {
		t.Errorf("ItemIndex(%q) = %d, want %d — the lookup did not follow the section", CodeSectionName(), row, want)
	}
	if inv.ItemIndex(c, "no-such-section") != -1 {
		t.Error("ItemIndex answered a row for a section that does not exist")
	}
}

// The three sections scroll their own content under the wheel. They are last,
// so a reader who scrolls the column reaches every other component before them.
func TestTheScrollingSectionsAreLast(t *testing.T) {
	inv := testInventory(t)
	sections := inv.Components(tokens.PlatformLight)
	want := []string{"components-list", "components-scrollbar", "components-scrollbar-search"}
	if len(sections) < len(want) {
		t.Fatalf("the Components group has %d sections, want at least %d", len(sections), len(want))
	}
	tail := sections[len(sections)-len(want):]
	for i, s := range tail {
		if s.Name != want[i] {
			t.Errorf("section %d from the end is %q, want %q", len(want)-i, s.Name, want[i])
		}
	}
}

// Both halves are measured: a segment control shows the choice that is not in
// force beside the one that is, and a symbol that has faded into the track says
// only that something is selected.
func TestTheSchemeControlIsAControl(t *testing.T) {
	// At one dp per pixel.
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(400, 400)},
		Ops:         new(op.Ops),
	}
	for _, sc := range []struct {
		name string
		c    tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		for _, dark := range []bool{false, true} {
			for _, selected := range []bool{false, true} {
				dims := SchemeSegment(sc.c, dark, selected)(gtx)
				if want := image.Pt(int(SchemeSegmentW), int(SchemeSwitchH)); dims.Size != want {
					t.Errorf("%s: a segment measured %v, want %v", sc.name, dims.Size, want)
				}
				foreground, fill := schemeSegmentColors(sc.c, selected)
				ratio := themecolor.Magnitude(foreground, fill)
				t.Logf("%s scheme, %s segment, selected=%v: symbol |Lc| %.2f on the fill behind it",
					sc.name, map[bool]string{false: "sun", true: "moon"}[dark], selected, ratio)
				if ratio < schemeSymbolFloor {
					t.Errorf("%s: a symbol on a segment with selected=%v measures |Lc| %.2f, want at least |Lc| %.1f",
						sc.name, selected, ratio, schemeSymbolFloor)
				}
			}
		}
		whole := SchemeSwitch(sc.c, false)(gtx)
		if want := image.Pt(int(SchemeSwitchW), int(SchemeSwitchH)); whole.Size != want {
			t.Errorf("%s: the control measured %v, want %v", sc.name, whole.Size, want)
		}
		// The track is the platform's push button, which reads eight percent
		// off the plane behind it in the light appearance. That is the
		// platform's own separation, so what is pinned here is that the two
		// are not the same colour rather than a ratio of this library's
		// choosing.
		if schemeTrack(sc.c) == sc.c.WindowBackground {
			t.Errorf("%s: the control's track is the window's own plane; nothing marks it as a control",
				sc.name)
		} else {
			t.Logf("%s appearance: track %v against the plane's %v",
				sc.name, schemeTrack(sc.c), sc.c.WindowBackground)
		}
	}
}

func TestTheSchemeSegmentIsItsOwnTarget(t *testing.T) {
	// The control stands away from the origin, so the air above it is at
	// coordinates a pointer can be put on.
	const at = 20
	btn := new(widget.Clickable)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	var drawn layout.Dimensions
	clicked := 0
	drive := func() {
		ops.Reset()
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(200, 200)),
			Ops:         ops,
			Source:      r.Source(),
		}
		// Read the frame's presses before drawing it, which is the order a
		// caller reads them in: laying the control out drains them.
		for btn.Clicked(gtx) {
			clicked++
		}
		off := op.Offset(image.Pt(at, at)).Push(gtx.Ops)
		drawn = btn.Layout(gtx, SchemeSegment(tokens.PlatformLight, false, true))
		off.Pop()
		r.Frame(ops)
	}
	drive() // register the press area

	if want := image.Pt(int(SchemeSegmentW), int(SchemeSwitchH)); drawn.Size != want {
		t.Fatalf("the segment reports %v to the row it stands in, want the track's own %v", drawn.Size, want)
	}

	x := float32(at + int(SchemeSegmentW)/2)
	for _, p := range []struct {
		where string
		pos   f32.Point
	}{
		{"at the track's top edge", f32.Pt(x, float32(at)+0.5)},
		{"on the track", f32.Pt(x, float32(at+int(SchemeSwitchH)/2))},
		{"at the track's foot", f32.Pt(x, float32(at+int(SchemeSwitchH))-0.5)},
	} {
		before := clicked
		r.Queue(
			pointer.Event{Kind: pointer.Press, Position: p.pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
			pointer.Event{Kind: pointer.Release, Position: p.pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		)
		drive()
		if clicked == before {
			t.Errorf("a press %s, at %v, reached nothing — the control's target does not cover what it draws", p.where, p.pos)
		}
	}
	before := clicked
	pos := f32.Pt(x, float32(at)-4)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	drive()
	if clicked != before {
		t.Errorf("a press at %v, above the control, reached it — the target is larger than the track", pos)
	}
}

// The track is cut to the scale of the strip it stands in and the symbol on it
// is not cut with it, so the fill marking the current half has to go on holding
// that symbol with something to spare.
func TestTheSchemeFillHoldsItsSymbol(t *testing.T) {
	fill := SchemeSwitchH - 2*schemeThumbInset
	if fill <= schemeIconSize {
		t.Fatalf("the fill is %v round a %v symbol: the mark is as big as what marks it", fill, schemeIconSize)
	}
	t.Logf("track %v, inset %v either side, so the fill is %v round a %v symbol — %v clear at each edge",
		SchemeSwitchH, schemeThumbInset, fill, schemeIconSize, (fill-schemeIconSize)/2)
}

const (
	// A symbol is a graphic and not a line of text, which is the lower of the
	// two standing floors.
	schemeSymbolFloor = tokens.GraphicFloor
)

// GroupItems leads with the banner, so the cut is its rows less one, plus the
// closing line.
func TestTabItemsDropTheBanner(t *testing.T) {
	inv := testInventory(t)
	c := tokens.PlatformLight
	for _, grp := range inv.Groups(c) {
		want := 2 * len(grp.Sections) // heading + body per section
		got := len(inv.TabItems(c, grp.Name)) - 1
		if got != want {
			t.Errorf("the %s cut lays out %d rows before its closing line, want %d — the group banner is still in",
				grp.Name, got, want)
		}
	}
}

func TestTabItemsAreNilForAnUnknownGroup(t *testing.T) {
	inv := testInventory(t)
	if rows := inv.TabItems(tokens.PlatformLight, "Nothing Named This"); rows != nil {
		t.Errorf("an unknown group name returned %d rows, want nil", len(rows))
	}
}

func TestTheToggleSectionNamesEachControlAndState(t *testing.T) {
	inv := testInventory(t)
	s := sectionNamed(t, inv, tokens.PlatformLight, "components-checkbox")
	if s.Title != "Checkbox and radio button" {
		t.Errorf("section title %q, want %q", s.Title, "Checkbox and radio button")
	}
	want := [2]toggleSymbolRow{
		{name: "Checkbox", captions: [4]string{"Unchecked", "Checked", "Focused", "Disabled"}},
		{name: "Radio button", captions: [4]string{"Unselected", "Selected", "Focused", "Disabled"}},
	}
	if toggleSymbolRows != want {
		t.Errorf("symbol rows %v, want %v", toggleSymbolRows, want)
	}
	if toggleExamplesCaption != "Examples, with titles from the platform's windows:" {
		t.Errorf("examples caption %q", toggleExamplesCaption)
	}
	states := map[string]bool{}
	for _, row := range toggleSymbolRows {
		for _, c := range row.captions {
			states[c] = true
		}
	}
	for _, ex := range toggleExamples {
		var row toggleSymbolRow
		if ex.radio {
			row = toggleSymbolRows[1]
		} else {
			row = toggleSymbolRows[0]
		}
		wantCaption := row.captions[0]
		switch {
		case ex.disabled:
			wantCaption = row.captions[3]
		case ex.on:
			wantCaption = row.captions[1]
		}
		if ex.caption != wantCaption {
			t.Errorf("example %q is captioned %q, want %q", ex.title, ex.caption, wantCaption)
		}
		if states[ex.title] {
			t.Errorf("example title %q is a state name", ex.title)
		}
	}
}

func TestTheToggleSectionFitsTheColumn(t *testing.T) {
	inv := testInventory(t)
	for _, c := range []tokens.PlatformColors{tokens.PlatformLight, tokens.PlatformDark} {
		s := sectionNamed(t, inv, c, "components-checkbox")
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Constraints{Max: image.Pt(1<<20, 1<<20)},
			Ops:         &ops,
		}
		w := golden.On(SectionSurface(c), s.Body)(gtx).Size.X
		if limit := sampleWidth - 2*int(SectionPadX); w > limit {
			t.Errorf("section is %d wide, want at most %d", w, limit)
		}
	}
}
