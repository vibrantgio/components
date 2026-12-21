package picker

import (
	"image"
	"image/color"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The zero value draws nothing, because a menu with no options is not a
// surface.
type MenuState struct {
	Options []string

	// An index outside Options selects nothing.
	Selected int

	// Counted from one, so the zero value is no row: a caller with nothing to
	// say leaves it out.
	Hovered int

	// The zero value is no cap. Above the cap the rows scroll inside it, and the
	// plane is the cap exactly.
	MaxHeight unit.Dp
}

type MenuProps struct {
	Options []string

	// Read on subscribe only: a later value does not move a running instance.
	// Rebuild the subscription to reseed it.
	Selected int

	// The zero value is no cap. A capped menu scrolls and keeps the selected row
	// in view. A catalogue of forty options is taller than the window it opens
	// in, so uncapped its far end is not merely unscrolled but undrawn. The cap
	// costs per-row focus tags for the rows a frame did not lay
	// out.
	MaxHeight unit.Dp

	// The gtx argument is the context of the frame the selection is processed
	// in, so a consumer may emit mvu.MessageOp{Message: …}.Add(gtx.Ops) from
	// inside it.
	OnSelect func(gtx layout.Context, index int)

	// If non-nil, it is emitted as mvu.MessageOp on every selection. Both fire
	// when both are set, from the one place the selection is noticed, so
	// neither can dispatch twice.
	Message any

	// An application applies the platform's "Show scroll bars" setting here,
	// because that setting is read through the platform bridge above this
	// library. It is asked once per theme emission, so the bar keeps the
	// colours of the current appearance. Nil draws the theme's bar as it comes.
	Scrollbar func(scrollbar.Style) scrollbar.Style

	// Nil uses the theme's shaper. A shaper is not safe to use from two
	// goroutines; Gio lays the tree out on the one goroutine that runs the event
	// loop, which makes sharing it correct.
	Shaper *text.Shaper
}

// The layout.Widget reports the rows' own height. Uncapped, every option row has
// its own focus tag, so Tab with Enter or Space reaches all of them. Capped,
// the list has one focus tag, and the arrow keys and Home/End move the
// selection over every option. The menu draws no focus ring: the platform's
// menus answer the keyboard by moving the pill.
func Menu(th rx.Observable[theme.Theme], props MenuProps) rx.Observable[layout.Widget] {
	resolved := menuTokens(th, props.Scrollbar)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		optClicks := make([]widget.Clickable, len(props.Options))
		selected := props.Selected
		// Seeded with the selection, so the first frame of a long menu shows the
		// held row rather than the top of the catalogue.
		rows := list.NewState()
		rows.Select(selected)
		rows.Reveal(selected)

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}

			return func(gtx layout.Context) layout.Dimensions {
				for i := range optClicks {
					for optClicks[i].Clicked(gtx) {
						selected = i
						dispatch(gtx, props.OnSelect, props.Message, i)
					}
				}
				if rows.Selected() != selected {
					rows.Select(selected)
					rows.Reveal(selected)
				}
				dims := layoutMenuLive(gtx, shaper, optClicks, rows, tok, MenuState{
					Options:  props.Options,
					Selected: selected,
					Hovered:  hoveredRow(optClicks),
				}, capPixels(gtx, props.MaxHeight))
				if moved := rows.Selected(); moved >= 0 && moved != selected {
					selected = moved
					dispatch(gtx, props.OnSelect, props.Message, moved)
				}
				return dims
			}
		})
	})
}

// Called from the one place the selection is noticed, so neither path can
// fire twice for one change.
func dispatch(gtx layout.Context, onSelect func(layout.Context, int), message any, index int) {
	if onSelect != nil {
		onSelect(gtx, index)
	}
	if message != nil {
		mvu.MessageOp{Message: message}.Add(gtx.Ops)
	}
}

// The result counts as [MenuState.Hovered] does. Rows abut without
// overlapping, so at most one can answer.
func hoveredRow(optClicks []widget.Clickable) int {
	for i := range optClicks {
		if optClicks[i].Hovered() {
			return i + 1
		}
	}
	return 0
}

// Zero is no cap.
func capPixels(gtx layout.Context, h unit.Dp) int {
	if h <= 0 {
		return 0
	}
	return gtx.Dp(h)
}

