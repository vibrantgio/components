package inventory

import (
	"fmt"
	"image"
	"image/color"
	"reflect"
	"runtime"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/input"
	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/pagination"
	"github.com/vibrantgio/components/paragraph"
	"github.com/vibrantgio/components/picker"
	"github.com/vibrantgio/components/progress"
	"github.com/vibrantgio/components/scrollarea"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/components/toast"
	"github.com/vibrantgio/components/tooltip"
	"github.com/vibrantgio/markdown"
	"github.com/vibrantgio/markdown/highlight"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"

	"github.com/vibrantgio/components/alert"
	"github.com/vibrantgio/components/badge"
	"github.com/vibrantgio/components/breadcrumb"
	"github.com/vibrantgio/components/button"
	"github.com/vibrantgio/components/chip"
	ivgraster "github.com/vibrantgio/ivg/raster/gio"
)

type Section struct {
	// The name is unique across the whole inventory: a stored image of the
	// section is filed under it.
	Name  string
	Title string
	// Body is bounded by its own slot, never by the page: several patterns
	// expand into whatever constraints they are given, and an unbounded one
	// would take the column with it.
	Body layout.Widget
	// Height is what the body measures on its own, so that the row's margin is
	// the whole of the distance between one family and the next. A body that
	// expands into whatever it is handed measures nothing of its own, and its
	// slot is the size the family is worth showing at.
	Height unit.Dp
}

type Group struct {
	Name     string
	Sections []Section
}

// Build one and keep it: a change of set is a new slice of section values,
// never a new Inventory. The reading sample is parsed once, never per frame and
// never per set. Re-parsing would orphan every scroll and hover position the
// document holds, which it keys on block pointers.
type Inventory struct {
	shaper *text.Shaper

	rows    []string
	bars    []string
	listSt  *list.State
	barList layout.List
	barSt   *scrollbar.State
	// The search specimen keeps its own list and bar so that scrolling the
	// plain scrollbar above it does not move it.
	foundList layout.List
	foundSt   *scrollbar.State
	areaSt    *scrollarea.State

	marks *icons.Set
	reg   *icon.Registry
	// The icon carries its own palette, which on a dark surface would be a
	// black disc on black, so each foreground colour gets it recoloured. Keying
	// on the colour rather than clearing the cache lets a change of set cost
	// one raster instead of one per frame.
	ivg map[color.NRGBA]layout.Widget

	doc *markdown.Document
	// Without the band, then with it.
	searchDocs [2]*markdown.Document

	codeStyles highlight.StylePair

	// Nil means the fading bar that markdown's own style draws.
	windowBar *scrollbar.Style

	// Empty is DefaultTypography.
	typo tokens.Typography

	// The close targets are real ones that the pointer and the keyboard can
	// reach. Their clicks are drained and dropped: an inventory that let a
	// specimen dismiss itself would leave a hole where the family it
	// demonstrates used to be.
	badgeDismiss [2]widget.Clickable
}

// The parsed documents stay; only Code and the extra faces that a named code
// face appends change at the next layout. The empty value is DefaultTypography.
func (inv *Inventory) SetTypography(t tokens.Typography) { inv.typo = t }

// The parsed documents stay. A code-face change needs the matching collection;
// the documents do not.
func (inv *Inventory) SetShaper(s *text.Shaper) {
	if s != nil {
		inv.shaper = s
	}
}

func (inv *Inventory) typography() tokens.Typography {
	if inv.typo.Code.Typeface == "" {
		return tokens.DefaultTypography
	}
	return inv.typo
}

func New(shaper *text.Shaper) *Inventory { return NewForOS(shaper, runtime.GOOS) }

// The marks are per-platform by design, so a capture meant to come out the same
// bytes on every machine has to name the platform it is of.
func NewForOS(shaper *text.Shaper, goos string) *Inventory {
	inv := &Inventory{
		shaper:    shaper,
		typo:      tokens.DefaultTypography,
		listSt:    list.NewState(),
		barList:   layout.List{Axis: layout.Vertical},
		foundList: layout.List{Axis: layout.Vertical},
		foundSt:   scrollbar.NewState(),
		barSt:     scrollbar.NewState(),
		areaSt:    scrollarea.NewState(),
		marks:     icons.New(goos),
		reg:       icon.New(),
		doc:       markdown.NewDocument(markdown.Parse([]byte(readingSample))),
	}
	inv.rows = make([]string, 40)
	inv.bars = make([]string, 40)
	for i := range inv.rows {
		inv.rows[i] = fmt.Sprintf("Row %d — a virtual list lays out only what shows", i+1)
		inv.bars[i] = fmt.Sprintf("Line %d of %d — content the bar beside it measures", i+1, len(inv.rows))
	}
	inv.reg.Register("info", icon.FromIVG(ActionInfoIVG))
	inv.ivg = map[color.NRGBA]layout.Widget{}
	return inv
}

func (inv *Inventory) vectorIcon(foreground color.NRGBA) layout.Widget {
	if w, ok := inv.ivg[foreground]; ok {
		return w
	}
	blank := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Dp(40), gtx.Dp(40))}
	}
	w := blank
	if ic, ok := inv.reg.Icon("info"); ok {
		if built, err := ivgraster.Widget(ic.IVG(), 40, 40, ivgraster.WithColors(foreground)); err == nil {
			w = built
		}
	}
	inv.ivg[foreground] = w
	return w
}

func (inv *Inventory) Groups(c tokens.PlatformColors) []Group {
	return []Group{
		{Name: "Foundations", Sections: inv.Foundations(c)},
		{Name: "Components", Sections: inv.Components(c)},
		{Name: "Patterns", Sections: inv.Patterns(c)},
		{Name: "Markdown", Sections: inv.Reading(c)},
	}
}

// The surface is stated because the platform's labels, seams and overlays carry
// a coverage and not a colour, so anything drawn here has to name what it is
// composited onto.
func SectionSurface(c tokens.PlatformColors) color.NRGBA { return c.ControlBackground }

// On macOS 26 the chrome material is the content's fill exactly in the light
// appearance, so the chrome rows are told apart by their seams there and by the
// fill in the dark one.
func ChromeSurface(c tokens.PlatformColors) color.NRGBA { return c.SidebarMaterial }

// The label and the secondary label are flattened onto the section's fill in
// encoded sRGB, which is where the platform composites a coverage.
func sectionText(c tokens.PlatformColors) color.NRGBA {
	return vgcolor.Flatten(c.Label, SectionSurface(c))
}

func sectionMuted(c tokens.PlatformColors) color.NRGBA {
	return vgcolor.Flatten(c.SecondaryLabel, SectionSurface(c))
}

func (inv *Inventory) Foundations(c tokens.PlatformColors) []Section {
	return []Section{
		{
			Name:   "foundations-platform",
			Title:  "Colours — the platform's colours, every name in both appearances",
			Height: platformBlockH,
			Body:   inv.platformColors(c),
		},
		{
			Name: "foundations-type", Title: "Typography — every typography role, its name and size beside a line set in it", Height: 442,
			Body: inv.typeScale(c),
		},
	}
}

type PlatformRow struct {
	Name  string
	Light color.NRGBA
	Dark  color.NRGBA
}

// The fields are read by reflection rather than listed, so a name added to the
// set appears on this page without an edit here.
func PlatformColorRows() []PlatformRow {
	t := reflect.TypeOf(tokens.PlatformColors{})
	light := reflect.ValueOf(tokens.PlatformLight)
	dark := reflect.ValueOf(tokens.PlatformDark)
	rows := make([]PlatformRow, 0, t.NumField())
	for i := range t.NumField() {
		rows = append(rows, PlatformRow{
			Name:  t.Field(i).Name,
			Light: platformFieldColor(light.Field(i)),
			Dark:  platformFieldColor(dark.Field(i)),
		})
	}
	return rows
}

// A shadow shows as its coverage at the edge of the rectangle it is cast from,
// and an edge as the coverage along its sides, the page being a page of
// colours.
func platformFieldColor(v reflect.Value) color.NRGBA {
	switch f := v.Interface().(type) {
	case color.NRGBA:
		return f
	case tokens.DropShadow:
		return f.Peak
	case tokens.ShadowCurve:
		return f.Alpha[0]
	case tokens.Edge:
		return f.Side
	}
	return color.NRGBA{}
}

// A name that is a coverage rather than a colour reads correctly only over what
// is beneath it, so the page shows the coverage rather than hiding it in a
// swatch.
func Hex(v color.NRGBA) string {
	out := fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
	if v.A != 0xff {
		out += fmt.Sprintf(" · %d%%", int(float64(v.A)/255*100+0.5))
	}
	return out
}

