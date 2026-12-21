package button_test

import (
	"context"
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/button"
	golden "github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// Vector strokes (no font or SVG rasterisation) keep golden output stable.
func crossIcon(gtx layout.Context, sizePx int, col color.NRGBA) {
	w := float32(sizePx)
	stroke := float32(gtx.Dp(2))
	if stroke < 1 {
		stroke = 1
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(0, 0))
	p.LineTo(f32.Pt(w, w))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: stroke}.Op())

	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(w, 0))
	p.LineTo(f32.Pt(0, w))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: stroke}.Op())
}

// System fonts are off, so the stored images are the same on every machine.
func defaultShaper(t *testing.T) *text.Shaper {
	t.Helper()
	return tokens.DefaultTypography.DeterministicShaper()
}

func TestButtonGolden(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)

	// Zero corner radius keeps the edges sharp: anti-aliased rounded corners
	// vary slightly between GPU context initialisations. The title is real
	// text: Latin text in the pinned Roboto faces rasterises identically
	// everywhere, so this exercises typography regressions that an empty title
	// would hide.
	sharpRadius := tokens.RadiusScale{}
	cases := []struct {
		name   string
		colors tokens.PlatformColors
		state  button.RenderState
	}{
		{"light-normal", tokens.PlatformLight, button.RenderState{}},
		{"dark-normal", tokens.PlatformDark, button.RenderState{}},
		{"light-focused", tokens.PlatformLight, button.RenderState{Focused: true}},
		{"light-pressed", tokens.PlatformLight, button.RenderState{Pressed: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := button.Render(
				shaper, "Save Changes",
				tc.colors, tokens.Spacing, sharpRadius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
				tc.state,
			)
			golden.Render(t, tc.name, size, w)
		})
	}
}

// Every emphasis golden is recorded on the window's plane, and it has to be: a
// ghost button paints no fill of its own, so against the headless window's own
// clear colour its emphasis would be indistinguishable from a component that
// failed to draw.
func onWindowSurface(p tokens.PlatformColors, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, p.WindowBackground, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return w(gtx)
	}
}

// Names come from Emphasis.String, so the golden names cannot drift from the
// vocabulary the rest of the design system uses.
var (
	emphases = []button.Emphasis{button.Filled, button.Tonal, button.Ghost}

	emphasisDensities = []struct {
		name string
		d    tokens.Density
	}{
		{"comfortable", tokens.Comfortable},
		{"compact", tokens.Compact},
	}

	emphasisStates = []struct {
		name string
		s    button.RenderState
	}{
		{"normal", button.RenderState{}},
		{"hovered", button.RenderState{Hovered: true}},
		{"focused", button.RenderState{Focused: true}},
		{"pressed", button.RenderState{Pressed: true}},
		{"disabled", button.RenderState{Disabled: true}},
	}
)

// The test stores its own files under an emph- prefix, so the other goldens
// stay the proof that the zero emphasis renders the filled button.
func TestButtonEmphasisGolden(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	sharpRadius := tokens.RadiusScale{} // all zeros → sharp corners, no AA
	colors := tokens.PlatformLight

	for _, reg := range emphases {
		for _, den := range emphasisDensities {
			for _, st := range emphasisStates {
				state := st.s
				state.Emphasis = reg
				name := "emph-" + reg.String() + "-" + den.name + "-" + st.name
				t.Run(name, func(t *testing.T) {
					w := button.Render(
						shaper, "Save Changes",
						colors, tokens.Spacing, sharpRadius, tokens.DefaultTypography.SystemFont, den.d,
						state,
					)
					golden.Render(t, name, size, onWindowSurface(colors, w))
				})
			}
		}
	}
}

