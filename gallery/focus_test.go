package main

import (
	"image"
	stdcolor "image/color"
	"slices"
	"strings"
	"testing"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/button"
	"github.com/vibrantgio/components/chip"
	"github.com/vibrantgio/components/gallery/inventory"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/input"
	"github.com/vibrantgio/components/picker"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// These numbers belong to the sheet rather than to a component: a specimen
// pads itself and nothing around it.
const (
	focusSheetW           = 800 // the capture's width in px, at 1 px per dp
	focusPanePadX unit.Dp = 16  // air a surface pane holds left and right
	focusPanePadY unit.Dp = 14  // air a surface pane holds above and below
	focusCaptionW unit.Dp = 132 // the column the surface's name is set in
	focusCellGap  unit.Dp = 14  // space between two specimens
	focusFieldW   unit.Dp = 150 // the width the text field is laid out at
	focusButtonW  unit.Dp = 108 // the width the button is laid out at
	focusTriggerW unit.Dp = 150 // the width the dropdown trigger is bounded to
)

type surface struct {
	name string
	fill stdcolor.NRGBA
}

// Three fills rather than one, because the claim under review is that the ring
// does not move with the surface. The focus ring carries a coverage rather
// than a colour, so every cell has to say what it is composited onto or the
// ring lands on the window's surface whatever the pane under it is painted in.
// A row drawn twice at one fill is one test drawn twice and says nothing the
// first row did not, so coinciding fills, such as the card and the
// chrome material in the light appearance, are shown as the one row they are,
// named for both surfaces.
func focusSurfaces(c tokens.PlatformColors) []surface {
	var rows []surface
	for _, s := range []surface{
		{"On the content", c.ControlBackground},
		{"On a card", c.CardFill},
		{"In the chrome", c.SidebarMaterial},
	} {
		if i := slices.IndexFunc(rows, func(r surface) bool { return r.fill == s.fill }); i >= 0 {
			rows[i].name += ", " + strings.ToLower(s.name[:1]) + s.name[1:]
			continue
		}
		rows = append(rows, s)
	}
	return rows
}

// One image per appearance rather than one per surface, because the claim is
// about what the rows share; a per-surface image would show each row agreeing
// with itself and say nothing about the next.
func TestFocusedSpecimensGolden(t *testing.T) {
	for _, sc := range schemes() {
		sheet := focusSheet(t, sc.colors)
		size := measure(sc.colors, sheet, focusSheetW, 1<<20)
		golden.Render(t, "focus-"+sc.name, size, onBackground(sc.colors, sheet))
	}
}

func focusSheet(t *testing.T, c tokens.PlatformColors) layout.Widget {
	t.Helper()
	shaper := tokens.DefaultTypography.DeterministicShaper()
	surfaces := focusSurfaces(c)
	rows := make([]layout.Widget, 0, len(surfaces))
	for _, lv := range surfaces {
		rows = append(rows, focusPane(c, lv.name, lv.fill, shaper))
	}
	return inventory.Column(rows)
}

// The caption stands inside the pane rather than beside it: a label naming a
// surface while sitting on a different one is a label about the row and not
// about the surface.
func focusPane(c tokens.PlatformColors, name string, fill stdcolor.NRGBA, shaper *text.Shaper) layout.Widget {
	specimens := []layout.Widget{
		fixedWidth(focusButtonW, button.Render(shaper, "Button", c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			button.RenderState{Focused: true, Surface: fill})),
		fixedWidth(focusFieldW, input.Render(shaper, "Field", c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			input.RenderState{Focused: true, Surface: fill})),
		input.RenderCheckbox(shaper, c, tokens.Spacing, tokens.DefaultTypography.SystemFont,
			input.CheckboxRenderState{Focused: true, Surface: fill}),
		bounded(120, chip.Render(shaper, "Chip", chip.Assist, nil, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			chip.RenderState{Focused: true, Surface: fill})),
		// The trigger states no surface: it carries a fill of its own, so
		// its ring composites onto that rather than onto the pane.
		fixedWidth(focusTriggerW, picker.RenderField(shaper, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			picker.FieldState{Focused: true, Options: []string{"Apple", "Banana"}})),
	}
	body := func(gtx layout.Context) layout.Dimensions {
		cs := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(focusCaptionW)
			gtx.Constraints.Max.X = gtx.Dp(focusCaptionW)
			return inventory.LabelAt(gtx, shaper, name, vgcolor.Flatten(c.SecondaryLabel, fill), 11, font.Font{})
		})}
		for _, w := range specimens {
			cs = append(cs, layout.Rigid(hspace(focusCellGap)), layout.Rigid(w))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cs...)
	}
	return paneOn(fill, inset(focusPanePadX, focusPanePadY, body))
}

func paneOn(fill stdcolor.NRGBA, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		dims := w(gtx)
		call := m.Stop()
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: dims.Size}.Op())
		call.Add(gtx.Ops)
		return dims
	}
}

func inset(x, y unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: x, Right: x, Top: y, Bottom: y}.Layout(gtx, w)
	}
}

func hspace(d unit.Dp) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Dp(d), 0)}
	}
}

// The bound is a cap and not a demand: a chip is sized to its own content and
// would report a banner's width if handed one.
func bounded(d unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		gtx.Constraints.Max.X = gtx.Dp(d)
		return w(gtx)
	}
}

func fixedWidth(d unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(d)
		gtx.Constraints.Max.X = gtx.Dp(d)
		return w(gtx)
	}
}