// The shaper is required: pass tokens.Typography.Shaper(), or in a golden
// test its DeterministicShaper. body is the SystemFont role's whole text
// style and d the density. There is no radius parameter because a row has
// no corner: the plane the caller draws the rows on rounds the outline.
func RenderMenu(
	shaper *text.Shaper,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	body tokens.TextStyle,
	d tokens.Density,
	s MenuState,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, body: body, density: d, bar: menuBar(p, nil)}
	return func(gtx layout.Context) layout.Dimensions {
		return drawMenu(gtx, shaper, tok, s, capPixels(gtx, s.MaxHeight))
	}
}

func menuTokens(th rx.Observable[theme.Theme], spend func(scrollbar.Style) scrollbar.Style) rx.Observable[resolvedTokens] {
	return rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest4(t.Platform, t.Typography, t.Spacing, t.Density),
			func(n rx.Tuple4[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					body:     typ.SystemFont,
					spacing:  n.Third,
					density:  n.Fourth,
					shaper:   typ.Shaper(),
					bar:      menuBar(n.First, spend),
				}
			},
		)
	})
}

// A row's pointer target is the row: rows stack directly against each other,
// so anything added to one would be taken off its neighbour.
func layoutMenuLive(gtx layout.Context, shaper *text.Shaper, optClicks []widget.Clickable, rows *list.State, tok resolvedTokens, s MenuState, capPx int) layout.Dimensions {
	return stackRows(gtx, rows, len(s.Options), capPx, tok, func(gtx layout.Context, i int) layout.Dimensions {
		return optClicks[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			return drawOptionRow(gtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
		})
	})
}

func drawMenu(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s MenuState, capPx int) layout.Dimensions {
	// A static render of a capped menu is its resting state: a menu has a
	// scroll position only after it is scrolled.
	return stackRows(gtx, nil, len(s.Options), capPx, tok, func(gtx layout.Context, i int) layout.Dimensions {
		return drawOptionRow(gtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
	})
}

// Uncapped, every row is laid out with its own focus tag, which the
// keyboard reach of [Menu] depends on. scrollbar.Style.Layout draws nothing
// when the viewport shows the whole content, so a capped menu whose rows
// all fit is as bare as an uncapped one. rows may be nil where there are
// no frames to keep a position across.
func stackRows(gtx layout.Context, rows *list.State, n, capPx int, tok resolvedTokens, row func(gtx layout.Context, i int) layout.Dimensions) layout.Dimensions {
	if n == 0 {
		// An empty menu is not an empty plane, it is nothing at all.
		return layout.Dimensions{}
	}
	fieldW := gtx.Constraints.Max.X

	if capPx <= 0 {
		totalH := 0
		for i := 0; i < n; i++ {
			off := op.Offset(image.Pt(0, totalH)).Push(gtx.Ops)
			rowGtx := gtx
			rowGtx.Constraints = layout.Constraints{
				Min: image.Pt(0, 0),
				Max: image.Pt(fieldW, gtx.Constraints.Max.Y),
			}
			rowDims := row(rowGtx, i)
			off.Pop()
			totalH += rowDims.Size.Y
		}
		return layout.Dimensions{Size: image.Pt(fieldW, totalH)}
	}

	if rows == nil {
		rows = list.NewState()
	}
	// The cap is a height in pixels and not a share of the box the menu was
	// offered: a field's menu is drawn outside the trigger's own row, so the
	// box the rows were handed says nothing about the room the menu has.
	viewGtx := gtx
	viewGtx.Constraints = layout.Constraints{
		Min: image.Pt(fieldW, 0),
		Max: image.Pt(fieldW, capPx),
	}
	// The list's items are the row indices, because what a row draws depends
	// on where it sits in the menu, and two options may have the same title.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	return list.LayoutSelectableScrollbar(viewGtx, rows, tok.bar, list.AnchorFor(tok.bar), idx, func(gtx layout.Context, i int, _ bool) layout.Dimensions {
		return row(gtx, i)
	})
}

// A nil spend draws the bar as the theme gives it.
func menuBar(p tokens.PlatformColors, spend func(scrollbar.Style) scrollbar.Style) scrollbar.Style {
	bar := scrollbar.FromTokens(p, p.WindowBackground)
	if spend == nil {
		return bar
	}
	return spend(bar)
}

// The rows are measured into a recording nothing adds, at the width the menu
// will draw at, because a long title wraps.
func rowHeights(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s MenuState) []int {
	hs := make([]int, len(s.Options))
	measure := op.Record(gtx.Ops)
	rowGtx := gtx
	rowGtx.Constraints = layout.Constraints{
		Min: image.Point{},
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}
	for i := range s.Options {
		hs[i] = drawOptionRow(rowGtx, shaper, tok, i == s.Selected, i == s.Selected, s.Options[i]).Size.Y
	}
	measure.Stop()
	return hs
}