// The name column is as wide as the longest field name in the set, and the row
// pitch is the caption's line box.
const (
	platformNameW  unit.Dp = 226
	platformValueW unit.Dp = 136
	platformSwatch unit.Dp = 22
	platformRowH   unit.Dp = 22
	platformColGap unit.Dp = 16
)

var platformBlockH = unit.Dp(len(PlatformColorRows())+1) * platformRowH

// Both appearances stand on one row: the alpha-carrying names are only legible
// as a pair. A coverage is shown over its own appearance's content plane: white
// at 0.85 is what a dark label is, and over the light page it would read as
// very nearly nothing.
func (inv *Inventory) platformColors(c tokens.PlatformColors) layout.Widget {
	rows := PlatformColorRows()
	head := sectionMuted(c)
	body := sectionText(c)
	edge := vgcolor.Flatten(c.Separator, SectionSurface(c))
	return func(gtx layout.Context) layout.Dimensions {
		cell := func(label string, w unit.Dp, col color.NRGBA) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(w)
				gtx.Constraints.Max.X = gtx.Dp(w)
				return LabelAt(gtx, inv.shaper, label, col, 11, font.Font{})
			})
		}
		swatchCell := func(v, plane color.NRGBA) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				sz := image.Pt(gtx.Dp(platformSwatch), gtx.Dp(platformSwatch)-2)
				paint.FillShape(gtx.Ops, vgcolor.Flatten(v, plane), clip.Rect{Max: sz}.Op())
				swatchBorder(gtx, edge, sz, 1)
				return layout.Dimensions{Size: sz}
			})
		}
		line := func(children ...layout.FlexChild) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = gtx.Dp(platformRowH)
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
			})
		}
		gap := func() layout.FlexChild { return layout.Rigid(complayout.HSpacer(float32(platformColGap))) }

		cs := make([]layout.FlexChild, 0, len(rows)+1)
		cs = append(cs, line(
			cell("Platform name", platformNameW, head), gap(),
			cell("", platformSwatch, head), gap(),
			cell("Light", platformValueW, head), gap(),
			cell("", platformSwatch, head), gap(),
			cell("Dark", platformValueW, head),
		))
		for _, r := range rows {
			r := r
			cs = append(cs, line(
				cell(r.Name, platformNameW, body), gap(),
				swatchCell(r.Light, tokens.PlatformLight.ControlBackground), gap(),
				cell(Hex(r.Light), platformValueW, body), gap(),
				swatchCell(r.Dark, tokens.PlatformDark.ControlBackground), gap(),
				cell(Hex(r.Dark), platformValueW, body),
			))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) typeScale(c tokens.PlatformColors) layout.Widget {
	typo := inv.typography()
	// The whole scale, not a sample of it: a role that is not on the page
	// is a role nobody judges the theme on.
	roles := []struct {
		name  string
		style tokens.TextStyle
	}{
		{"LargeTitle", typo.LargeTitle},
		{"Title1", typo.Title1},
		{"Title2", typo.Title2},
		{"Title3", typo.Title3},
		{"Headline", typo.Headline},
		{"Subheadline", typo.Subheadline},
		{"Body", typo.Body},
		{"Callout", typo.Callout},
		{"Footnote", typo.Footnote},
		{"Caption1", typo.Caption1},
		{"Caption2", typo.Caption2},
		{"SystemFont", typo.SystemFont},
		{"SmallSystemFont", typo.SmallSystemFont},
		{"EmptyStateLine", typo.EmptyStateLine},
		{"Code", typo.Code},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, len(roles))
		for _, r := range roles {
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(170)
						gtx.Constraints.Max.X = gtx.Dp(170)
						return LabelAt(gtx, inv.shaper,
							fmt.Sprintf("%s · %gsp", r.name, r.style.Size),
							sectionMuted(c), 11, font.Font{})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						// The token scale numbers weights the way CSS does, and
						// Gio's is centred on zero, so the two are converted
						// and not assigned: Gio reads a raw 500 as Black.
						f := font.Font{
							Typeface: font.Typeface(r.style.Typeface),
							Weight:   tokens.FontWeight(r.style.Weight),
						}
						return LabelAt(gtx, inv.shaper, "Vibrant Gio", sectionText(c), unit.Sp(r.style.Size), f)
					}),
				)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) Components(c tokens.PlatformColors) []Section {
	return []Section{
		{Name: "components-button", Title: "Button — rest, hover, focus, press, disabled", Height: 36,
			Body: inv.buttonRow(c)},
		{Name: "components-button-emphasis", Title: "Button — the three emphases at rest, and the icon-only face", Height: 36,
			Body: inv.emphasisButtonRow(c)},
		{Name: "components-button-pinned", Title: "Button — the theme's own fill, and one pinned from outside the set", Height: 36,
			Body: inv.pinnedButtonRow(c)},
		// The slot is the toolbar control's own height plus the room its drop
		// shadow reaches into the band under it.
		{Name: "components-button-chrome", Title: "Button — the chrome variant, a symbol in the platform's bordered toolbar control, at rest, under the pointer, held, focused and switched off", Height: 68,
			Body: inv.chromeButtonRow(c)},
		{Name: "components-chip", Title: "Chip — the four purposes on three surfaces, then rest, hover, press and focus", Height: chipBlockH,
			Body: inv.chipBlock(c)},
		{Name: "components-badge", Title: "Badge — the five statuses, the three utterances, the disc, and the close mark", Height: badgeBlockH,
			Body: inv.badgeBlock(c)},
		{Name: "components-alert", Title: "Alert — info, success, warning, error", Height: 248,
			Body: inv.alerts(c)},
		// The cast shadow that says the toast floats belongs to whatever places
		// it, so it shows up in the notifications specimen and not in this one.
		{Name: "components-toast", Title: "Toast — the transient message at every status role, over the surface it floats on", Height: 192,
			Body: inv.toasts(c)},
		// The slot holds the trigger's whole square plus the bubble that hangs
		// above it: a slot cut to the bubble alone shears it off at the band's
		// edge.
		{Name: "components-tooltip", Title: "Tooltip — shown above its trigger", Height: 96,
			Body: inv.tooltip(c)},
		// The slot is the region shape's own frame: the indicator, the gap
		// and the text's line, with room above and below to show that the
		// group is centred in it.
		{Name: "components-progress", Title: "Progress — the indeterminate indicator alone, in a row with its text at the leading end, and above its text in a region whose content is arriving", Height: progressBlockH,
			Body: inv.progressBlock(c)},
		{Name: "components-textfield", Title: "Text field — rest, focused, disabled", Height: 60,
			Body: inv.textFieldRow(c)},
		// The slot holds the toolbar recess's own drop shadow as well as the
		// controls: that shadow reaches 23 px past the control and a slot cut
		// to the controls alone runs it into the heading below.
		{Name: "components-searchfield", Title: "Search field — at rest, holding a query with its clear mark, and the recess it takes on chrome", Height: 84,
			Body: inv.searchFieldRow(c)},
		{Name: "components-findbar", Title: "Find bar — the search field, the previous and next control and Done in their find bar variants, holding a query and empty", Height: 70,
			Body: inv.findBarRow(c)},
		{Name: "components-checkbox", Title: toggleSectionTitle, Height: 174,
			Body: inv.toggleRow(c)},
		{Name: "components-picker", Title: "Picker — the form trigger at rest, under the pointer, held, focused and switched off, then open with its menu standing over it, beside the chrome toolbar at rest and under the pointer", Height: 200,
			Body: inv.pickerRow(c)},
		{Name: "components-breadcrumb", Title: "Breadcrumb — three segments, the earlier ones links and the last the current location", Height: 20,
			Body: inv.breadcrumb(c)},
		{Name: "components-pagination", Title: "Pagination — page four of nine", Height: 36,
			Body: inv.pagination(c)},
		{Name: "components-scrollarea", Title: "Scroll area — content past an edge is clipped at the edge, and the bar says there is more", Height: 73,
			Body: inv.scrollAreaBlock(c)},
		{Name: "components-paragraph", Title: "Paragraph — weight, style, face, colour, size and links in one run of text", Height: 151,
			Body: inv.paragraphBlock(c)},
		{Name: "components-icon", Title: "Icon — a vector icon and the platform control marks", Height: 62,
			Body: inv.iconBlock(c)},
		{Name: "components-layout", Title: "Layout — rows, columns, spacers and insets", Height: 106,
			Body: inv.layoutBlock(c)},
		{Name: "components-list", Title: "List — a virtual list with its scrollbar in the gutter", Height: 180,
			Body: inv.listBlock(c)},
		{Name: "components-scrollbar", Title: "Scrollbar — a standalone bar beside its content", Height: 180,
			Body: inv.scrollbarBlock(c)},
		{Name: "components-scrollbar-search", Title: "Scrollbar — while a search is on, where the matches lie in the content, the current one stronger", Height: 180,
			Body: inv.scrollbarSearchBlock(c)},
	}
}