// The focused row shows that the focus ring does not scale down with emphasis.
func TestIconButtonEmphasisGolden(t *testing.T) {
	size := image.Pt(60, 60)
	sharpRadius := tokens.RadiusScale{}
	colors := tokens.PlatformLight

	states := []struct {
		name string
		s    button.RenderState
	}{
		{"normal", button.RenderState{}},
		{"focused", button.RenderState{Focused: true}},
	}
	for _, reg := range emphases {
		for _, den := range emphasisDensities {
			for _, st := range states {
				state := st.s
				state.Emphasis = reg
				name := "emph-icon-" + reg.String() + "-" + den.name + "-" + st.name
				t.Run(name, func(t *testing.T) {
					w := button.RenderIcon(crossIcon, colors, tokens.Spacing, sharpRadius, den.d, state)
					golden.Render(t, name, size, onWindowSurface(colors, w))
				})
			}
		}
	}
}

// Without this test the emphasis matrix could record the same filled button
// thirty times and still pass on every future run.
func TestEmphasesAreVisuallyDistinct(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	colors := tokens.PlatformLight

	shot := func(e button.Emphasis) *image.RGBA {
		return golden.Capture(t, size, onWindowSurface(colors, button.Render(
			shaper, "Click me",
			colors, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			button.RenderState{Emphasis: e},
		)))
	}
	filled, tonal, ghost := shot(button.Filled), shot(button.Tonal), shot(button.Ghost)
	if filled == nil || tonal == nil || ghost == nil {
		return // headless unavailable; Capture called t.Skip
	}
	for _, p := range []struct {
		name string
		a, b *image.RGBA
	}{
		{"filled vs tonal", filled, tonal},
		{"tonal vs ghost", tonal, ghost},
		{"filled vs ghost", filled, ghost},
	} {
		if n := golden.PixelDiff(p.a, p.b); n == 0 {
			t.Errorf("%s render identically; the emphasis changed nothing", p.name)
		}
	}
}

func TestGhostRestsTransparent(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	colors := tokens.PlatformLight

	bare := golden.Capture(t, size, onWindowSurface(colors, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}))
	ghost := golden.Capture(t, size, onWindowSurface(colors, button.Render(
		shaper, "Click me",
		colors, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{Emphasis: button.Ghost},
	)))
	filled := golden.Capture(t, size, onWindowSurface(colors, button.Render(
		shaper, "Click me",
		colors, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	)))
	if bare == nil || ghost == nil || filled == nil {
		return
	}
	// The title is roughly a tenth of a 300×60 frame; the filled fill is most
	// of it.
	ghostDiff := golden.PixelDiff(bare, ghost)
	filledDiff := golden.PixelDiff(bare, filled)
	if ghostDiff == 0 {
		t.Error("a ghost button drew nothing at all; the title must still be there")
	}
	if ghostDiff*4 >= filledDiff {
		t.Errorf("ghost differs from the bare surface in %d px against the filled button's %d: the ghost is painting a fill", ghostDiff, filledDiff)
	}
}

// They are ordinary colour values on purpose: the point of the pair is that
// nothing in the theme decides them.
var (
	pinnedFill       = color.NRGBA{0xb3, 0x26, 0x1e, 0xff}
	pinnedForeground = color.NRGBA{0xff, 0xff, 0xff, 0xff}
)

func TestPinnedFillGolden(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	sharpRadius := tokens.RadiusScale{} // all zeros → sharp corners, no AA

	for _, sc := range []struct {
		name   string
		colors tokens.PlatformColors
	}{
		{"light", tokens.PlatformLight},
		{"dark", tokens.PlatformDark},
	} {
		for _, st := range emphasisStates {
			state := st.s
			state.Fill, state.Foreground = pinnedFill, pinnedForeground
			name := "pin-" + sc.name + "-" + st.name
			t.Run(name, func(t *testing.T) {
				w := button.Render(
					shaper, "Delete",
					sc.colors, tokens.Spacing, sharpRadius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
					state,
				)
				golden.Render(t, name, size, onWindowSurface(sc.colors, w))
			})
		}
	}
}

