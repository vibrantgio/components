package inventory

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/components/badge"
	"github.com/vibrantgio/components/button"
	"github.com/vibrantgio/components/icons"
	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/components/toast"
	"github.com/vibrantgio/patterns/accordion"
	"github.com/vibrantgio/patterns/card"
	"github.com/vibrantgio/patterns/dialog"
	"github.com/vibrantgio/patterns/feature"
	"github.com/vibrantgio/patterns/group"
	"github.com/vibrantgio/patterns/hero"
	"github.com/vibrantgio/patterns/navbar"
	"github.com/vibrantgio/patterns/notifications"
	"github.com/vibrantgio/patterns/pane"
	"github.com/vibrantgio/patterns/popover"
	"github.com/vibrantgio/patterns/pricing"
	"github.com/vibrantgio/patterns/shell"
	patsidebar "github.com/vibrantgio/patterns/sidebar"
	"github.com/vibrantgio/patterns/table"
	"github.com/vibrantgio/patterns/tabs"
	"github.com/vibrantgio/patterns/testimonial"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

func (inv *Inventory) Patterns(c tokens.PlatformColors) []Section {
	return []Section{
		// The slot holds the four toasts, the gaps between them, and the 24 px
		// reach of the platform's shadow above the first and under the last: a
		// slot cut to the toasts alone would leave the shadow to fall across
		// the heading below.
		{Name: "patterns-notifications", Title: "Notifications — the column, one toast at every status role", Height: 205,
			Body: inv.notifications(c)},
		{Name: "patterns-card", Title: "Card — one thing singled out, raised on the page it stands on", Height: 150,
			Body: inv.cards(c)},
		{Name: "patterns-group", Title: "Group — the page divided, a hairline on the surface it stands on", Height: 150,
			Body: inv.groups(c)},
		{Name: "patterns-accordion", Title: "Accordion — one section open, the rest closed", Height: 240,
			Body: inv.accordion(c)},
		{Name: "patterns-tabs", Title: "Tabs — the second tab selected", Height: 130,
			Body: inv.tabs(c)},
		{Name: "patterns-navbar", Title: "Navbar — brand, links and actions", Height: 52,
			Body: inv.navbar(c)},
		{Name: "patterns-sidebar", Title: "Sidebar — holding the keyboard, not holding it, and collapsed", Height: 210,
			Body: inv.sidebar(c)},
		{Name: "patterns-pane", Title: "Pane — the chrome column down a window's leading edge, with one seam to the document", Height: paneSpecimenH,
			Body: inv.pane(c)},
		{Name: "patterns-table", Title: "Table — sortable columns, sorted ascending on the first", Height: 176,
			Body: inv.table(c)},
		{Name: "patterns-dialog", Title: "Dialog — a decision answered from its footer, and a pane closed from the mark at its corner", Height: 260,
			Body: inv.dialog(c)},
		// The slot holds the control's whole square plus the pane that hangs
		// off it: a slot cut to the pane alone shears the surface off at the
		// band's edge.
		{Name: "patterns-popover", Title: "Popover — a floating pane tied to its anchor", Height: 196,
			Body: inv.popover(c)},
		{Name: "patterns-hero", Title: "Hero — eyebrow, headline, subtitle and a pair of calls to action", Height: 208,
			Body: inv.hero(c)},
		{Name: "patterns-feature", Title: "Feature grid — three columns of icon, title and body", Height: 168,
			Body: inv.feature(c)},
		{Name: "patterns-pricing", Title: "Pricing — three tier groups, the middle one the recommended card", Height: 300,
			Body: inv.pricing(c)},
		{Name: "patterns-testimonial", Title: "Testimonial — a quote with its attribution", Height: 212,
			Body: inv.testimonial(c)},
		{Name: "patterns-shell-two-column", Title: "Shell, two-column — the pane, the toolbar over the content column, the inspector and the status bar", Height: twoColSpecimenH,
			Body: inv.twoColumnShell(c)},
		{Name: "patterns-shell-three-column", Title: "Shell, three-column — the pane, the list column on its splitter, the content column taking the rest, one toolbar with a share each", Height: threeColSpecimenH,
			Body: inv.threeColumnShell(c)},
		{Name: "patterns-collection-search-band", Title: "Search over a collection — the toolbar field filters the list column, and the find button in the content's band opens the find bar with the query", Height: collectionSearchH,
			Body: inv.collectionSearch(c, true)},
		{Name: "patterns-collection-search", Title: "Search over a collection, no band — the find button over the content, above the column's foot", Height: collectionSearchH,
			Body: inv.collectionSearch(c, false)},
		{Name: "patterns-shell-stacked-page", Title: "Shell, stacked page — the navbar pinned across the top and the page's sections in the scroll under it", Height: stackedSpecimenH,
			Body: inv.stackedPageShell(c)},
	}
}