type buttonCell struct {
	title string
	st    button.RenderState
	// When set, the cell is the icon-only face and is laid out at the square
	// the density gives it: an icon button stretched to a text cell's width is
	// a text button with no text in it.
	icon func(gtx layout.Context, sizePx int, col color.NRGBA)
}

// Stated because a test that looks at one cell of a row has to know where that
// cell begins.
const (
	ButtonCellW   unit.Dp = 120
	ButtonCellGap unit.Dp = 12
)

func (inv *Inventory) buttonRow(c tokens.PlatformColors) layout.Widget {
	return inv.buttonCells(c, []buttonCell{
		{title: "Rest", st: button.RenderState{}},
		{title: "Hover", st: button.RenderState{Hovered: true}},
		{title: "Focus", st: button.RenderState{Focused: true}},
		{title: "Press", st: button.RenderState{Pressed: true}},
		{title: "Disabled", st: button.RenderState{Disabled: true}},
	})
}

// The three emphases are shown at rest only: prominence is a judgement made on
// three still buttons next to each other. The icon face is drawn at Filled
// emphasis so the square itself is visible.
func (inv *Inventory) emphasisButtonRow(c tokens.PlatformColors) layout.Widget {
	return inv.buttonCells(c, []buttonCell{
		{title: "Filled", st: button.RenderState{Emphasis: button.Filled}},
		{title: "Tonal", st: button.RenderState{Emphasis: button.Tonal}},
		{title: "Ghost", st: button.RenderState{Emphasis: button.Ghost}},
		{icon: inv.marks.Mark(icons.SidebarLeft), st: button.RenderState{Emphasis: button.Filled}},
	})
}

// The row stands on the chrome material painted behind it rather than on the
// section's own surface: the control's fill and the shadow it casts are
// measured against the band it stands in.
func (inv *Inventory) chromeButtonRow(c tokens.PlatformColors) layout.Widget {
	states := []button.RenderState{
		{Variant: button.Chrome},
		{Variant: button.Chrome, Hovered: true},
		{Variant: button.Chrome, Pressed: true},
		{Variant: button.Chrome, Focused: true},
		{Variant: button.Chrome, Disabled: true},
	}
	mark := inv.marks.Mark(icons.SidebarLeft)
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(states))
		for i, st := range states {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(float32(ButtonCellGap))))
			}
			st.Surface = c.SidebarMaterial
			cs = append(cs, layout.Rigid(button.RenderBordered(mark, c, tokens.Radius, tokens.Comfortable, st)))
		}
		macro := op.Record(gtx.Ops)
		dims := complayout.InsetXY(float32(chromeButtonPad), float32(chromeButtonPad)).Layout(typeset.WithFill(gtx, c.SidebarMaterial),
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx, cs...)
			})
		call := macro.Stop()
		paint.FillShape(gtx.Ops, c.SidebarMaterial, clip.Rect{Max: dims.Size}.Op())
		call.Add(gtx.Ops)
		return dims
	}
}

// The platform leaves 8 px above and below a control in its 52 px toolbar band
// (MEASURED, the toolbar-control row at the head of controls.md).
const chromeButtonPad unit.Dp = 8

func (inv *Inventory) buttonCells(c tokens.PlatformColors, cells []buttonCell) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(cells))
		for i, s := range cells {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(float32(ButtonCellGap))))
			}
			if s.icon != nil {
				cs = append(cs, layout.Rigid(button.RenderIcon(s.icon, c, tokens.Spacing,
					tokens.Radius, tokens.Comfortable, s.st)))
				continue
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(ButtonCellW)
				gtx.Constraints.Max.X = gtx.Dp(ButtonCellW)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(button.Render(inv.shaper, s.title, c, tokens.Spacing, tokens.Radius,
						tokens.DefaultTypography.SystemFont, tokens.Comfortable, s.st)),
				)
			}))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

// The pinned fill is an ordinary colour value and not a token, so the button is
// drawn in that fixed red in both schemes while everything around it inverts.
// They are exported so the assertion that this row holds still can name the
// very colour it is looking for.
var (
	PinnedFill       = color.NRGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff}
	PinnedForeground = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

func (inv *Inventory) pinnedButtonRow(c tokens.PlatformColors) layout.Widget {
	return inv.buttonCells(c, []buttonCell{
		{title: "Filled", st: button.RenderState{}},
		{title: "Pinned", st: button.RenderState{Fill: PinnedFill, Foreground: PinnedForeground}},
	})
}

// A resting chip is an outline and no fill, and the surface it stands on has to
// show all round it, so each surface is drawn as a pane with the chips inset
// inside it.
const (
	chipPanePadX unit.Dp = 16
	chipPanePadY unit.Dp = 12
	chipRowGap   unit.Dp = 16
	chipChipGap  unit.Dp = 12
	chipCaptionW unit.Dp = 108
)

var (
	chipH      = unit.Dp(tokens.Comfortable.ChipHeight())
	chipPaneH  = chipH + 2*chipPanePadY
	chipBlockH = 3*chipPaneH + 2*chipH + 4*chipRowGap
)

// Three fills rather than one because the chip's rim, its focus ring and its
// press tint each carry a coverage rather than a colour, so a specimen on one
// fill says nothing about the others. On macOS 26 the content and the
// chrome material are one white in the light appearance, so two of the three
// panes read as one there: that is the platform's own answer and not a fault
// of the specimen.
func chipSurfaces(c tokens.PlatformColors) []struct {
	name string
	fill color.NRGBA
} {
	return []struct {
		name string
		fill color.NRGBA
	}{
		{"On the content", c.ControlBackground},
		{"On a card", c.CardFill},
		{"In the chrome", c.SidebarMaterial},
	}
}

// Each purpose has the title a caller would really give it: placeholder titles
// would leave a reader unable to tell which of the four to reach for.
var chipPurposes = []struct {
	title    string
	purpose  chip.Purpose
	icon     chip.Symbol
	selected bool
}{
	{"Set reminder", chip.Assist, chipPlus, false},
	{"Unread", chip.Filter, nil, false},
	{"Starred", chip.Filter, nil, true},
	{"Olivia Barnes", chip.Input, chipAvatar, false},
	{"What's due today?", chip.Suggestion, nil, false},
}

// The sign is a vector rather than rasterised from a font or an SVG so the
// stored images hold still. The stem is taken in pixels without rounding:
// rounded to 2 px this sign lands at full strength while the diagonal check and
// cross spread the same weight over three columns, three apparent weights in
// one row.
func chipPlus(gtx layout.Context, sizePx int, col color.NRGBA) {
	w := float32(sizePx)
	stroke := chip.MarkStrokeDp(tokens.DefaultTypography.SystemFont) * gtx.Metric.PxPerDp
	if stroke < 1 {
		stroke = 1
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(w*0.5, 0))
	p.LineTo(f32.Pt(w*0.5, w))
	p.MoveTo(f32.Pt(0, w*0.5))
	p.LineTo(f32.Pt(w, w*0.5))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: stroke}.Op())
}

// The chip clips this box round, so the ring is drawn half a stroke inside the
// box and the figure is kept clear of the boundary the clip will cut.
func chipAvatar(gtx layout.Context, sizePx int, col color.NRGBA) {
	w := float32(sizePx)
	stroke := float32(gtx.Dp(unit.Dp(1.5)))
	if stroke < 1 {
		stroke = 1
	}
	inset := int(stroke/2 + 0.5)
	ring := clip.Ellipse{Min: image.Pt(inset, inset), Max: image.Pt(sizePx-inset, sizePx-inset)}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: ring.Path(gtx.Ops), Width: stroke}.Op())
	head := clip.Ellipse{
		Min: image.Pt(int(w*0.36), int(w*0.22)),
		Max: image.Pt(int(w*0.64), int(w*0.50)),
	}
	paint.FillShape(gtx.Ops, col, head.Op(gtx.Ops))
	shoulders := clip.Ellipse{
		Min: image.Pt(int(w*0.24), int(w*0.60)),
		Max: image.Pt(int(w*0.76), int(w*0.96)),
	}
	paint.FillShape(gtx.Ops, col, shoulders.Op(gtx.Ops))
}