// No golden holds the two half-written pins, so this test holds that a state
// with no pin, or only half of one, renders the filled button byte for byte.
func TestUnpinnedFillDrawsTheStockButton(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	colors := tokens.PlatformLight

	shot := func(s button.RenderState) *image.RGBA {
		return golden.Capture(t, size, onWindowSurface(colors, button.Render(
			shaper, "Delete",
			colors, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			s,
		)))
	}
	stock := shot(button.RenderState{})
	if stock == nil {
		return // headless unavailable; Capture called t.Skip
	}
	for _, c := range []struct {
		name string
		s    button.RenderState
	}{
		{"a fill with no foreground", button.RenderState{Fill: pinnedFill}},
		{"a foreground with no fill", button.RenderState{Foreground: pinnedForeground}},
		{"a transparent pair", button.RenderState{Fill: color.NRGBA{R: 0xb3}, Foreground: color.NRGBA{R: 0xff}}},
	} {
		if n := golden.PixelDiff(stock, shot(c.s)); n != 0 {
			t.Errorf("%s moved %d pixels; an unset pair must leave the emphasis exactly where it was", c.name, n)
		}
	}
	// A whole pair does move the picture, so the assertions above are about the
	// pair being unset rather than about it being inert.
	if n := golden.PixelDiff(stock, shot(button.RenderState{Fill: pinnedFill, Foreground: pinnedForeground})); n == 0 {
		t.Error("a pinned pair rendered the stock button; the pin reached nothing")
	}
}

// The ring composites over whatever fill is there, so a caller's pin must show
// through it exactly as the accent fill does.
func TestPinnedFillCarriesARingThatReadsOnIt(t *testing.T) {
	size := image.Pt(60, 60)
	side := int(tokens.Comfortable.ControlHeight) // 1 px per dp in the harness
	out := int(focus.Outside)

	for _, scheme := range []struct {
		name   string
		colors tokens.PlatformColors
	}{
		{"light", tokens.PlatformLight},
		{"dark", tokens.PlatformDark},
	} {
		// The platform's focus indicator carries a coverage, and the ring
		// resolves it against what each half lies on, so the pixel on the
		// half over the button is exactly what focus.RingColor answers for the
		// pin.
		ring := focus.RingColor(scheme.colors, pinnedFill)
		img := golden.Capture(t, size, onWindowSurface(scheme.colors, button.RenderIcon(
			crossIcon, scheme.colors, tokens.Spacing, tokens.RadiusScale{}, tokens.Comfortable,
			button.RenderState{Fill: pinnedFill, Foreground: pinnedForeground, Focused: true},
		)))
		if img == nil {
			return // headless unavailable; Capture called t.Skip
		}
		// The pixel is clear of both corners: it is in the leading columns 0 to
		// Outside of the button's own square.
		if at := img.RGBAAt(out-1, side/2); !nearlyEqual(at, ring) {
			t.Errorf("%s: ring pixel at (%d,%d) = %v, want the focus indicator over the pin %v",
				scheme.name, out-1, side/2, at, ring)
		}
	}
}

// It is the test's own copy of the rule drawButton applies, so the assertion
// reads a value written independently of the code that painted it. Every one of
// these is opaque, so the plane under it does not reach the pixel.
func beneathTheRing(p tokens.PlatformColors, e button.Emphasis) color.NRGBA {
	switch e {
	case button.Tonal:
		return p.PushButtonFill
	case button.Ghost:
		return p.WindowBackground // a ghost paints none; the plane shows through
	default:
		return p.DefaultButtonFill
	}
}