func (inv *Inventory) prose(c tokens.PlatformColors, lines ...string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, 0, 2*len(lines))
		for i, line := range lines {
			line := line
			if i > 0 {
				cs = append(cs, layout.Rigid(complayout.VSpacer(4)))
			}
			cs = append(cs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, line, sectionText(c), 13, font.Font{})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

func dot(fill color.NRGBA, size unit.Dp) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		d := gtx.Dp(size)
		r := clip.RRect{Rect: image.Rect(0, 0, d, d), SE: d / 2, SW: d / 2, NW: d / 2, NE: d / 2}
		paint.FillShape(gtx.Ops, fill, r.Op(gtx.Ops))
		return layout.Dimensions{Size: image.Pt(d, d)}
	}
}

// A notification with a zero At does no fading, so the column stands still
// without a timer driving it.
func (inv *Inventory) notifications(c tokens.PlatformColors) layout.Widget {
	items := []notifications.Notification{
		{ID: 1, Status: toast.Info, Text: "Info — the theme was reloaded."},
		{ID: 2, Status: toast.Success, Text: "Success — the theme was saved."},
		{ID: 3, Status: toast.Warning, Text: "Warning — contrast is below target."},
		{ID: 4, Status: toast.Error, Text: "Error — that image could not be read."},
	}
	return func(gtx layout.Context) layout.Dimensions {
		// The column gathers one edge margin in from the frame it is handed,
		// and the slot's own margin already holds the specimen that distance
		// off the page. So the frame is handed out one edge margin past the
		// slot on the leading side only: the platform's shadow reaches 24 px
		// above the first toast, and a column started level with the slot would
		// cast it across the heading.
		edge := gtx.Dp(unit.Dp(tokens.Spacing.S4))
		defer op.Offset(image.Pt(-edge, 0)).Push(gtx.Ops).Pop()
		gtx.Constraints.Max = gtx.Constraints.Max.Add(image.Pt(2*edge, edge))
		gtx.Constraints.Min = gtx.Constraints.Max
		return notifications.Render(inv.shaper, notifications.Props{
			Position: notifications.TopLeft,
			Shaper:   inv.shaper,
		}, items, c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SmallSystemFont)(gtx)
	}
}

func (inv *Inventory) cards(c tokens.PlatformColors) layout.Widget {
	header := func(gtx layout.Context) layout.Dimensions {
		return LabelAt(gtx, inv.shaper, "Recommended", sectionText(c), 15, font.Font{Weight: font.Bold})
	}
	body := inv.prose(c,
		"A card is drawn in the platform's box",
		"fill on the surface it is in, and",
		"that step is what singles it out.",
	)
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
		gtx.Constraints.Min = gtx.Constraints.Max
		return card.Render(card.Props{
			Header: header,
			Body:   body,
			// The badge stands on the card's own fill rather than on the
			// page's: the platform's box carries a fill of its own, and the
			// developer's word about a card is a badge it carries.
			Footer: badge.Render(inv.shaper, "Popular", nil, badge.Neutral, c, tokens.Spacing,
				tokens.Radius, inv.badgeStyle(), badge.RenderState{Surface: c.CardFill}),
		}, c, tokens.Spacing, tokens.Radius)(gtx)
	}
}

// The group holds two things rather than one: a group gathers related
// components, and a specimen holding one would not show the gap between them.
func (inv *Inventory) groups(c tokens.PlatformColors) layout.Widget {
	first := inv.prose(c,
		"A group draws a hairline on",
		"the surface it stands on, and",
		"raises nothing.",
	)
	second := inv.prose(c,
		"It holds related components.",
	)
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
		gtx.Constraints.Min = gtx.Constraints.Max
		return group.Render(inv.shaper, group.Props{
			Title:   "Density",
			Content: []layout.Widget{first, second},
		}, c, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont)(gtx)
	}
}