// The state rows stand on the page: whether the body under the pointer still
// holds its title, and whether the focus ring reads apart from the rim, is the
// same question on every surface. Both rests are there because an unselected
// chip walks from the surface it stands on and a selected one from the
// container it is drawn in.
func (inv *Inventory) chipBlock(c tokens.PlatformColors) layout.Widget {
	specimen := func(title string, purpose chip.Purpose, icon chip.Symbol, st chip.RenderState) layout.Widget {
		return chip.Render(inv.shaper, title, purpose, icon, c,
			tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont,
			tokens.Comfortable, st)
	}
	// The state rows give each chip the state it is in as its title, so the row
	// reads without a caption under every cell.
	states := []struct {
		title string
		st    chip.RenderState
	}{
		{"Rest", chip.RenderState{}},
		{"Hover", chip.RenderState{Hovered: true}},
		{"Press", chip.RenderState{Pressed: true}},
		{"Focus", chip.RenderState{Focused: true}},
	}
	stateRow := func(selected bool) []layout.Widget {
		cells := make([]layout.Widget, 0, len(states))
		for _, s := range states {
			st := s.st
			st.Selected = selected
			cells = append(cells, specimen(s.title, chip.Filter, nil, st))
		}
		return cells
	}
	rows := []struct {
		caption string
		cells   []layout.Widget
	}{
		{"Unselected", stateRow(false)},
		{"Selected", stateRow(true)},
	}
	// The caption stands inside the band rather than beside it. A label naming
	// a surface while sitting on a different one is a label about the row and
	// not about the surface.
	pane := func(lv struct {
		name string
		fill color.NRGBA
	}) layout.Widget {
		cells := make([]layout.Widget, 0, len(chipPurposes))
		for _, p := range chipPurposes {
			cells = append(cells, specimen(p.title, p.purpose, p.icon,
				chip.RenderState{Surface: lv.fill, Selected: p.selected}))
		}
		band := func(gtx layout.Context) layout.Dimensions {
			return complayout.InsetXY(float32(chipPanePadX), float32(chipPanePadY)).Layout(gtx,
				chipLine(inv, c, lv.name, cells))
		}
		return surfacePane(lv.fill, band)
	}
	surfaces := chipSurfaces(c)
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*(len(surfaces)+len(rows)))
		for _, lv := range surfaces {
			if len(cs) > 0 {
				cs = append(cs, layout.Rigid(complayout.VSpacer(float32(chipRowGap))))
			}
			cs = append(cs, layout.Rigid(pane(lv)))
		}
		for _, r := range rows {
			line := chipLine(inv, c, r.caption, r.cells)
			cs = append(cs, layout.Rigid(complayout.VSpacer(float32(chipRowGap))))
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				// Indented by the pane's own padding so every caption in the
				// section starts at one x, pane or page.
				return complayout.InsetXY(float32(chipPanePadX), 0).Layout(gtx, line)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

func chipLine(inv *Inventory, c tokens.PlatformColors, caption string, cells []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(cells)+1)
		cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(chipCaptionW)
			gtx.Constraints.Max.X = gtx.Dp(chipCaptionW)
			return LabelAt(gtx, inv.shaper, caption, sectionMuted(c), 11, font.Font{})
		}))
		for i, cell := range cells {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(float32(chipChipGap))))
			}
			cs = append(cs, layout.Rigid(cell))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cs...)
	}
}

// The fill is painted after the content is recorded and replayed over it,
// because the pane's size is the content's and there is no way to know it
// before laying the content out.
func surfacePane(fill color.NRGBA, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		dims := content(typeset.WithFill(gtx, fill))
		call := m.Stop()
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: dims.Size}.Op())
		call.Add(gtx.Ops)
		return dims
	}
}

// A badge pads its own content but nothing outside itself, so every number here
// belongs to the section rather than to the component.
const (
	badgeRowGap   unit.Dp = 14
	badgeGap      unit.Dp = 20
	badgeCaptionW unit.Dp = 108
	badgeIndent   unit.Dp = 16
	badgeBandPad  unit.Dp = 10
)

var (
	badgeLineBox = unit.Dp(badge.Style(tokens.DefaultTypography, tokens.Comfortable).LineHeight)
	badgeBlockH  = 5*badgeLineBox + 4*badgeRowGap + 2*badgeBandPad
)

// The sign is a vector rather than a font or SVG rasterisation so the stored
// images hold still.
func badgeCheck(gtx layout.Context, sizePx int, col color.NRGBA) {
	w := float32(sizePx)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(w*0.16, w*0.52))
	p.LineTo(f32.Pt(w*0.42, w*0.76))
	p.LineTo(f32.Pt(w*0.84, w*0.24))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: badgeSymbolStroke(gtx)}.Op())
}

// Its arms span the same 0.16 to 0.84 of the box as badgeCheck's, so the two
// sign rows read as one family and not as two icon sets.
func badgeCross(gtx layout.Context, sizePx int, col color.NRGBA) {
	w := float32(sizePx)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(w*0.16, w*0.16))
	p.LineTo(f32.Pt(w*0.84, w*0.84))
	p.MoveTo(f32.Pt(w*0.84, w*0.16))
	p.LineTo(f32.Pt(w*0.16, w*0.84))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: badgeSymbolStroke(gtx)}.Op())
}

// The stroke is floored at one pixel: a sub-pixel stroke leaves a smear rather
// than a sign.
func badgeSymbolStroke(gtx layout.Context) float32 {
	if s := float32(gtx.Dp(unit.Dp(1.5))); s >= 1 {
		return s
	}
	return 1
}

// The whole inventory is drawn at the comfortable density, so the badge's own
// density question has one answer here and is asked in one place.
func (inv *Inventory) badgeStyle() tokens.TextStyle {
	return badge.Style(inv.typography(), tokens.Comfortable)
}

// Every row stands on the page, and no row is repeated on a second surface. On
// this platform a badge with a title is drawn in its status's own colour, which
// is one value whatever is beneath it, and a bare sign is that colour read for
// the surface rather than derived from it, so a second pane of the same five
// comes out the same byte.
func (inv *Inventory) badgeBlock(c tokens.PlatformColors) layout.Widget {
	style := inv.badgeStyle()
	statuses := []struct {
		title  string
		status badge.Status
	}{
		{"Neutral", badge.Neutral},
		{"Success", badge.Success},
		{"Warning", badge.Warning},
		{"Error", badge.Error},
		{"Info", badge.Info},
	}
	plain := func(title string, symbol badge.Symbol, status badge.Status) layout.Widget {
		return badge.Render(inv.shaper, title, symbol, status, c, tokens.Spacing, tokens.Radius, style,
			badge.RenderState{})
	}
	discs := func(symbol badge.Symbol) []layout.Widget {
		cells := make([]layout.Widget, 0, len(statuses))
		for _, bs := range statuses {
			cells = append(cells, badge.Render(inv.shaper, "", symbol, bs.status, c,
				tokens.Spacing, tokens.Radius, style, badge.RenderState{Disc: true}))
		}
		return cells
	}

	// Each row varies one thing and each row varies a different thing, which is
	// what makes the dials readable as separate ones. Exactly three cells stand
	// in the utterance row, because there are exactly three utterances: a sign
	// set beside a word would read as a fourth.
	rows := []struct {
		caption string
		cells   []layout.Widget
	}{
		{caption: "Statuses", cells: func() []layout.Widget {
			cells := make([]layout.Widget, 0, len(statuses))
			for _, bs := range statuses {
				cells = append(cells, plain(bs.title, nil, bs.status))
			}
			return cells
		}()},
		{caption: "Utterances", cells: []layout.Widget{
			plain("Popular", nil, badge.Success),
			plain("128", nil, badge.Success),
			plain("", badgeCheck, badge.Success),
		}},
		// Two sign rows rather than one, and the same five statuses across
		// both: the disc does not make hue enough on its own, so a reader has
		// to be able to read the pair down the column where only the shape
		// changed.
		{caption: "Disc, a check", cells: discs(badgeCheck)},
		{caption: "Disc, a cross", cells: discs(badgeCross)},
		{caption: "Dismissible", cells: []layout.Widget{
			badge.RenderDismissible(inv.shaper, "Filtered by owner", nil, badge.Info,
				&inv.badgeDismiss[0], c, tokens.Spacing, tokens.Radius, style, badge.RenderState{}),
			badge.RenderDismissible(inv.shaper, "Hover", nil, badge.Info,
				&inv.badgeDismiss[1], c, tokens.Spacing, tokens.Radius, style,
				badge.RenderState{DismissHovered: true}),
			badge.RenderDismissible(inv.shaper, "Press", nil, badge.Info,
				nil, c, tokens.Spacing, tokens.Radius, style,
				badge.RenderState{DismissPressed: true}),
		}},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(rows))
		for _, r := range rows {
			line := badgeLine(inv, c, r.caption, r.cells)
			if len(cs) > 0 {
				cs = append(cs, layout.Rigid(complayout.VSpacer(float32(badgeRowGap))))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				// Indented so every caption in the section starts at one x.
				return complayout.InsetXY(float32(badgeIndent), 0).Layout(gtx, line)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

func badgeLine(inv *Inventory, c tokens.PlatformColors, caption string, cells []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(cells)+1)
		cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(badgeCaptionW)
			gtx.Constraints.Max.X = gtx.Dp(badgeCaptionW)
			return LabelAt(gtx, inv.shaper, caption, sectionMuted(c), 11, font.Font{})
		}))
		for i, cell := range cells {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(float32(badgeGap))))
			}
			cs = append(cs, layout.Rigid(cell))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) alerts(c tokens.PlatformColors) layout.Widget {
	statuses := []struct {
		title  string
		status alert.Status
	}{
		{"Deploy finished", alert.Info},
		{"All checks passed", alert.Success},
		{"Two goldens are stale", alert.Warning},
		{"The build could not start", alert.Error},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(statuses))
		for i, st := range statuses {
			st := st
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.VSpacer(8)))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
				gtx.Constraints.Max.Y = gtx.Dp(56)
				gtx.Constraints.Min = gtx.Constraints.Max
				return alert.Render(inv.shaper, alert.Props{
					Status: st.status,
					Title:  st.title,
					Shaper: inv.shaper,
				}, c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.Headline)(gtx)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