// The geometry is stated here rather than compared between emphases, so "the
// same ring" is a claim about a band written down once and held by all three.
// The corners of both halves are excused: a stroke's corner is anti-aliased
// against whatever is behind it. Both appearances, because the platform answers
// the indicator per appearance.
func TestFocusRingIsTheSameRingInEveryEmphasis(t *testing.T) {
	size := image.Pt(60, 60)
	side := int(tokens.Comfortable.ControlHeight) // 1 px per dp in the harness
	out := int(focus.Outside)

	// The button is drawn at the frame's origin, so the leading and top halves
	// that lie past the square fall outside the image and are not scanned.
	band := func(p image.Point) (inside, outside, corner bool) {
		nearX := p.X >= -out && p.X < side+out
		nearY := p.Y >= -out && p.Y < side+out
		if !nearX || !nearY {
			return false, false, false
		}
		edgeX := p.X < out || p.X >= side-out
		edgeY := p.Y < out || p.Y >= side-out
		pastX := p.X < 0 || p.X >= side
		pastY := p.Y < 0 || p.Y >= side
		switch {
		case pastX && pastY:
			return false, true, true
		case pastX || pastY:
			return false, true, edgeX && edgeY
		case edgeX && edgeY:
			return true, false, true
		case edgeX || edgeY:
			return true, false, false
		}
		return false, false, false
	}

	for _, scheme := range []struct {
		name   string
		colors tokens.PlatformColors
	}{
		{"light", tokens.PlatformLight},
		{"dark", tokens.PlatformDark},
	} {
		colors := scheme.colors
		for _, e := range []button.Emphasis{button.Filled, button.Tonal, button.Ghost} {
			over := focus.RingColor(colors, beneathTheRing(colors, e))
			past := focus.RingColor(colors, colors.WindowBackground)

			// No symbol: at the platform's control height the padding is 2 dp
			// and the ring reaches 2 dp in, so a symbol inset by the padding
			// reaches into the band and a colour scan of the band would be
			// reading the symbol.
			img := golden.Capture(t, size, onWindowSurface(colors, button.RenderIcon(
				nil, colors, tokens.Spacing, tokens.RadiusScale{}, tokens.Comfortable,
				button.RenderState{Emphasis: e, Focused: true},
			)))
			if img == nil {
				return // headless unavailable; Capture called t.Skip
			}
			missing, leaked := 0, 0
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					p := image.Pt(x, y)
					inside, outside, corner := band(p)
					at := img.RGBAAt(x, y)
					switch {
					case corner:
					case inside && !nearlyEqual(at, over):
						missing++
					case outside && !nearlyEqual(at, past):
						missing++
					case !inside && !outside && (nearlyEqual(at, over) || nearlyEqual(at, past)):
						leaked++
					}
				}
			}
			if missing > 0 {
				t.Errorf("%s %s: %d pixels of the ring's band are not the ring colour (over the button %v, past it %v)",
					scheme.name, e, missing, over, past)
			}
			if leaked > 0 {
				t.Errorf("%s %s: %d pixels in a ring colour fall outside the ring's band",
					scheme.name, e, leaked)
			}
		}
	}
}

// The tolerance is the three units per channel the GPU's own rounding moves a
// flat fill by. Nothing else drawn on these frames is within an order of that
// distance from the ring.
func nearlyEqual(got color.RGBA, want color.NRGBA) bool {
	const slack = 3
	off := func(a, b uint8) bool {
		if a > b {
			return a-b > slack
		}
		return b-a > slack
	}
	return !off(got.R, want.R) && !off(got.G, want.G) && !off(got.B, want.B) && got.A == want.A
}

func TestGhostIconButtonKeepsFullTarget(t *testing.T) {
	var clicked int
	w := materialize(t, button.Button(rx.Of(theme.Default()), button.Props{
		Icon:        crossIcon,
		Description: "close",
		Emphasis:    button.Ghost,
		OnClick:     func(_ layout.Context) { clicked++ },
	}))

	r := new(gioinput.Router)
	ops := new(op.Ops)
	size := image.Pt(120, 120)
	drive := func() layout.Dimensions {
		ops.Reset()
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
			Ops:         ops,
			Source:      r.Source(),
		}
		dims := w(gtx)
		r.Frame(ops)
		return dims
	}

	dims := drive()
	side := int(tokens.Comfortable.ControlHeight)
	if dims.Size != image.Pt(side, side) {
		t.Fatalf("ghost icon button visual = %v, want %dx%d (the emphasis must not resize the control)", dims.Size, side, side)
	}

	// Click just inside its bottom edge, where a shrunken target would already
	// have ended.
	pos := f32.Pt(float32(side)/2, float32(side)-1)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	drive()
	if clicked != 1 {
		t.Errorf("click at the bottom edge of a ghost icon button: OnClick fired %d times, want 1", clicked)
	}

	// A control claims the pixels it draws and no more, so the air below the
	// square belongs to whatever is laid out there.
	outside := f32.Pt(float32(side)/2, float32(side)+6)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: outside, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: outside, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	drive()
	if clicked != 1 {
		t.Errorf("click below the drawn square: OnClick fired %d times in total, want 1 — the target is the control", clicked)
	}
}