func (inv *Inventory) accordion(c tokens.PlatformColors) layout.Widget {
	props := accordion.Props{
		Sections: []accordion.Section{
			{Title: "What the gallery shows", Body: inv.prose(c, "Every published family, in the current scheme.")},
			{Title: "How a section is bounded", Body: inv.prose(c, "Each one is laid out in a slot of its own.")},
			{Title: "Why the render takes no input", Body: inv.prose(c, "It handles no input and needs no event loop.")},
		},
		Shaper: inv.shaper,
	}
	open := map[int]bool{0: true}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(460))
		return accordion.Render(inv.shaper, props, open, c, tokens.Spacing,
			tokens.DefaultTypography.SystemFont)(gtx)
	}
}

func (inv *Inventory) tabs(c tokens.PlatformColors) layout.Widget {
	props := tabs.Props{
		Tabs: []tabs.Tab{
			{Title: "Overview", Content: inv.prose(c, "The first tab's content.")},
			{Title: "Tokens", Content: inv.prose(c, "The selected tab's content shows below the strip.")},
			{Title: "History", Content: inv.prose(c, "The third tab's content.")},
		},
		Shaper: inv.shaper,
		// The strip has no fill of its own: it stands on the fill this
		// section's body is laid out on.
		Fill: SectionSurface,
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(460))
		return tabs.Render(inv.shaper, props, 1, c, tokens.Spacing,
			tokens.DefaultTypography.SystemFont, tokens.Comfortable)(gtx)
	}
}

func (inv *Inventory) navbarProps(c tokens.PlatformColors) navbar.Props {
	return navbar.Props{
		Brand: inv.prose(c, "Vibrant Gio"),
		Links: []navbar.Link{
			{Title: "Gallery", Active: true},
			{Title: "Tokens"},
			{Title: "Patterns"},
		},
		Actions: []layout.Widget{
			// The bar is drawn in the chrome material, and a badge with no fill of
			// its own composites onto whatever it stands on.
			badge.Render(inv.shaper, "v1", nil, badge.Neutral, c, tokens.Spacing,
				tokens.Radius, inv.badgeStyle(), badge.RenderState{Surface: c.SidebarMaterial}),
		},
		Shaper: inv.shaper,
	}
}

func (inv *Inventory) navbar(c tokens.PlatformColors) layout.Widget {
	return navbar.Render(inv.shaper, inv.navbarProps(c), c, tokens.Spacing,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable)
}

// The symbols are the icon set's own marks rather than stand-in shapes, because
// the row's symbol carries a colour of its own, and a shape that paints itself
// would show none of it.
func (inv *Inventory) sidebarProps(tokens.PlatformColors) patsidebar.Props {
	return patsidebar.Props{
		Items: []patsidebar.Item{
			{Icon: inv.marks.Mark(icons.Folder), Title: "Everything", Count: "128", Active: true},
			{Icon: inv.marks.Mark(icons.Folder), Title: "Components", Count: "46", Section: "Library"},
			{Icon: inv.marks.Mark(icons.Folder), Title: "Patterns", Count: "16"},
			{Icon: inv.marks.Mark(icons.Document), Title: "Markdown"},
		},
		Shaper: inv.shaper,
	}
}

// A still render shows the grey selection pill unless Props.Focused says
// otherwise.
func (inv *Inventory) sidebar(c tokens.PlatformColors) layout.Widget {
	props := inv.sidebarProps(c)
	return func(gtx layout.Context) layout.Dimensions {
		one := func(collapsed, focused bool) layout.Widget {
			p := props
			p.Focused = focused
			return patsidebar.Render(inv.shaper, p, collapsed, c, tokens.Spacing,
				tokens.DefaultTypography.SystemFont, patsidebar.SectionStyle(tokens.DefaultTypography), tokens.Comfortable)
		}
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(one(false, true)),
			layout.Rigid(complayout.HSpacer(24)),
			layout.Rigid(one(false, false)),
			layout.Rigid(complayout.HSpacer(24)),
			layout.Rigid(one(true, false)),
		)
	}
}