// NOT MEASURED: no stored capture holds an open menu. The pill's inset and
// corner are the sidebar's selected row, measured off
// voicememos-sidebar-{light,dark}.png as inset 10 and corner 8, and the
// capture that would settle a menu's own is on the reference's list.
const (
	// The pill leaves this much clear at either end of the row.
	selectionInsetDp = unit.Dp(10)

	// The pill's corner.
	selectionRadiusDp = unit.Dp(8)

	// The square the check is drawn in: the smallest components/icons size,
	// the one that stands beside a line of body text.
	markBoxDp = unit.Dp(16)
)

// A surface decides what can be read on it, so a row's two colours are
// returned as a pair. No name in the recorded set is a menu's own
// selection, so the pill takes SidebarSelection, the one selection the
// reference measures inside a chrome region; the capture that would settle
// a menu's own is on the reference's list.
func optionRowColors(p tokens.PlatformColors, highlighted bool) (fill, foreground color.NRGBA) {
	if highlighted {
		return p.SidebarSelection, p.AlternateSelectedControlText
	}
	return p.WindowBackground, vgcolor.Flatten(p.Label, p.WindowBackground)
}

// The pointer wins: the pill says where the choice would land if the press
// came now, and the check says what the picker holds. Two pills on one menu
// would be two answers to one question.
func highlightedRow(s MenuState) int {
	if s.Hovered > 0 {
		return s.Hovered - 1
	}
	return s.Selected
}

// The results are insets from the plane's leading edge. They are spent from
// the pill, because a row is read inside it, and they do not move with the
// state, so the titles of a menu stand in one line whichever row is held.
func rowColumns(gtx layout.Context) (markLead, markBox, titleLead int) {
	markLead = gtx.Dp(selectionInsetDp)
	markBox = gtx.Dp(markBoxDp)
	return markLead, markBox, markLead + markBox + gtx.Dp(control.TextLeadDp)
}

// current means the row is the one the picker holds and gets the check;
// highlighted means the row is drawn in the pill. A row may be either, both
// or neither.
func drawOptionRow(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, current, highlighted bool, title string) layout.Dimensions {
	markLead, markBox, lead := rowColumns(gtx)
	trail := gtx.Dp(selectionInsetDp) + gtx.Dp(control.TextTrailDp)
	minH := gtx.Dp(unit.Dp(tok.density.ControlHeight))
	fieldW := gtx.Constraints.Max.X

	bg, textCol := optionRowColors(tok.platform, highlighted)
	innerW := fieldW - lead - trail
	if innerW < 1 {
		innerW = 1
	}
	innerGtx := typeset.WithFill(gtx, bg)
	innerGtx.Constraints = layout.Constraints{
		Min: image.Pt(0, 0),
		Max: image.Pt(innerW, gtx.Constraints.Max.Y),
	}

	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(innerGtx, shaper, title, tok.body, textCol, 1)
	titleCall := mTitle.Stop()

	rowH := titleDims.Size.Y
	if rowH < minH {
		rowH = minH
	}
	rowSize := image.Pt(fieldW, rowH)

	paint.FillShape(gtx.Ops, tok.platform.WindowBackground, clip.Rect{Max: rowSize}.Op())
	if highlighted {
		paintSelection(gtx, rowSize, bg)
	}

	if current {
		if mark := icons.Mark(icons.Check); mark != nil {
			st := op.Offset(image.Pt(markLead, (rowH-markBox)/2)).Push(gtx.Ops)
			mark(gtx, markBox, textCol)
			st.Pop()
		}
	}

	offY := (rowH - titleDims.Size.Y) / 2
	st := op.Offset(image.Pt(lead, offY)).Push(gtx.Ops)
	titleCall.Add(gtx.Ops)
	st.Pop()

	return layout.Dimensions{Size: rowSize}
}

func paintSelection(gtx layout.Context, size image.Point, fill color.NRGBA) {
	inset := gtx.Dp(selectionInsetDp)
	if 2*inset >= size.X {
		inset = 0
	}
	bounds := image.Rect(inset, 0, size.X-inset, size.Y)
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return
	}
	r := gtx.Dp(selectionRadiusDp)
	if half := min(bounds.Dx(), bounds.Dy()) / 2; r > half {
		r = half
	}
	paint.FillShape(gtx.Ops, fill, clip.RRect{Rect: bounds, NE: r, NW: r, SE: r, SW: r}.Op(gtx.Ops))
}