// The toasts stand on a band of the platform's box fill rather than on the
// section's own plane. A toast is the window's plane, so a specimen laid
// straight on the page has no body at all. The shadow that does the same job in
// a running window belongs to whatever places the toast.
func (inv *Inventory) toasts(c tokens.PlatformColors) layout.Widget {
	statuses := []struct {
		status toast.Status
		text   string
	}{
		{toast.Info, "Info — the theme was reloaded."},
		{toast.Success, "Success — the theme was saved."},
		{toast.Warning, "Warning — contrast is below target."},
		{toast.Error, "Error — that image could not be read."},
	}
	column := func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(statuses))
		for i, st := range statuses {
			st := st
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.VSpacer(8)))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(toast.WidthDp))
				gtx.Constraints.Max.Y = gtx.Dp(toast.MinHeightDp)
				gtx.Constraints.Min = image.Point{}
				return toast.Render(inv.shaper, toast.Props{
					Status: st.status,
					Text:   st.text,
					Shaper: inv.shaper,
				}, c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SmallSystemFont)(gtx)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(toastBandW))
		return surfacePane(c.CardFill, func(gtx layout.Context) layout.Dimensions {
			return complayout.InsetXY(float32(toastBandPad), float32(toastBandPad)).Layout(gtx, column)
		})(gtx)
	}
}

const (
	toastBandW   unit.Dp = toast.WidthDp + 2*toastBandPad
	toastBandPad unit.Dp = 12
)

func (inv *Inventory) textFieldRow(c tokens.PlatformColors) layout.Widget {
	states := []struct {
		label string
		st    input.RenderState
	}{
		{"Rest", input.RenderState{}},
		{"Focused", input.RenderState{Focused: true}},
		{"Disabled", input.RenderState{Disabled: true}},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(states))
		for i, s := range states {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(16)))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(200)
				gtx.Constraints.Max.X = gtx.Dp(200)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return LabelAt(gtx, inv.shaper, s.label, sectionMuted(c), 11, font.Font{})
					}),
					layout.Rigid(complayout.VSpacer(6)),
					layout.Rigid(input.Render(inv.shaper, "Placeholder…", c, tokens.Spacing, tokens.Radius,
						tokens.DefaultTypography.SystemFont, tokens.Comfortable, s.st)),
				)
			}))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

// The recess cells paint the chrome material behind the field, because a recess
// only reads as one against the chrome material it is cut into.
func (inv *Inventory) searchFieldRow(c tokens.PlatformColors) layout.Widget {
	states := []struct {
		label string
		st    input.RenderState
	}{
		{"Rest", input.RenderState{}},
		{"Typed", input.RenderState{Text: "meeting notes"}},
		{"Focused", input.RenderState{Focused: true, Text: "meeting notes"}},
		{"On chrome", input.RenderState{Variant: input.Chrome, Surface: c.SidebarMaterial}},
		{"In a toolbar", input.RenderState{Variant: input.Chrome, Region: input.Toolbar, Surface: c.SidebarMaterial}},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(states))
		for i, s := range states {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(16)))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(200)
				gtx.Constraints.Max.X = gtx.Dp(200)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return LabelAt(gtx, inv.shaper, s.label, sectionMuted(c), 11, font.Font{})
					}),
					layout.Rigid(complayout.VSpacer(6)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w := input.RenderSearch(inv.shaper, "Search", c, tokens.Spacing, tokens.Radius,
							tokens.DefaultTypography.SystemFont, tokens.Comfortable, s.st)
						if s.st.Variant != input.Chrome {
							return w(gtx)
						}
						rec := op.Record(gtx.Ops)
						dims := w(typeset.WithFill(gtx, c.SidebarMaterial))
						call := rec.Stop()
						paint.FillShape(gtx.Ops, c.SidebarMaterial, clip.Rect{Max: dims.Size}.Op())
						call.Add(gtx.Ops)
						return dims
					}),
				)
			}))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

// MEASURED, textedit-find-empty-light.png at y=47: 7 clear columns lead the
// field, 7 stand before the previous and next control, 8 before Done, and 9
// trail it.
func (inv *Inventory) findBarRow(c tokens.PlatformColors) layout.Widget {
	const barH, lead, gapField, gapDone, trail = 31, 7, 7, 8, 9
	bar := func(field input.RenderState, query bool) layout.Widget {
		field.Variant = input.FindBar
		field.Surface = c.WindowBackground
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(barH))
			paint.FillShape(gtx.Ops, c.WindowBackground, clip.Rect{Max: size}.Op())
			gtx = typeset.WithFill(gtx, c.WindowBackground)
			centre := func(w layout.Widget) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					m := op.Record(gtx.Ops)
					dims := w(gtx)
					call := m.Stop()
					defer op.Offset(image.Pt(0, (size.Y-dims.Size.Y+1)/2)).Push(gtx.Ops).Pop()
					call.Add(gtx.Ops)
					return layout.Dimensions{Size: image.Pt(dims.Size.X, size.Y)}
				})
			}
			steps := func(gtx layout.Context) layout.Dimensions {
				seg := button.RenderState{Variant: button.FindBar, Surface: c.WindowBackground, Disabled: !query}
				return button.BorderedSegments(gtx, nil, c, tokens.Radius, tokens.TextStyle{}, tokens.Comfortable, []button.BorderedSegment{
					{Icon: inv.marks.Mark(icons.ChevronLeft), State: seg},
					{Icon: inv.marks.Mark(icons.ChevronRight), State: seg},
				})
			}
			done := button.Render(inv.shaper, "Done", c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SmallSystemFont, tokens.Comfortable,
				button.RenderState{Variant: button.FindBar, Surface: c.WindowBackground})
			search := input.RenderSearch(inv.shaper, "Find", c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable, field)
			layout.Flex{}.Layout(gtx,
				layout.Rigid(complayout.HSpacer(lead)),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					m := op.Record(gtx.Ops)
					dims := search(gtx)
					call := m.Stop()
					defer op.Offset(image.Pt(0, (size.Y-dims.Size.Y+1)/2)).Push(gtx.Ops).Pop()
					call.Add(gtx.Ops)
					return layout.Dimensions{Size: image.Pt(dims.Size.X, size.Y)}
				}),
				layout.Rigid(complayout.HSpacer(gapField)),
				centre(steps),
				layout.Rigid(complayout.HSpacer(gapDone)),
				centre(done),
				layout.Rigid(complayout.HSpacer(trail)),
			)
			return layout.Dimensions{Size: size}
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(586))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(bar(input.RenderState{Text: "Gio", Count: "8", Focused: true}, true)),
			layout.Rigid(complayout.VSpacer(8)),
			layout.Rigid(bar(input.RenderState{}, false)),
		)
	}
}

const toggleSectionTitle = "Checkbox and radio button"

// The captions are in the order rest, on, focused, disabled.
type toggleSymbolRow struct {
	name     string
	captions [4]string
}

var toggleSymbolRows = [2]toggleSymbolRow{
	{name: "Checkbox", captions: [4]string{"Unchecked", "Checked", "Focused", "Disabled"}},
	{name: "Radio button", captions: [4]string{"Unselected", "Selected", "Focused", "Disabled"}},
}

const toggleExamplesCaption = "Examples, with titles from the platform's windows:"

type toggleExample struct {
	radio    bool
	on       bool
	disabled bool
	title    string
	caption  string
}

// Every title is the platform's own text, read off a stored capture in
// organisation/reference/macos:
//   - "Show startup screen" and "Stay open after run handler" are the Save
//     panel's checkboxes (save-dialog-{light,dark}.png).
//   - "Browse in icon view" is the switched-off checkbox in Finder's View
//     Options (finder-view-options-{light,dark}.png).
//   - "When scrolling" and "Always" are System Settings' radio buttons
//     (system-settings-radios-{light,dark}.png).
//   - "Picture" is a radio button in Finder's View Options
//     (finder-view-options-{light,dark}.png).
var toggleExamples = []toggleExample{
	{title: "Show startup screen", caption: "Unchecked"},
	{on: true, title: "Stay open after run handler", caption: "Checked"},
	{disabled: true, title: "Browse in icon view", caption: "Disabled"},
	{radio: true, title: "When scrolling", caption: "Unselected"},
	{radio: true, on: true, title: "Always", caption: "Selected"},
	{radio: true, disabled: true, title: "Picture", caption: "Disabled"},
}