// The pane is chrome inside a window: the inset, the corner radius, the rim and
// the shadow only say what they say when the window's own plane shows around
// them. So the specimen draws a window of its own inside the slot.
const (
	paneSpecimenW unit.Dp = 560
	paneSpecimenH unit.Dp = 200
	// The pattern's own stored images show the pane at this width.
	paneColumnW unit.Dp = 168
	paneGutter  unit.Dp = 16

	// The two-column arrangement is a whole window, so it is drawn at the
	// size a window would show it at — deep enough for the toolbar, a
	// document row and the status bar under it, and narrowed only where the
	// column itself is narrower.
	twoColSpecimenW unit.Dp = 640
	twoColSpecimenH unit.Dp = 260
	// Cut to the slot rather than to a window.
	twoColPaneW      unit.Dp = 168
	twoColInspectorW unit.Dp = 132

	threeColSpecimenW unit.Dp = 760
	threeColSpecimenH unit.Dp = 260
	threeColPaneW     unit.Dp = 156
	threeColListW     unit.Dp = 212
	// The list's share of the toolbar and the list's own rows both lead from
	// this column, which is what makes the collection's name read as the name
	// of the rows under it.
	threeColListInsetDp unit.Dp = 20
)

// The document beside the pane is what makes the specimen a specimen: one
// boundary, and what the reader gets back when the column is sent away.
func (inv *Inventory) pane(c tokens.PlatformColors) layout.Widget {
	contents := func(gtx layout.Context) layout.Dimensions {
		// The strip at the top of the pane is the window buttons' band. This
		// specimen draws no window buttons — they belong to the window and
		// not to the pattern — so the pane's own content starts under it,
		// which is where a caller's content starts too.
		inset := gtx.Dp(12)
		defer op.Offset(image.Pt(inset, gtx.Dp(pane.StripDp))).Push(gtx.Ops).Pop()
		gtx.Constraints.Max.X -= 2 * inset
		return inv.prose(c,
			"Navigator",
			"",
			"Chrome the reader can",
			"send away, and what it",
			"stood over reflows.",
		)(gtx)
	}
	return func(gtx layout.Context) layout.Dimensions {
		// The specimen is a window, so it is drawn at the size a window would
		// show the pattern at — narrowed only when the column itself is
		// narrower than that, the way every other bounded specimen here is.
		size := image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(paneSpecimenW)), gtx.Dp(paneSpecimenH))
		gtx.Constraints = layout.Exact(size)
		// Clipped to the window it stands for: the pane's shadow reaches
		// past the pane and a window cuts what its own chrome throws at its
		// edge, so nothing here may paint into the page around the specimen.
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		paint.FillShape(gtx.Ops, c.WindowBackground, clip.Rect{Max: size}.Op())

		b := pane.Bounds(gtx, size, paneColumnW, false)
		paint.FillShape(gtx.Ops, c.TextBackground, clip.Rect(image.Rect(b.Max.X, 0, size.X, size.Y)).Op())
		// Behind the pane's two trailing corner arcs stands the document, not
		// the surface: the pane is flush with it on that side.
		pane.FillTrailingCorners(gtx, c.TextBackground, b)
		pane.Layout(gtx, c, b, contents)
		// The shadow the pane casts on the surface and on the document beside
		// it. Nothing this specimen draws afterwards stands where the ramp
		// falls, so it goes here rather than last.
		pane.PaintShadow(gtx, c, b)

		doc := typeset.WithFill(gtx, c.TextBackground)
		docW := max(0, size.X-b.Max.X-2*gtx.Dp(paneGutter))
		doc.Constraints = layout.Exact(image.Pt(docW, size.Y-2*gtx.Dp(paneGutter)))
		off := op.Offset(image.Pt(b.Max.X+gtx.Dp(paneGutter), gtx.Dp(paneGutter))).Push(gtx.Ops)
		inv.prose(c,
			"The document beside it",
			"",
			"A pane is set in from the window's",
			"leading, top and bottom edges, rounded,",
			"with the platform's rim and shadow.",
			"",
			"It is drawn in the chrome material: a pane is",
			"a shade off the content and told from it",
			"by its rim and by the plane around it.",
		)(doc)
		off.Pop()

		return layout.Dimensions{Size: size}
	}
}