// The corners are sharp for golden determinism: anti-aliased rounded corners
// vary between GPU context initialisations.
func densityTheme(d tokens.Density) theme.Theme {
	th := theme.Default()
	th.Density = rx.Of(d)
	th.Radius = rx.Of(tokens.RadiusScale{})
	return th
}

func materialize(t *testing.T, obs rx.Observable[layout.Widget]) layout.Widget {
	t.Helper()
	var w layout.Widget
	if err := obs.Subscribe(context.Background(), func(next layout.Widget, _ error, done bool) {
		if !done && next != nil {
			w = next
		}
	}).Wait(); err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if w == nil {
		t.Fatal("component did not emit a layout.Widget")
	}
	return w
}

func TestButtonCompactGolden(t *testing.T) {
	w := materialize(t, button.Button(rx.Of(densityTheme(tokens.Compact)), button.Props{
		Title: "Save Changes",
		// The live path would otherwise take the theme's fallback Shaper,
		// which resolves against the machine's fonts. A golden pins its faces.
		Shaper: defaultShaper(t),
	}))
	golden.Render(t, "light-compact", image.Pt(300, 60), w)
}

// At Comfortable the System font role's line box is under
// ComfortableControlHeight, so the button draws at that floor.
func TestButtonVisualHeightIsControlHeight(t *testing.T) {
	shaper := defaultShaper(t)

	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(300, 120)),
		Ops:         &ops,
	}

	dims := button.Render(
		shaper, "OK",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	)(gtx)

	want := int(tokens.Comfortable.ControlHeight) // 24 dp at 1:1 scale
	if dims.Size.Y != want {
		t.Errorf("button height = %d px, want %d px (ControlHeight at 1:1 scale)", dims.Size.Y, want)
	}
}

// The title is deliberately empty: a control's height must not depend on which
// letters it happens to contain.
func TestCompactButtonDrawsAtTheControlHeightFloor(t *testing.T) {
	shaper := defaultShaper(t)

	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(300, 120)),
		Ops:         &ops,
	}

	style := tokens.DefaultTypography.SystemFont
	d := tokens.Compact
	dims := button.Render(
		shaper, "",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, style, d,
		button.RenderState{},
	)(gtx)

	box := int(style.LineHeight)
	floor := int(d.ControlHeight)
	if box > floor {
		t.Fatalf("line box %d px is over the %d px floor; this test pins the floor case", box, floor)
	}
	if dims.Size.Y != floor {
		t.Errorf("compact button height = %d px, want the %d px floor (System font line box %v is under it)",
			dims.Size.Y, floor, style.LineHeight)
	}
}

func TestButtonTargetIsTheControl(t *testing.T) {
	var clicked int
	w := materialize(t, button.Button(rx.Of(theme.Default()), button.Props{
		Title:   "OK",
		OnClick: func(_ layout.Context) { clicked++ },
		Shaper:  defaultShaper(t),
	}))

	r := new(gioinput.Router)
	ops := new(op.Ops)
	size := image.Pt(300, 120)
	drive := func() layout.Dimensions {
		ops.Reset()
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
			Ops:         ops,
			Source:      r.Source(),
		}
		dims := w(gtx)
		r.Frame(ops)
		return dims
	}

	dims := drive() // register the input area
	if dims.Size.Y != int(tokens.Comfortable.ControlHeight) {
		t.Fatalf("visual height = %d px, want %d", dims.Size.Y, int(tokens.Comfortable.ControlHeight))
	}

	// The pointer target is the drawn control. Click just inside its bottom
	// edge.
	pos := f32.Pt(150, float32(tokens.Comfortable.ControlHeight)-1)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	drive()
	if clicked != 1 {
		t.Errorf("click at the control's bottom edge: OnClick fired %d times, want 1", clicked)
	}

	outside := f32.Pt(150, float32(tokens.Comfortable.ControlHeight)+6)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: outside, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: outside, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	drive()
	if clicked != 1 {
		t.Errorf("click below the drawn control: OnClick fired %d times in total, want 1 — the target is the control", clicked)
	}
}