const (
	// Both rows use the name column, so the symbols of the two rows stand in
	// the same columns.
	toggleNameW              unit.Dp = 96
	toggleSymbolW            unit.Dp = 72
	toggleSymbolGap                  = 16
	toggleCaptionGap                 = 6
	toggleRowGap                     = 10
	toggleExamplesGap                = 16
	toggleExamplesCaptionGap         = 8
	// The family gap is wider than the cell gap so that the row divides into
	// the two controls.
	toggleCellGap   = 24
	toggleFamilyGap = 44
)

func (inv *Inventory) toggleBox(c tokens.PlatformColors, s input.CheckboxRenderState) layout.Widget {
	return input.RenderCheckbox(inv.shaper, c, tokens.Spacing, tokens.DefaultTypography.SystemFont, s)
}

func (inv *Inventory) toggleDisc(c tokens.PlatformColors, s input.RadioRenderState) layout.Widget {
	return input.RenderRadio(inv.shaper, c, tokens.Spacing, tokens.DefaultTypography.SystemFont, s)
}

func (inv *Inventory) toggleCaption(c tokens.PlatformColors, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		return LabelAt(gtx, inv.shaper, s, sectionMuted(c), 11, font.Font{})
	}
}

func (inv *Inventory) toggleCaptioned(c tokens.PlatformColors, w layout.Widget, caption string, align layout.Alignment) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: align}.Layout(gtx,
			layout.Rigid(w),
			layout.Rigid(complayout.VSpacer(toggleCaptionGap)),
			layout.Rigid(inv.toggleCaption(c, caption)),
		)
	}
}

// In the order of the row's captions.
func (inv *Inventory) toggleSymbols(c tokens.PlatformColors, radio bool) [4]layout.Widget {
	if radio {
		return [4]layout.Widget{
			inv.toggleDisc(c, input.RadioRenderState{}),
			inv.toggleDisc(c, input.RadioRenderState{Selected: true}),
			inv.toggleDisc(c, input.RadioRenderState{Focused: true}),
			inv.toggleDisc(c, input.RadioRenderState{Disabled: true}),
		}
	}
	return [4]layout.Widget{
		inv.toggleBox(c, input.CheckboxRenderState{}),
		inv.toggleBox(c, input.CheckboxRenderState{Checked: true}),
		inv.toggleBox(c, input.CheckboxRenderState{Focused: true}),
		inv.toggleBox(c, input.CheckboxRenderState{Disabled: true}),
	}
}

func (inv *Inventory) toggleSymbolRowWidget(c tokens.PlatformColors, row toggleSymbolRow, radio bool) layout.Widget {
	symbols := inv.toggleSymbols(c, radio)
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(symbols))
		m := op.Record(gtx.Ops)
		symH := symbols[0](gtx).Size.Y
		m.Stop()
		cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(toggleNameW)
			gtx.Constraints.Max.X = gtx.Dp(toggleNameW)
			nm := op.Record(gtx.Ops)
			d := LabelAt(gtx, inv.shaper, row.name, sectionText(c), 13, font.Font{})
			call := nm.Stop()
			dy := (symH - d.Size.Y) / 2
			off := op.Offset(image.Pt(0, dy)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			off.Pop()
			return layout.Dimensions{Size: image.Pt(gtx.Dp(toggleNameW), max(symH, d.Size.Y+dy))}
		}))
		for i, w := range symbols {
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.HSpacer(toggleSymbolGap)))
			}
			cell := inv.toggleCaptioned(c, w, row.captions[i], layout.Middle)
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(toggleSymbolW)
				gtx.Constraints.Max.X = gtx.Dp(toggleSymbolW)
				return cell(gtx)
			}))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) toggleExamplesRow(c tokens.PlatformColors) layout.Widget {
	cells := make([]layout.Widget, len(toggleExamples))
	firstDisc := len(toggleExamples)
	for i, ex := range toggleExamples {
		var w layout.Widget
		if ex.radio {
			firstDisc = min(firstDisc, i)
			w = inv.toggleDisc(c, input.RadioRenderState{Selected: ex.on, Disabled: ex.disabled, Title: ex.title})
		} else {
			w = inv.toggleBox(c, input.CheckboxRenderState{Checked: ex.on, Disabled: ex.disabled, Title: ex.title})
		}
		cells[i] = inv.toggleCaptioned(c, w, ex.caption, layout.Start)
	}
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(cells))
		for i, w := range cells {
			if i > 0 {
				gap := toggleCellGap
				if i == firstDisc {
					gap = toggleFamilyGap
				}
				cs = append(cs, layout.Rigid(complayout.HSpacer(float32(gap))))
			}
			cs = append(cs, layout.Rigid(w))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) toggleRow(c tokens.PlatformColors) layout.Widget {
	checkboxes := inv.toggleSymbolRowWidget(c, toggleSymbolRows[0], false)
	radios := inv.toggleSymbolRowWidget(c, toggleSymbolRows[1], true)
	examples := inv.toggleExamplesRow(c)
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(checkboxes),
			layout.Rigid(complayout.VSpacer(toggleRowGap)),
			layout.Rigid(radios),
			layout.Rigid(complayout.VSpacer(toggleExamplesGap)),
			layout.Rigid(inv.toggleCaption(c, toggleExamplesCaption)),
			layout.Rigid(complayout.VSpacer(toggleExamplesCaptionGap)),
			layout.Rigid(examples),
		)
	}
}

const (
	// The field is a form control that fills the width it is given, so the cell
	// has to state one. The width also fixes the menu, which the open field
	// drops at its own width.
	pickerFieldW     unit.Dp = 160
	pickerCellGap            = 16
	pickerCaptionGap         = 6
	pickerRowGap             = 20
	// A 36 dp toolbar control is centred in a 52 px unified toolbar band with 8
	// px above it and 8 below (organisation/reference/macos/controls.md).
	pickerChromePad = 8
)

// The section has two rows because the page's width is spent: five form cells
// at the field's own width already fill it. The toolbar trigger is sized by its
// value rather than pinned to the field's cell width: it is the platform's
// pop-up control, which is as wide as what it says.
func (inv *Inventory) pickerRow(c tokens.PlatformColors) layout.Widget {
	opts := []string{"Apple", "Banana", "Cherry"}
	fields := []struct {
		label string
		st    picker.FieldState
	}{
		{"Closed", picker.FieldState{Options: opts}},
		{"Hover", picker.FieldState{Options: opts, Hovered: true}},
		{"Press", picker.FieldState{Options: opts, Pressed: true}},
		{"Focused", picker.FieldState{Options: opts, Focused: true}},
		{"Disabled", picker.FieldState{Options: opts, Disabled: true}},
	}
	cell := func(label string, body layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return LabelAt(gtx, inv.shaper, label, sectionMuted(c), 11, font.Font{})
				}),
				layout.Rigid(complayout.VSpacer(pickerCaptionGap)),
				layout.Rigid(body),
			)
		}
	}
	fieldCell := func(label string, st picker.FieldState) layout.FlexChild {
		body := picker.RenderField(inv.shaper, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable, st)
		if st.Open {
			body = inv.padByMenu(c, st, body)
		}
		w := cell(label, body)
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(pickerFieldW)
			gtx.Constraints.Max.X = gtx.Dp(pickerFieldW)
			return w(gtx)
		})
	}
	// The chrome trigger stands on the chrome material, painted behind the cell
	// rather than left to the section's own surface: the control's fill is
	// measured against the band it stands on.
	toolbarCell := func(label string, st picker.ToolbarState) layout.FlexChild {
		trigger := picker.RenderToolbar(inv.shaper, opts[0], c,
			tokens.Spacing, tokens.DefaultTypography.SystemFont,
			tokens.Comfortable, st)
		return layout.Rigid(cell(label, func(gtx layout.Context) layout.Dimensions {
			macro := op.Record(gtx.Ops)
			dims := complayout.InsetXY(pickerChromePad, pickerChromePad).Layout(typeset.WithFill(gtx, c.SidebarMaterial), trigger)
			call := macro.Stop()
			paint.FillShape(gtx.Ops, c.SidebarMaterial,
				clip.Rect{Max: dims.Size}.Op())
			call.Add(gtx.Ops)
			return dims
		}))
	}
	return func(gtx layout.Context) layout.Dimensions {
		top := make([]layout.FlexChild, 0, 2*len(fields))
		for _, f := range fields {
			if len(top) > 0 {
				top = append(top, layout.Rigid(complayout.HSpacer(pickerCellGap)))
			}
			top = append(top, fieldCell(f.label, f.st))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx, top...)
			}),
			layout.Rigid(complayout.VSpacer(pickerRowGap)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					fieldCell("Open", picker.FieldState{Options: opts, Open: true, Selected: 1}),
					layout.Rigid(complayout.HSpacer(pickerCellGap)),
					toolbarCell("Toolbar", picker.ToolbarState{}),
					layout.Rigid(complayout.HSpacer(pickerCellGap)),
					toolbarCell("Toolbar hover", picker.ToolbarState{Hovered: true}),
				)
			}),
		)
	}
}