// A table is generic over its row type, so the gallery has to name one.
type tableRow struct {
	family string
	kind   string
	count  string
}

func (inv *Inventory) table(c tokens.PlatformColors) layout.Widget {
	cell := func(s string) layout.Widget {
		return table.RenderTextCell(inv.shaper, c, tokens.DefaultTypography.SystemFont, s)
	}
	columns := []table.Column[tableRow]{
		{Header: "Family", Width: 160, Sortable: true, Cell: func(r tableRow) layout.Widget { return cell(r.family) }},
		{Header: "Kind", Width: 120, Sortable: true, Cell: func(r tableRow) layout.Widget { return cell(r.kind) }},
		{Header: "Sections", Width: 100, Cell: func(r tableRow) layout.Widget { return cell(r.count) }},
	}
	rows := []tableRow{
		{"Button", "Component", "1"},
		{"Card", "Pattern", "3"},
		{"Markdown", "Document", "9"},
		{"Toast", "Component", "4"},
	}
	return func(gtx layout.Context) layout.Dimensions {
		var bar func(scrollbar.Style) scrollbar.Style
		if inv.windowBar != nil {
			window := *inv.windowBar
			bar = func(own scrollbar.Style) scrollbar.Style { return followBar(own, window) }
		}
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(400))
		return table.Render(inv.shaper, columns, rows, table.Sort{Column: 0, Asc: true},
			c, tokens.Spacing, tokens.DefaultTypography.SystemFont, tokens.Comfortable, bar)(gtx)
	}
}

// The gap is wide enough that the two scrims read as two windows rather than as
// one scrim with two dialogs standing on it, and no wider: the pair is one
// specimen.
const dialogGap = 24

func (inv *Inventory) dialog(c tokens.PlatformColors) layout.Widget {
	// Two archetypes, side by side, because they are told apart by their
	// affordances and one of them alone shows only half of that.
	decision := dialog.Props{
		Title: "Discard this theme?",
		Body: inv.prose(c,
			"The colour you picked has not been saved.",
			"Discarding restores the default theme.",
		),
		Decision: &dialog.Decision{Destructive: true},
		// Neither footer button states a width: the footer owns the save
		// panel's measured push button width and lays both out in it.
		Actions: []layout.Widget{
			button.Render(inv.shaper, "Cancel", c, tokens.Spacing, tokens.Radius,
				tokens.DefaultTypography.SystemFont, tokens.Comfortable,
				button.RenderState{Emphasis: button.Tonal}),
			button.Render(inv.shaper, "Discard", c, tokens.Spacing, tokens.Radius,
				tokens.DefaultTypography.SystemFont, tokens.Comfortable, button.RenderState{}),
		},
		Shaper: inv.shaper,
	}
	// The body names no corner to click: the mark moves for a mirrored reading
	// direction and the sentence would not, and the dismissible dialog has two
	// other ways out that no corner names.
	dismissible := dialog.Props{
		Title: "Theme settings",
		Body: inv.prose(c,
			"Every change here applies as you make it.",
			"Nothing to confirm, so there is no footer.",
		),
		Shaper: inv.shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(1, inv.dialogScrim(c, decision)),
			layout.Rigid(complayout.HSpacer(dialogGap)),
			layout.Flexed(1, inv.dialogScrim(c, dismissible)),
		)
	}
}

// The scrim covers the whole half of the section: a scrim that stops short of
// the bottom reads as a stray rectangle. A flexed child is handed no height of
// its own, so the height is taken here.
func (inv *Inventory) dialogScrim(c tokens.PlatformColors, props dialog.Props) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		return dialog.Render(inv.shaper, props, true, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography.Title2, tokens.Comfortable)(gtx)
	}
}

func (inv *Inventory) popover(c tokens.PlatformColors) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(320))
		gtx.Constraints.Min = gtx.Constraints.Max
		props := popover.Props{
			Anchor: inv.specimenControl(c),
			// The prose says the placement this specimen is drawn at, not the
			// contract's four: a cell that says one thing and shows another
			// is the confusion these two cells exist to settle.
			Content:   inv.prose(c, "A popover holds content", "below what opened it."),
			Placement: popover.Bottom,
		}
		return popover.Render(props, true, c, tokens.Spacing, tokens.Radius)(gtx)
	}
}