func TestButtonDisabledIsVisuallyDistinct(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)

	imgEnabled := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	))
	imgDisabled := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{Disabled: true},
	))

	if imgEnabled == nil || imgDisabled == nil {
		return // headless unavailable; Capture called t.Skip
	}
	if n := golden.PixelDiff(imgEnabled, imgDisabled); n == 0 {
		t.Error("disabled and enabled buttons render identically; expected visual difference")
	}
}

func TestButtonFocusRingIsVisuallyDistinct(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)

	imgNormal := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	))
	imgFocused := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{Focused: true},
	))

	if imgNormal == nil || imgFocused == nil {
		return
	}
	if n := golden.PixelDiff(imgNormal, imgFocused); n == 0 {
		t.Error("focused and normal buttons render identically; expected focus ring pixels to differ")
	}
}

func TestButtonPressedIsVisuallyDistinct(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)

	imgNormal := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{},
	))
	imgPressed := golden.Capture(t, size, button.Render(
		shaper, "Click me",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		button.RenderState{Pressed: true},
	))

	if imgNormal == nil || imgPressed == nil {
		return
	}
	if n := golden.PixelDiff(imgNormal, imgPressed); n == 0 {
		t.Error("pressed and normal buttons render identically; expected visual difference")
	}
}

// Zero corner radius keeps edges sharp; the symbol is a clip.Stroke "×" so the
// render is deterministic.
func TestIconButtonGolden(t *testing.T) {
	size := image.Pt(60, 60)
	sharpRadius := tokens.RadiusScale{} // all zeros → sharp corners, no AA
	cases := []struct {
		name   string
		colors tokens.PlatformColors
		state  button.RenderState
	}{
		{"icon-light-normal", tokens.PlatformLight, button.RenderState{}},
		{"icon-light-focused", tokens.PlatformLight, button.RenderState{Focused: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := button.RenderIcon(
				crossIcon,
				tc.colors, tokens.Spacing, sharpRadius, tokens.Comfortable,
				tc.state,
			)
			golden.Render(t, tc.name, size, w)
		})
	}
}

func TestIconButtonVisualIsControlHeightSquare(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(120, 120)),
		Ops:         &ops,
	}
	dims := button.RenderIcon(
		crossIcon,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.Comfortable,
		button.RenderState{},
	)(gtx)

	want := int(tokens.Comfortable.ControlHeight)
	if dims.Size.X != want || dims.Size.Y != want {
		t.Errorf("icon button size = %v, want %dx%d px (ControlHeight square at 1:1 scale)", dims.Size, want, want)
	}
}

func TestIconButtonCompactGolden(t *testing.T) {
	w := materialize(t, button.Button(rx.Of(densityTheme(tokens.Compact)), button.Props{
		Icon:        crossIcon,
		Description: "close",
	}))
	golden.Render(t, "icon-light-compact", image.Pt(60, 60), w)
}

func TestIconButtonFocusRingIsVisuallyDistinct(t *testing.T) {
	size := image.Pt(60, 60)

	imgNormal := golden.Capture(t, size, button.RenderIcon(
		crossIcon,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.Comfortable,
		button.RenderState{},
	))
	imgFocused := golden.Capture(t, size, button.RenderIcon(
		crossIcon,
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.Comfortable,
		button.RenderState{Focused: true},
	))

	if imgNormal == nil || imgFocused == nil {
		return
	}
	if n := golden.PixelDiff(imgNormal, imgFocused); n == 0 {
		t.Error("focused and idle icon buttons render identically; expected focus ring pixels to differ")
	}
}