// An open field reports its trigger and nothing else: the menu is a floating
// surface, deferred to the end of the frame and bounded by the window. So a
// cell cut to what the field reports would let the menu paint across the
// sections around it. Every number here is measured off the menu the field
// would draw, so the cell follows the density and the option list.
func (inv *Inventory) padByMenu(c tokens.PlatformColors, st picker.FieldState, body layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		measure := op.Record(gtx.Ops)
		menu := picker.RenderMenu(inv.shaper, c, tokens.Spacing,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable,
			picker.MenuState{Options: st.Options, Selected: st.Selected})(gtx)
		trigger := body(gtx)
		measure.Stop()

		rows := len(st.Options)
		if rows == 0 {
			return trigger
		}
		row := menu.Size.Y / rows
		// What the field puts above its trigger: the rows before the held one,
		// less the half-row by which a menu row stands taller than the
		// trigger.
		above := st.Selected*row + (row-trigger.Size.Y)/2
		if above < 0 {
			above = 0
		}
		off := op.Offset(image.Pt(0, above)).Push(gtx.Ops)
		body(gtx)
		off.Pop()
		h := above + trigger.Size.Y
		if plane := above + (trigger.Size.Y-row)/2 - st.Selected*row + menu.Size.Y; plane > h {
			h = plane
		}
		return layout.Dimensions{Size: image.Pt(trigger.Size.X, h)}
	}
}

// The sections are sized at an exact multiple of the row height: a virtual list
// clips whatever row the viewport ends inside, and a row cut through the middle
// of its letters reads as a drawing fault rather than as more content below.
const rowHeight = unit.Dp(36)

func (inv *Inventory) textRow(gtx layout.Context, s string, c tokens.PlatformColors) layout.Dimensions {
	h := gtx.Dp(rowHeight)
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = h, h
	complayout.InsetXY(0, 9).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return LabelAt(gtx, inv.shaper, s, sectionText(c), 14, font.Font{})
	})
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
}

// The list and scroll bar specimens draw the bar that the platform's Always
// setting asks for. An overlay bar at rest draws no thumb at all, and the
// catalogue is read as a still page, not scrolled.
func (inv *Inventory) listBlock(c tokens.PlatformColors) layout.Widget {
	bar := scrollbar.FromTokens(c, SectionSurface(c)).Always()
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		gtx.Constraints.Min = gtx.Constraints.Max
		return list.LayoutScrollbar(gtx, inv.listSt, bar, list.Occupy, inv.rows,
			func(gtx layout.Context, item string) layout.Dimensions {
				return inv.textRow(gtx, item, c)
			})
	}
}

func (inv *Inventory) scrollbarBlock(c tokens.PlatformColors) layout.Widget {
	style := scrollbar.FromTokens(c, SectionSurface(c)).Always()
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		gtx.Constraints.Min = gtx.Constraints.Max
		h := gtx.Constraints.Max.Y
		barW := gtx.Dp(style.Width())
		// The list is laid out first so the bar reads this frame's position
		// rather than lagging one behind it.
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X -= barW
				gtx.Constraints.Min = gtx.Constraints.Max
				return inv.barList.Layout(gtx, len(inv.bars), func(gtx layout.Context, i int) layout.Dimensions {
					return inv.textRow(gtx, inv.bars[i], c)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				start, end := scrollbar.FromListPosition(inv.barList.Position, len(inv.bars), h)
				dims := style.Layout(gtx, inv.barSt, layout.Vertical, start, end)
				if d := inv.barSt.ScrollDistance(); d != 0 {
					inv.barList.ScrollBy(d * float32(len(inv.bars)))
				}
				return dims
			}),
		)
	}
}

// The thumb is parked at the start, so both cases are visible at once: a match
// the thumb sits on is painted over it, and a match far below the viewport is
// painted all the same.
func (inv *Inventory) scrollbarSearchBlock(c tokens.PlatformColors) layout.Widget {
	style := scrollbar.FromTokens(c, SectionSurface(c)).Always()
	style.Matches = []float32{0.04, 0.23, 0.5, 0.71, 0.96}
	style.Current = 2
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		gtx.Constraints.Min = gtx.Constraints.Max
		h := gtx.Constraints.Max.Y
		barW := gtx.Dp(style.Width())
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X -= barW
				gtx.Constraints.Min = gtx.Constraints.Max
				return inv.foundList.Layout(gtx, len(inv.bars), func(gtx layout.Context, i int) layout.Dimensions {
					return inv.textRow(gtx, inv.bars[i], c)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				start, end := scrollbar.FromListPosition(inv.foundList.Position, len(inv.bars), h)
				dims := style.Layout(gtx, inv.foundSt, layout.Vertical, start, end)
				if d := inv.foundSt.ScrollDistance(); d != 0 {
					inv.foundList.ScrollBy(d * float32(len(inv.bars)))
				}
				return dims
			}),
		)
	}
}

func (inv *Inventory) scrollAreaBlock(c tokens.PlatformColors) layout.Widget {
	style := scrollarea.FromTokens(c)
	bar := scrollbar.FromTokens(c, SectionSurface(c)).Always()
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		// The area rests mid-content rather than at its start, so the
		// clip cuts content at both edges.
		if inv.areaSt.Overflows() && inv.areaSt.Offset() == 0 {
			inv.areaSt.SetOffset(inv.areaSt.MaxOffset() / 2)
		}
		return style.LayoutScrollbar(gtx, inv.areaSt, bar, func(gtx layout.Context) layout.Dimensions {
			const pitch, mark = 26, 18
			width := gtx.Dp(1100)
			for x := 0; x < width; x += gtx.Dp(pitch) {
				paint.FillShape(gtx.Ops, c.SystemBlue,
					clip.Rect(image.Rect(x, gtx.Dp(8), min(x+gtx.Dp(mark), width), gtx.Dp(48))).Op())
			}
			return layout.Dimensions{Size: image.Pt(width, gtx.Dp(56))}
		})
	}
}

func (inv *Inventory) paragraphBlock(c tokens.PlatformColors) layout.Widget {
	style := paragraph.FromTokens(c, tokens.DefaultTypography.Body, SectionSurface(c))
	spans := []paragraph.SpanStyle{
		{Content: "A paragraph lays out "},
		{Content: "bold", Weight: font.Bold},
		{Content: ", "},
		{Content: "italic", Style: font.Italic},
		{Content: ", "},
		{Content: "monospace", Typeface: "Roboto Mono"},
		{Content: ", "},
		{Content: "coloured", Color: c.SystemRed},
		{Content: " and "},
		{Content: "resized", Size: 22},
		{Content: " runs in one wrapped paragraph, with links to "},
		{Content: "gioui.org", URL: "https://gioui.org"},
		{Content: " and the "},
		{Content: "design system", URL: "https://github.com/vibrantgio"},
		{Content: "."},
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(paragraph.Render(inv.shaper, style, spans, paragraph.Idle())),
			layout.Rigid(complayout.VSpacer(10)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, "Link states: idle, hovered, focused.", sectionMuted(c), 11, font.Font{})
			}),
			layout.Rigid(complayout.VSpacer(4)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				short := []paragraph.SpanStyle{
					{Content: "Read the "},
					{Content: "documentation", URL: "https://gioui.org/doc"},
					{Content: " — hovered."},
				}
				return paragraph.Render(inv.shaper, style, short,
					paragraph.RenderState{HoveredLink: 0, FocusedLink: paragraph.NoLink})(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				short := []paragraph.SpanStyle{
					{Content: "Read the "},
					{Content: "documentation", URL: "https://gioui.org/doc"},
					{Content: " — focused."},
				}
				return paragraph.Render(inv.shaper, style, short,
					paragraph.RenderState{HoveredLink: paragraph.NoLink, FocusedLink: 0})(gtx)
			}),
		)
	}
}