func (inv *Inventory) hero(c tokens.PlatformColors) layout.Widget {
	props := hero.Props{
		Eyebrow:      "The design system",
		Title:        "Judge a theme whole",
		Subtitle:     "Every family on one page, re-rendered on the theme you are trying.",
		PrimaryCTA:   &hero.CTA{Title: "Try a colour"},
		SecondaryCTA: &hero.CTA{Title: "Read the docs"},
		Shaper:       inv.shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(640))
		return hero.Render(inv.shaper, props, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography, tokens.Comfortable)(gtx)
	}
}

func (inv *Inventory) feature(c tokens.PlatformColors) layout.Widget {
	props := feature.Props{
		Columns: 3,
		Items: []feature.Item{
			{Icon: dot(c.SystemBlue, 24), Title: "One set", Body: "Every fill the platform paints, by name."},
			{Icon: dot(c.SystemIndigo, 24), Title: "Two appearances", Body: "Light and dark are recorded, not derived."},
			{Icon: dot(c.SystemTeal, 24), Title: "Measured materials", Body: "What AppKit does not name is measured."},
		},
		Shaper: inv.shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(640))
		return feature.Render(inv.shaper, props, c, tokens.Spacing, tokens.DefaultTypography)(gtx)
	}
}

func (inv *Inventory) pricing(c tokens.PlatformColors) layout.Widget {
	props := pricing.Props{
		Tiers: []pricing.Tier{
			{Name: "Sketch", Price: "Free", Cadence: "forever",
				Features: []string{"One theme", "Both appearances"}, CTA: &pricing.CTA{Title: "Start"}},
			{Name: "Studio", Price: "$12", Cadence: "per month", Recommended: true,
				Features: []string{"Unlimited themes", "Both appearances", "Export"}, CTA: &pricing.CTA{Title: "Choose"}},
			{Name: "Team", Price: "$40", Cadence: "per month",
				Features: []string{"Everything in Studio", "Shared themes"}, CTA: &pricing.CTA{Title: "Contact"}},
		},
		Shaper: inv.shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(640))
		return pricing.Render(inv.shaper, props, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography, tokens.Comfortable)(gtx)
	}
}

func (inv *Inventory) testimonial(c tokens.PlatformColors) layout.Widget {
	props := testimonial.Props{
		Variant: testimonial.Single,
		Items: []testimonial.Item{
			{
				Quote:        "Seeing the whole inventory at once is what made the grey cast obvious.",
				AuthorName:   "A reviewer",
				AuthorRole:   "Fresh eyes",
				AuthorAvatar: dot(c.SystemBlue, 40),
			},
		},
		Shaper: inv.shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(560))
		return testimonial.Render(inv.shaper, props, c, tokens.Spacing, tokens.Radius,
			tokens.DefaultTypography)(gtx)
	}
}

