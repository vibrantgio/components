package button_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/button"
	golden "github.com/vibrantgio/components/golden"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// The chrome material is the band a toolbar control stands in everywhere in
// this library.
func onChrome(p tokens.PlatformColors, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, p.SidebarMaterial, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return w(gtx)
	}
}

var chromeStates = []struct {
	name  string
	state button.RenderState
}{
	{"normal", button.RenderState{Variant: button.Chrome}},
	{"hovered", button.RenderState{Variant: button.Chrome, Hovered: true}},
	{"pressed", button.RenderState{Variant: button.Chrome, Pressed: true}},
	{"focused", button.RenderState{Variant: button.Chrome, Focused: true}},
	{"disabled", button.RenderState{Variant: button.Chrome, Disabled: true}},
	{"checked", button.RenderState{Variant: button.Chrome, Checked: true}},
}

func TestChromeButtonGolden(t *testing.T) {
	size := image.Pt(120, 90)
	for _, sc := range []struct {
		name   string
		colors tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		for _, st := range chromeStates {
			name := "chrome-" + sc.name + "-" + st.name
			t.Run(name, func(t *testing.T) {
				s := st.state
				s.Surface = sc.colors.SidebarMaterial
				w := button.RenderBordered(crossIcon, sc.colors, tokens.Radius, tokens.Comfortable, s)
				golden.Render(t, name, size, onChrome(sc.colors, centred(w)))
			})
		}
	}
}

// The control stands clear of the frame's edges so the shadow it casts has room
// in the recorded image.
func centred(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defer op.Offset(image.Pt(40, 27)).Push(gtx.Ops).Pop()
		return w(gtx)
	}
}

func TestChromeButtonIsTheMeasuredControl(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(200, 200)),
		Ops:         &ops,
	}
	dims := button.RenderBordered(crossIcon, tokens.PlatformLight, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome})(gtx)
	if want := int(tokens.Comfortable.ToolbarControlHeight); dims.Size.Y != want {
		t.Errorf("chrome button height = %d, want the toolbar control's %d", dims.Size.Y, want)
	}
	if dims.Size.Y == int(tokens.Comfortable.ControlHeight) {
		t.Errorf("chrome button height = %d, the dialog control's; the platform draws a toolbar control taller", dims.Size.Y)
	}
	if want := 38; dims.Size.X != want {
		t.Errorf("chrome button width = %d, want the measured %d", dims.Size.X, want)
	}
}

// The shadow darkens the band more under the control than over it, because the
// rectangle casting it is sunk below the control.
func TestChromeButtonCastsTheMeasuredShadow(t *testing.T) {
	for _, sc := range []struct {
		name   string
		colors tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		t.Run(sc.name, func(t *testing.T) {
			p := sc.colors
			w := button.RenderBordered(crossIcon, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome, Surface: p.SidebarMaterial})
			img := golden.Capture(t, image.Pt(120, 90), onChrome(p, centred(w)))
			at := func(x, y int) color.NRGBA {
				r, g, b, a := img.At(x, y).RGBA()
				return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
			}
			band := p.SidebarMaterial
			// The control runs y 27–62 at x 40–77, so these rows are one under
			// it and one over it.
			under, over := at(59, 63), at(59, 26)
			if under == band {
				t.Errorf("the row under the control reads the bare band %v; the platform's control darkens it", under)
			}
			if want := vgcolor.Flatten(p.ToolbarControlShadow.Peak, band); under != want {
				t.Errorf("the row under the control = %v, want the band under this shadow's peak %v", under, want)
			}
			// In the dark appearance the ramp rounds away against a band this
			// dark, which is what the platform's own captures show: the dark
			// control is told from its band by its fill and its rim.
			if darken(band, over) >= darken(band, under) {
				t.Errorf("the row over the control (%v) is no lighter than the row under it (%v); the shadow is sunk below the control", over, under)
			}
			if sc.name == "light" && over == band {
				t.Errorf("the row over the control reads the bare band %v; the light shadow reaches over the control too", over)
			}
		})
	}
}

// MEASURED, finder-window-untinted-{dark,light}.png, the chosen segment of
// Finder's four-segment view control: 32 by 26 in a 37 px segment of a 36 px
// control, its fill #494949 over #262626 dark and #dedede over #f7f7f7 light.
func TestChromeButtonDrawsTheMeasuredCheckedPatch(t *testing.T) {
	for _, sc := range []struct {
		name   string
		colors tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		t.Run(sc.name, func(t *testing.T) {
			p := sc.colors
			s := button.RenderState{Variant: button.Chrome, Checked: true, Surface: p.SidebarMaterial}
			w := button.RenderBordered(nil, p, tokens.Radius, tokens.Comfortable, s)
			img := golden.Capture(t, image.Pt(120, 90), onChrome(p, centred(w)))
			at := func(x, y int) color.NRGBA {
				r, g, b, a := img.At(x, y).RGBA()
				return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
			}
			// The control runs y 27–62 at x 40–77, and the patch leaves the row
			// two inside the control's top edge to the fill.
			patch := vgcolor.Flatten(p.ToolbarCheckedOverlay, p.ToolbarControlFill)
			if got := at(59, 44); got != patch {
				t.Errorf("the checked control's middle reads %v, want the platform's checked patch %v", got, patch)
			}
			if got := at(59, 29); got != p.ToolbarControlFill {
				t.Errorf("two rows inside the control's top edge reads %v, want its own fill %v — the patch stands clear of the control's box", got, p.ToolbarControlFill)
			}
			rest := button.RenderBordered(nil, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome, Surface: p.SidebarMaterial})
			off := golden.Capture(t, image.Pt(120, 90), onChrome(p, centred(rest)))
			if golden.PixelDiff(img, off) == 0 {
				t.Error("the checked control draws exactly what the resting one draws; a control that records a state has to show it")
			}
		})
	}
}