func TestButtonInjectedClickableFocusAndActivate(t *testing.T) {
	shaper := defaultShaper(t)
	var clicked int
	var click widget.Clickable

	obs := button.Button(rx.Of(theme.Default()), button.Props{
		Icon:        crossIcon,
		Description: "Close",
		Clickable:   &click,
		OnClick:     func(_ layout.Context) { clicked++ },
		Shaper:      shaper,
	})
	var w layout.Widget
	if err := obs.Subscribe(context.Background(), func(next layout.Widget, _ error, done bool) {
		if !done && next != nil {
			w = next
		}
	}).Wait(); err != nil {
		t.Fatalf("Button subscribe: %v", err)
	}
	if w == nil {
		t.Fatal("Button did not emit a layout.Widget")
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	size := image.Pt(44, 44)

	drive := func(cw layout.Widget) {
		ops.Reset()
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
			Ops:         ops,
			Source:      r.Source(),
		}
		cw(gtx)
		r.Frame(ops)
	}

	// Lay out the button first: that registers the clickable's focus filter.
	focusOnce := true
	composed := func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		if focusOnce {
			gtx.Execute(key.FocusCmd{Tag: &click})
			focusOnce = false
		}
		return dims
	}
	drive(composed)
	// Frame 2: focus is applied.
	drive(w)

	probe := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size),
		Ops:         new(op.Ops),
		Source:      r.Source(),
	}
	if !probe.Focused(&click) {
		t.Fatal("injected clickable not focused after key.FocusCmd; container-driven focus failed")
	}

	r.Queue(
		key.Event{Name: key.NameSpace, State: key.Press},
		key.Event{Name: key.NameSpace, State: key.Release},
	)
	drive(w)
	if clicked != 1 {
		t.Errorf("Space activation: OnClick fired %d times, want 1", clicked)
	}
}

// The button is offset from the frame's corner so anything leaving its bounds
// has somewhere to land. Two buttons in a row would otherwise paint into each
// other's pixels.
func TestTonalPaintsExactlyTheBoxItReports(t *testing.T) {
	shaper := defaultShaper(t)
	size := image.Pt(300, 60)
	colors := tokens.PlatformLight
	const margin = 8

	painted := func(e button.Emphasis) (image.Rectangle, int) {
		var h int
		shot := golden.Capture(t, size, onWindowSurface(colors, func(gtx layout.Context) layout.Dimensions {
			off := op.Offset(image.Pt(margin, margin)).Push(gtx.Ops)
			defer off.Pop()
			gtx.Constraints.Max = gtx.Constraints.Max.Sub(image.Pt(2*margin, 2*margin))
			dims := button.Render(
				shaper, "Click me",
				colors, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
				button.RenderState{Emphasis: e},
			)(gtx)
			h = dims.Size.Y
			return dims
		}))
		if shot == nil {
			return image.Rectangle{}, 0 // headless unavailable; Capture called t.Skip
		}
		return paintedBounds(shot, colors.WindowBackground), h
	}

	tonal, tonalH := painted(button.Tonal)
	filled, filledH := painted(button.Filled)
	if tonalH == 0 || filledH == 0 {
		return
	}
	if got, want := tonal.Dy(), tonalH; got != want {
		t.Errorf("the Tonal button paints %d rows and reports %d: it is painting outside the box it reports", got, want)
	}
	if tonal.Min.Y != margin {
		t.Errorf("the Tonal button's first painted row is y=%d, want y=%d — the top of the box it was placed in", tonal.Min.Y, margin)
	}
	if got, want := tonal.Dy(), filled.Dy(); got != want {
		t.Errorf("the Tonal button paints %d rows against the Filled button's %d; the two draw the same control height", got, want)
	}
}

func paintedBounds(shot *image.RGBA, surface color.NRGBA) image.Rectangle {
	b := shot.Bounds()
	out := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bb, a := shot.At(x, y).RGBA()
			if uint8(r>>8) == surface.R && uint8(g>>8) == surface.G && uint8(bb>>8) == surface.B && uint8(a>>8) == surface.A {
				continue
			}
			if x < out.Min.X {
				out.Min.X = x
			}
			if y < out.Min.Y {
				out.Min.Y = y
			}
			if x >= out.Max.X {
				out.Max.X = x + 1
			}
			if y >= out.Max.Y {
				out.Max.Y = y + 1
			}
		}
	}
	return out
}