// The window's three control buttons belong to the window and not to the
// pattern, so this specimen states that it has none.
func (inv *Inventory) twoColumnShell(c tokens.PlatformColors) layout.Widget {
	var (
		addClick    widget.Clickable
		toggleClick widget.Clickable
		backClick   widget.Clickable
		findClick   widget.Clickable
	)
	noButtons := func() unit.Dp { return 0 }
	bare := func(click *widget.Clickable, name icons.Name, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return shell.PaneMark(gtx, c, click, icons.Mark(name), title)
		}
	}
	bordered := func(click *widget.Clickable, name icons.Name, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return shell.ToolbarControl(gtx, c, tokens.Radius, tokens.Comfortable,
				click, icons.Mark(name), title, false)
		}
	}
	inset := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return complayout.Inset(12).Layout(gtx, w)
		}
	}
	f := shell.TwoColumn{
		PaneWidth:     twoColPaneW,
		Surface:       c.WindowBackground,
		ContentFill:   c.TextBackground,
		InspectorFill: pane.Surface(c),
		Radius:        tokens.Radius,
		Density:       tokens.Comfortable,
		Pane: shell.PaneColumn{
			Marks: []layout.Widget{bare(&addClick, icons.Plus, "New Folder")},
			Rows:  inset(inv.prose(c, "Notes", "Drafts", "Archive")),
		},
		Toggle: &shell.ToggleSidebar{
			Click:        &toggleClick,
			Mark:         icons.Mark(icons.SidebarLeft),
			PaneTitle:    "Hide the sidebar",
			ToolbarTitle: "Show the sidebar",
		},
		Toolbar: shell.Toolbar{
			Lead:    16,
			Leading: []layout.Widget{bordered(&backClick, icons.ChevronLeft, "Back")},
			Center: func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, "Drafts", sectionText(c), 13, font.Font{})
			},
			Trailing: []layout.Widget{bordered(&findClick, icons.MagnifyingGlass, "Search")},
		},
		Main: inset(inv.prose(c,
			"The content column.",
			"",
			"The pane stands down the leading edge, the",
			"toolbar across this column's top, and the",
			"inspector behind the seam on the trailing side.",
		)),
		Inspector:      inset(inv.prose(c, "Inspector", "", "Outline", "Backlinks")),
		InspectorWidth: twoColInspectorW,
		InspectorGap:   6,
		Footer: func(gtx layout.Context) layout.Dimensions {
			return complayout.InsetXY(12, 4).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, "48 lines — Drafts", sectionMuted(c), 11, font.Font{})
			})
		},
		FooterDepth: 22,
		// Both boundaries are the reader's to move in a window; a specimen
		// has no hand in it, so each is stated with no state and draws its
		// resting line alone — the pane's own rim leading, the plain seam
		// trailing.
		PaneResize:       &shell.PaneResize{Min: 120, Max: 240, Floor: 160},
		InspectorResize:  &shell.InspectorResize{Min: 100, Max: 200, Floor: 160},
		WindowButtonsEnd: noButtons,
	}
	return func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(twoColSpecimenW)), gtx.Dp(twoColSpecimenH))
		gtx.Constraints = layout.Exact(size)
		// Clipped to the window it stands for: the pane's shadow reaches
		// past the pane and a window cuts what its own chrome throws at its
		// edge.
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		dims, _ := f.Layout(gtx, c)
		return dims
	}
}

// stackedSpecimenW and stackedSpecimenH are the page the stacked-page
// specimen stands for: wide enough that the content column's clamp has
// margins to show either side of it, and deep enough to hold the navbar,
// the first section whole and the head of the one under it — which is what
// says the sections are in a scroll rather than stacked to fit.
const (
	stackedSpecimenW unit.Dp = 640
	stackedSpecimenH unit.Dp = 420

	// stackedMaxWidthDp is the clamp the specimen states, narrower than the
	// page so the centred column and the margins either side of it are both
	// visible.
	stackedMaxWidthDp unit.Dp = 520
)

// The specimen is drawn through the static render path, which takes the
// sections as built layout.Widget values rather than as streams, because the
// gallery performs no input handling and schedules no invalidation.
func (inv *Inventory) stackedPageShell(c tokens.PlatformColors) layout.Widget {
	props := shell.Props{
		Navbar:          inv.navbarProps(c),
		ContentMaxWidth: stackedMaxWidthDp,
		Footer:          inv.stackedFooter(c),
	}
	sections := []layout.Widget{
		inv.stackedSection(c, inv.hero(c)),
		inv.stackedSection(c, inv.feature(c)),
	}
	page := shell.RenderStackedPage(inv.shaper, props, sections, c, tokens.Spacing,
		tokens.DefaultTypography.SystemFont, tokens.Comfortable)
	return func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(stackedSpecimenW)), gtx.Dp(stackedSpecimenH))
		gtx.Constraints = layout.Exact(size)
		// Clipped to the page it stands for: the section below the fold is
		// laid out whole and a page cuts what runs past its own foot.
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		return page(gtx)
	}
}

// The sections are stacked with nothing between them, and a section states its
// own rhythm.
func (inv *Inventory) stackedSection(_ tokens.PlatformColors, body layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return complayout.InsetXY(0, 16).Layout(gtx, body)
	}
}

// The footer scrolls with the content rather than pinning to the viewport,
// which is what parts a page's footer from a window's status bar.
func (inv *Inventory) stackedFooter(c tokens.PlatformColors) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return complayout.InsetXY(0, 12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return LabelAt(gtx, inv.shaper, "© Vibrant Gio", sectionMuted(c), 11, font.Font{})
		})
	}
}