func TestChromeIgnoresEmphasis(t *testing.T) {
	size := image.Pt(120, 90)
	p := tokens.PlatformLight
	base := golden.Capture(t, size, onChrome(p, centred(
		button.RenderBordered(crossIcon, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome}))))
	for _, e := range []button.Emphasis{button.Tonal, button.Ghost} {
		got := golden.Capture(t, size, onChrome(p, centred(
			button.RenderBordered(crossIcon, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome, Emphasis: e}))))
		if n := golden.PixelDiff(base, got); n != 0 {
			t.Errorf("the %s emphasis moves %d pixel(s) of the chrome variant; the platform draws one bordered toolbar control", e, n)
		}
	}
}

func TestVariantNamesAreTheVocabularys(t *testing.T) {
	if got := button.Form.String(); got != "form" {
		t.Errorf("Form.String() = %q, want %q", got, "form")
	}
	if got := button.Chrome.String(); got != "chrome" {
		t.Errorf("Chrome.String() = %q, want %q", got, "chrome")
	}
	if button.Form != 0 {
		t.Errorf("Form = %d, want the zero value: a button among content is what a button is by default", button.Form)
	}
}

func darken(band, got color.NRGBA) int { return int(band.R) - int(got.R) }

// A control's drop shadow is painted after every column of the window has laid
// out, so a column drawn after the band cannot cover the part of the shadow
// that reaches past the band's lower edge. One opaque rectangle stands where a
// window's content column stands, from the band's foot down, drawn after the
// band.
func TestTheChromeShadowSurvivesWhatIsDrawnAfterIt(t *testing.T) {
	// The control runs y 27–62 at x 40–77, so the band's own foot is the row
	// after it.
	const bandFoot = 63
	p := tokens.PlatformLight
	w := button.RenderBordered(crossIcon, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome, Surface: p.SidebarMaterial})
	column := func(gtx layout.Context) layout.Dimensions {
		dims := onChrome(p, centred(w))(gtx)
		paint.FillShape(gtx.Ops, p.TextBackground,
			clip.Rect(image.Rect(0, bandFoot, gtx.Constraints.Max.X, gtx.Constraints.Max.Y)).Op())
		return dims
	}
	img := golden.Capture(t, image.Pt(120, 90), column)
	prev := -1
	for y := bandFoot; y < bandFoot+8; y++ {
		got := int(img.RGBAAt(59, y).R)
		if got >= int(p.TextBackground.R) {
			t.Fatalf("row %d under the band reads the bare column %d; the column covered the shadow", y, got)
		}
		if prev >= 0 && got < prev {
			t.Errorf("row %d reads %d against row %d's %d; the ramp deepens away from the control", y, got, y-1, prev)
		}
		prev = got
	}
}

// The reach past the band belongs to the window, so a control standing inside a
// column that clips its contents still casts its whole shadow. A column that
// cut it would leave one control's shadow shorter than its neighbour's.
func TestTheChromeShadowIsCutByTheWindowAndNotByItsColumn(t *testing.T) {
	// The column is cut two columns past the control's own trailing edge at
	// x=77, well inside the shadow's reach.
	const columnEdge = 79
	p := tokens.PlatformLight
	w := button.RenderBordered(crossIcon, p, tokens.Radius, tokens.Comfortable, button.RenderState{Variant: button.Chrome, Surface: p.SidebarMaterial})
	inColumn := func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, p.SidebarMaterial, clip.Rect{Max: gtx.Constraints.Max}.Op())
		defer clip.Rect(image.Rect(0, 0, columnEdge, gtx.Constraints.Max.Y)).Push(gtx.Ops).Pop()
		return centred(w)(gtx)
	}
	img := golden.Capture(t, image.Pt(120, 90), inColumn)
	// Row 45 is the control's own middle row, two columns past the boundary.
	if got := img.RGBAAt(columnEdge+2, 45); got.R >= p.SidebarMaterial.R {
		t.Errorf("the band beside the control at x=%d reads %v, the bare material; the column cut the shadow off",
			columnEdge+2, got)
	}
	if got := img.RGBAAt(columnEdge+2, 45); got.R == p.ToolbarControlFill.R && got.G == p.ToolbarControlFill.G && got.B == p.ToolbarControlFill.B {
		t.Error("the control's own fill crossed its column's edge; only the shadow is the window's")
	}
}