func (inv *Inventory) iconBlock(c tokens.PlatformColors) layout.Widget {
	marks := []struct {
		name  string
		which icons.Name
	}{
		{"sidebar-left", icons.SidebarLeft},
		{"chevron-right", icons.ChevronRight},
		{"chevron-left", icons.ChevronLeft},
	}
	return func(gtx layout.Context) layout.Dimensions {
		cell := func(name string, w layout.Widget) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(84)
				gtx.Constraints.Max.X = gtx.Dp(84)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(w),
					layout.Rigid(complayout.VSpacer(8)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return LabelAt(gtx, inv.shaper, name, sectionMuted(c), 11, font.Font{})
					}),
				)
			})
		}
		cs := []layout.FlexChild{cell("vector icon", inv.vectorIcon(sectionText(c)))}
		for _, m := range marks {
			cs = append(cs, cell(m.name, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Dp(20)
				off := op.Offset(image.Pt(0, gtx.Dp(10))).Push(gtx.Ops)
				inv.marks.Mark(m.which)(gtx, size, sectionText(c))
				off.Pop()
				return layout.Dimensions{Size: image.Pt(size, gtx.Dp(40))}
			}))
		}
		return layout.Flex{}.Layout(gtx, cs...)
	}
}

func (inv *Inventory) layoutBlock(c tokens.PlatformColors) layout.Widget {
	box := func(fill color.NRGBA, dp float32) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			sz := image.Pt(gtx.Dp(unit.Dp(dp)), gtx.Dp(unit.Dp(dp)))
			paint.FillShape(gtx.Ops, fill, clip.Rect{Max: sz}.Op())
			return layout.Dimensions{Size: sz}
		}
	}
	// Each primitive is captioned with the call that made it. Four clusters
	// of coloured squares with nothing under them say only that something
	// was drawn.
	cluster := func(caption string, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(w),
				layout.Rigid(complayout.VSpacer(8)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return LabelAt(gtx, inv.shaper, caption, sectionMuted(c), 11, font.Font{})
				}),
			)
		})
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.End}.Layout(gtx,
			cluster("Row + HSpacer(8)", func(gtx layout.Context) layout.Dimensions {
				return complayout.Row(gtx,
					box(c.SystemBlue, 40), complayout.HSpacer(8),
					box(c.SystemIndigo, 40), complayout.HSpacer(8),
					box(c.SystemTeal, 40),
				)
			}),
			layout.Rigid(complayout.HSpacer(32)),
			cluster("Col + VSpacer(6)", func(gtx layout.Context) layout.Dimensions {
				return complayout.Col(gtx,
					box(c.SystemGreen, 24), complayout.VSpacer(6),
					box(c.SystemOrange, 24), complayout.VSpacer(6),
					box(c.SystemRed, 24),
				)
			}),
			layout.Rigid(complayout.HSpacer(32)),
			cluster("Inset(16)", func(gtx layout.Context) layout.Dimensions {
				return complayout.Inset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return box(c.SystemPurple, 40)(gtx)
				})
			}),
			layout.Rigid(complayout.HSpacer(16)),
			cluster("InsetXY(24, 8)", func(gtx layout.Context) layout.Dimensions {
				return complayout.InsetXY(24, 8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return box(c.SystemPink, 40)(gtx)
				})
			}),
		)
	}
}

func (inv *Inventory) tooltip(c tokens.PlatformColors) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(320))
		gtx.Constraints.Min = gtx.Constraints.Max
		props := tooltip.Props{
			Text:      specimenName,
			Trigger:   inv.specimenControl(c),
			Placement: tooltip.Top,
			Shaper:    inv.shaper,
		}
		return tooltip.Render(inv.shaper, props, true, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.SmallSystemFont)(gtx)
	}
}

// The row is the platform's 36 px card row with its 10 px padding at each end,
// MEASURED in the reference's "What the indeterminate indicator measures".
const (
	progressRowW    unit.Dp = 280
	progressRowH    unit.Dp = 36
	progressRowPad  unit.Dp = 10
	progressRegionW unit.Dp = 240
	progressBlockH  unit.Dp = 80
	progressGap     unit.Dp = 24
)

// The window's frame clock turns the wheels; a stored image has no clock and
// draws them at the first step.
func (inv *Inventory) progressBlock(c tokens.PlatformColors) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		page := c.WindowBackground
		h := gtx.Dp(progressBlockH)
		size := gtx.Dp(progress.Size)
		x := 0
		off := op.Offset(image.Pt(x, (h-size)/2)).Push(gtx.Ops)
		progress.Indicator(gtx, progress.Props{Platform: c, Fill: page})
		off.Pop()
		x += size + gtx.Dp(progressGap)

		row := image.Pt(gtx.Dp(progressRowW), gtx.Dp(progressRowH))
		off = op.Offset(image.Pt(x, (h-row.Y)/2)).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, c.CardFill, clip.Rect{Max: row}.Op())
		pad := gtx.Dp(progressRowPad)
		inner := op.Offset(image.Pt(pad, 0)).Push(gtx.Ops)
		rgtx := gtx
		rgtx.Constraints = layout.Exact(image.Pt(row.X-2*pad, row.Y))
		progress.Row(rgtx, progress.Props{Platform: c, Fill: c.CardFill, Text: "Checking for updates…", Shaper: inv.shaper})
		inner.Pop()
		off.Pop()
		x += row.X + gtx.Dp(progressGap)

		off = op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		fgtx := gtx
		fgtx.Constraints = layout.Exact(image.Pt(gtx.Dp(progressRegionW), h))
		progress.Region(fgtx, progress.Props{Platform: c, Fill: page, Text: "Reading the memory slots…", Shaper: inv.shaper})
		off.Pop()
		return layout.Dimensions{Size: image.Pt(x+gtx.Dp(progressRegionW), h)}
	}
}

func (inv *Inventory) breadcrumb(c tokens.PlatformColors) layout.Widget {
	props := breadcrumb.Props{
		Items: []breadcrumb.Item{
			{Title: "Design system"},
			{Title: "Components"},
			{Title: "Breadcrumb"},
		},
		Shaper: inv.shaper,
	}
	return breadcrumb.Render(inv.shaper, props, c, tokens.Spacing, tokens.DefaultTypography.SystemFont)
}

func (inv *Inventory) pagination(c tokens.PlatformColors) layout.Widget {
	props := pagination.Props{Page: 4, PageCount: 9, Shaper: inv.shaper}
	return pagination.Render(inv.shaper, props, c, tokens.Spacing, tokens.Radius,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable)
}

// Exported because a surface showing the icon family close up wants the same
// symbol the inventory shows, and two copies of one blob would be two things to
// keep in step.
var ActionInfoIVG = []byte{
	0x89, 0x49, 0x56, 0x47, 0x02, 0x0a, 0x00, 0x50, 0x50, 0xb0, 0xb0, 0xc0,
	0x80, 0x58, 0xa0, 0xf5, 0x74, 0x58, 0x58, 0xf5, 0x74, 0x58, 0x80, 0x91,
	0xf5, 0x88, 0xa8, 0xa8, 0xa8, 0xa8, 0x0d, 0x77, 0xa8, 0x58, 0x80, 0x0d,
	0x8b, 0x58, 0x80, 0x58, 0xe3, 0x84, 0xbc, 0xe7, 0x78, 0xe8, 0x7c, 0xe7,
	0x88, 0xe9, 0x98, 0xe3, 0x80, 0x60, 0xe7, 0x78, 0xe9, 0x78, 0xe7, 0x88,
	0xe9, 0x88, 0xe1,
}

// The caller hands in the shaper, so a section can be drawn with whatever
// shaper the surface around it uses, including none of a window's, which is how
// a capture is made. col against the fill gtx carries gives the stem weight of
// f.
func LabelAt(gtx layout.Context, shaper *text.Shaper, s string, col color.NRGBA, size unit.Sp, f font.Font) layout.Dimensions {
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	mat := m.Stop()
	lbl := widget.Label{MaxLines: 1}
	return lbl.Layout(gtx, shaper, typeset.StemFontOn(gtx, f, float32(size), col), size, s, mat)
}

// One string for both the trigger and the anchor: an icon-only control has no
// title to fall back on, so the name a reader hovers for and the name a screen
// reader announces are the same name or they disagree.
const specimenName = "Show the sidebar"

// The control is drawn hovered: a tooltip stands only while the pointer rests
// on its trigger, and Ghost emphasis draws no fill at rest, so the popover's
// beak would otherwise point at empty air. The name is emitted as a semantic
// description because the title is empty by construction.
func (inv *Inventory) specimenControl(c tokens.PlatformColors) layout.Widget {
	w := button.RenderIcon(inv.marks.Mark(icons.SidebarLeft), c, tokens.Spacing,
		tokens.Radius, tokens.Comfortable,
		button.RenderState{Emphasis: button.Ghost, Hovered: true})
	return func(gtx layout.Context) layout.Dimensions {
		semantic.ClassOp(semantic.Button).Add(gtx.Ops)
		semantic.DescriptionOp(specimenName).Add(gtx.Ops)
		return w(gtx)
	}
}