// MEASURED off Mail: the toolbar share over the list holds the collection's
// name leading and the controls that act on the list trailing, and the list
// column has no header. The window's three control buttons belong to the window
// and not to the pattern, so this specimen states that it has none.
func (inv *Inventory) threeColumnShell(c tokens.PlatformColors) layout.Widget {
	var (
		addClick     widget.Clickable
		toggleClick  widget.Clickable
		optionsClick widget.Clickable
		replyClick   widget.Clickable
		findClick    widget.Clickable
	)
	noButtons := func() unit.Dp { return 0 }
	bare := func(click *widget.Clickable, name icons.Name, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return shell.PaneMark(gtx, c, click, icons.Mark(name), title)
		}
	}
	bordered := func(click *widget.Clickable, name icons.Name, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return shell.ToolbarControl(gtx, c, tokens.Radius, tokens.Comfortable,
				click, icons.Mark(name), title, false)
		}
	}
	inset := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return complayout.Inset(12).Layout(gtx, w)
		}
	}
	f := shell.ThreeColumn{
		PaneWidth:   threeColPaneW,
		ListWidth:   threeColListW,
		Surface:     c.WindowBackground,
		ContentFill: c.TextBackground,
		Radius:      tokens.Radius,
		Density:     tokens.Comfortable,
		Pane: shell.PaneColumn{
			Marks: []layout.Widget{bare(&addClick, icons.Plus, "New Folder")},
			Rows:  inset(inv.prose(c, "Inbox", "Drafts", "Archive")),
		},
		Toggle: &shell.ToggleSidebar{
			Click:        &toggleClick,
			Mark:         icons.Mark(icons.SidebarLeft),
			PaneTitle:    "Hide the sidebar",
			ToolbarTitle: "Show the sidebar",
		},
		ListToolbar: shell.Toolbar{
			Lead: threeColListInsetDp,
			Center: func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, "Drafts", sectionText(c), 13, font.Font{})
			},
			Trailing: []layout.Widget{bordered(&optionsClick, icons.ChevronDown, "View options")},
		},
		// The list's rows stand in the same window column its share of the
		// toolbar leads from. MEASURED off Mail: the mailbox name's first
		// painted column is x=352 and so is its rows' own, both 20 past
		// the seam the pane leaves at x=332.
		List: shell.ListColumn{
			Rows: func(gtx layout.Context) layout.Dimensions {
				return complayout.InsetXY(float32(threeColListInsetDp), 12).Layout(gtx, inv.prose(c,
					"The list column.",
					"",
					"Absolute width, kept when",
					"the window is resized.",
				))
			},
		},
		Toolbar: shell.Toolbar{
			Lead:     16,
			Leading:  []layout.Widget{bordered(&replyClick, icons.ChevronLeft, "Reply")},
			Trailing: []layout.Widget{bordered(&findClick, icons.MagnifyingGlass, "Search")},
		},
		Main: inset(inv.prose(c,
			"The content column.",
			"",
			"It absorbs whatever the window has left",
			"once the pane and the list have taken",
			"their own widths.",
		)),
		Footer: func(gtx layout.Context) layout.Dimensions {
			return complayout.InsetXY(12, 4).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return LabelAt(gtx, inv.shaper, "48 messages — Drafts", sectionMuted(c), 11, font.Font{})
			})
		},
		FooterDepth: 22,
		// Both boundaries are the reader's to move in a window; a specimen
		// has no hand in it, so each is stated with no state and draws its
		// resting line alone — the pane's own rim leading, the plain seam
		// between the list and the content.
		PaneResize:       &shell.PaneResize{Min: 120, Max: 220, Floor: 160},
		ListResize:       &shell.ListResize{Min: 160},
		ContentFloor:     200,
		WindowButtonsEnd: noButtons,
	}
	return func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(threeColSpecimenW)), gtx.Dp(threeColSpecimenH))
		gtx.Constraints = layout.Exact(size)
		// Clipped to the window it stands for: the pane's shadow reaches
		// past the pane and a window cuts what its own chrome throws at its
		// edge.
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		dims, _ := f.Layout(gtx, c)
		return dims
	}
}
