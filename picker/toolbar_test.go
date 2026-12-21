package picker_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/picker"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// The frame is painted in the surface's fill, because the separation
// between the control and its band is what the images are for. The control
// is inset, so the images show whether a ring, a shadow or a stray
// half-pixel of rim spills outside the box the control reported.
const goldenInset = 12

func onSurface(fill color.NRGBA, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return layout.UniformInset(unit.Dp(goldenInset)).Layout(gtx, w)
	}
}

// A toolbar band has no fill of its own on this platform: it continues the
// fill of the region under it. MEASURED, finder-window-untinted-dark.png:
// #1c1c1c over the sidebar and #1e1e1e over the content.
var goldenSurfaces = []struct {
	name string
	fill func(tokens.PlatformColors) color.NRGBA
}{
	{"chrome", func(p tokens.PlatformColors) color.NRGBA { return p.SidebarMaterial }},
	{"content", func(p tokens.PlatformColors) color.NRGBA { return p.ControlBackground }},
}

var goldenSchemes = []struct {
	name string
	p    tokens.PlatformColors
}{
	{"light", tokens.PlatformLight},
	{"dark", tokens.PlatformDark},
}

// goldenSize is an image comfortably larger than the trigger, so the stored
// image carries the host surface around the control as well as the control:
// the separation is the thing under test and it cannot be seen in a crop of
// the fill.
var goldenSize = image.Pt(220, 60)

// toolbarTitle is what every stored toolbar image says. It is a two-part model
// name because that is the value the chrome variant's trigger carries in
// practice, and its width is what the images were recorded at.
const toolbarTitle = "OpenAI · gpt-5.5"

func toolbar(t *testing.T, p tokens.PlatformColors, s picker.ToolbarState) layout.Widget {
	t.Helper()
	return picker.RenderToolbar(defaultShaper(t), toolbarTitle, p,
		tokens.Spacing, tokens.DefaultTypography.SystemFont,
		tokens.Comfortable, s)
}

func TestToolbarGoldenOnEverySurface(t *testing.T) {
	for _, sc := range goldenSchemes {
		for _, g := range goldenSurfaces {
			name := "toolbar-" + sc.name + "-" + g.name
			t.Run(name, func(t *testing.T) {
				w := toolbar(t, sc.p, picker.ToolbarState{})
				golden.Render(t, name, goldenSize, onSurface(g.fill(sc.p), w))
			})
		}
	}
}

// The focused image matters most: the ring replaces the rim at the
// trigger's corner too, so a ring drawn at the pill's Full radius over a
// rounded-rect fill shows here as a ring that misses its corners.
func TestToolbarStateGolden(t *testing.T) {
	states := []struct {
		name string
		s    picker.ToolbarState
	}{
		{"hovered", picker.ToolbarState{Hovered: true}},
		{"pressed", picker.ToolbarState{Pressed: true}},
		{"focused", picker.ToolbarState{Focused: true}},
	}
	for _, sc := range goldenSchemes {
		for _, st := range states {
			name := "toolbar-" + sc.name + "-" + st.name
			t.Run(name, func(t *testing.T) {
				w := toolbar(t, sc.p, st.s)
				golden.Render(t, name, goldenSize, onSurface(sc.p.SidebarMaterial, w))
			})
		}
	}
}

func TestToolbarDrawsAtTheDensityTable(t *testing.T) {
	shaper := defaultShaper(t)
	box := image.Pt(1000, 1000)
	for _, d := range []struct {
		name string
		d    tokens.Density
		ts   tokens.TextStyle
		want int
	}{
		{"comfortable", tokens.Comfortable, tokens.DefaultTypography.SystemFont, 36},
		{"compact", tokens.Compact, tokens.DefaultTypography.SmallSystemFont, 36},
	} {
		t.Run(d.name, func(t *testing.T) {
			trigger := measure(t, box, picker.RenderToolbar(shaper, "Model", tokens.PlatformLight,
				tokens.Spacing, d.ts, d.d, picker.ToolbarState{})).Size
			if trigger.Y != d.want {
				t.Errorf("toolbar height %d, want the density's toolbar control height %d",
					trigger.Y, d.want)
			}
			if trigger.X >= box.X {
				t.Errorf("toolbar measured %d dp wide in a %d dp box: it is sized to its value", trigger.X, box.X)
			}
		})
	}
}

func TestToolbarMarkIsSteadyAcrossTheWalk(t *testing.T) {
	box := image.Pt(1000, 1000)
	size := func(s picker.ToolbarState) image.Point {
		return measure(t, box, toolbar(t, tokens.PlatformDark, s)).Size
	}
	rest := size(picker.ToolbarState{})
	for _, tc := range []struct {
		name string
		s    picker.ToolbarState
	}{
		{"hovered", picker.ToolbarState{Hovered: true}},
		{"pressed", picker.ToolbarState{Pressed: true}},
		{"focused", picker.ToolbarState{Focused: true}},
	} {
		if got := size(tc.s); got != rest {
			t.Errorf("%s toolbar measures %v, resting %v: the trigger's mark is fixed and its box must not move",
				tc.name, got, rest)
		}
	}
}

// Each overlay is resolved against the fill, because the platform
// composites a coverage in encoded sRGB and Gio's rasterizer would not.
func TestToolbarFillIsThePlatformsOverlay(t *testing.T) {
	for _, sc := range goldenSchemes {
		t.Run(sc.name, func(t *testing.T) {
			fill := sc.p.ToolbarControlFill
			for _, tc := range []struct {
				name  string
				state tokens.State
				want  color.NRGBA
			}{
				{"at rest", tokens.StateNormal, fill},
				{"hovered", tokens.StateHover, vgcolor.Flatten(sc.p.HoverOverlay, fill)},
				{"pressed", tokens.StatePressed, vgcolor.Flatten(sc.p.PressOverlay, fill)},
			} {
				if got := picker.ToolbarFill(sc.p, tc.state); got != tc.want {
					t.Errorf("%s: ToolbarFill = %v, want %v", tc.name, got, tc.want)
				}
			}
		})
	}
}
