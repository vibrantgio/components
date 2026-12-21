package pagination

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/components/internal/surface"
	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/pointershape"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// Page counts from 1, and a Page outside [1, PageCount] marks no page as
// current. A PageCount below 1 renders to zero-sized Dimensions.
type Props struct {
	Page      int
	PageCount int
	OnSelect  func(gtx layout.Context, page int)

	// Nil shapes the digits with the theme's shaper. Set it only when this
	// instance must shape with a different shaper than the theme provides.
	// A shaper is not safe to use from two goroutines; see
	// theme/tokens.Typography.Shaper.
	Shaper *text.Shaper

	// The row stands on this opaque fill. Only the current page carries a fill
	// of its own, so every other digit and both chevrons are drawn straight on
	// this, and the platform's label and disabled control text carry a coverage
	// rather than a colour. The zero value is the window's own plane.
	Surface color.NRGBA
}

// OnSelect receives the selected page number, counted from 1. A chevron at
// its edge does not fire.
func Pagination(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Spacing, t.Radius, t.Typography, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.SpacingScale, tokens.RadiusScale, tokens.Typography, tokens.Density]) resolvedTokens {
				typ := n.Fourth
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Second,
					radius:   n.Third,
					title:    typ.SystemFont,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	return rx.Defer(func() rx.Observable[layout.Widget] {
		var prevClick, nextClick widget.Clickable
		n := props.PageCount
		if n < 0 {
			n = 0
		}
		pageClicks := make([]widget.Clickable, n)

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			return func(gtx layout.Context) layout.Dimensions {
				if props.OnSelect != nil {
					if props.Page > 1 && prevClick.Clicked(gtx) {
						props.OnSelect(gtx, props.Page-1)
					}
					if props.Page < props.PageCount && nextClick.Clicked(gtx) {
						props.OnSelect(gtx, props.Page+1)
					}
					for i := range pageClicks {
						if pageClicks[i].Clicked(gtx) {
							props.OnSelect(gtx, i+1)
						}
					}
				}
				return drawPagination(gtx, shaper, props, &prevClick, &nextClick, pageClicks, tok)
			}
		})
	})
}

// For golden-image tests and static demonstrations; production code should
// use Pagination, which reads title and d off the theme. title is the
// SystemFont role's whole text style, and d is the density the row draws at.
// Pass tokens.DefaultTypography.SystemFont and tokens.Comfortable for the
// default desktop look.
func Render(
	shaper *text.Shaper,
	props Props,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	title tokens.TextStyle,
	d tokens.Density,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, radius: rad, title: title, density: d}
	return func(gtx layout.Context) layout.Dimensions {
		return drawPagination(gtx, shaper, props, nil, nil, nil, tok)
	}
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	title    tokens.TextStyle // the SystemFont role: typeface, weight, size, line height
	density  tokens.Density   // cell square and chevron symbol source
	shaper   *text.Shaper     // the theme's shaper; nil in the Render path
}

// Cells are adjacent controls separated by S2 gaps, so their hit area stays
// the cell bounds.

func drawPagination(
	gtx layout.Context,
	shaper *text.Shaper,
	props Props,
	prevClick, nextClick *widget.Clickable,
	pageClicks []widget.Clickable,
	tok resolvedTokens,
) layout.Dimensions {
	if props.PageCount < 1 {
		return layout.Dimensions{}
	}

	gap := layout.Rigid(complayout.HSpacer(tok.spacing.S2))
	children := make([]layout.FlexChild, 0, 2*props.PageCount+5)
	standsOn := surface.Or(props.Surface, tok.platform.WindowBackground)
	children = append(children, layout.Rigid(chevronCellWidget(false, prevClick, props.Page > 1, tok, standsOn)))
	children = append(children, gap)
	for i := 1; i <= props.PageCount; i++ {
		click := clickFor(pageClicks, i-1)
		children = append(children, layout.Rigid(pageCellWidget(shaper, i, i == props.Page, click != nil && props.OnSelect != nil, click, tok, standsOn)))
		if i < props.PageCount {
			children = append(children, gap)
		}
	}
	children = append(children, gap)
	children = append(children, layout.Rigid(chevronCellWidget(true, nextClick, props.Page < props.PageCount, tok, standsOn)))
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func clickFor(clicks []widget.Clickable, i int) *widget.Clickable {
	if i < 0 || i >= len(clicks) {
		return nil
	}
	return &clicks[i]
}

// A zero fill is no fill at all. standsOn is what each foreground that
// carries a coverage is flattened onto.
func pageCellColors(current, navigable bool, p tokens.PlatformColors, standsOn color.NRGBA) (fill, fg color.NRGBA) {
	switch {
	case current:
		return p.ControlAccent, vgcolor.Flatten(p.AlternateSelectedControlText, p.ControlAccent)
	case navigable:
		return color.NRGBA{}, vgcolor.Flatten(p.Link, standsOn)
	default:
		return color.NRGBA{}, vgcolor.Flatten(p.Label, standsOn)
	}
}

// navigable says a click on this cell goes to page n, which is what makes
// the digit a link rather than a label.
func pageCellWidget(shaper *text.Shaper, n int, current, navigable bool, click *widget.Clickable, tok resolvedTokens, standsOn color.NRGBA) layout.Widget {
	bg, fg := pageCellColors(current, navigable, tok.platform, standsOn)
	title := strconv.Itoa(n)

	return func(gtx layout.Context) layout.Dimensions {
		side := gtx.Dp(unit.Dp(tok.density.ControlHeight))
		cgtx := gtx
		cgtx.Constraints = layout.Exact(image.Pt(side, side))
		draw := func(gtx layout.Context) layout.Dimensions {
			return drawPageCell(gtx, shaper, title, bg, fg, standsOn, tok, side)
		}
		if click == nil {
			return draw(cgtx)
		}
		return click.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
			semantic.LabelOp(title).Add(gtx.Ops)
			semantic.EnabledOp(true).Add(gtx.Ops)
			pointershape.OverSize(gtx.Ops, image.Pt(side, side), pointer.CursorPointer)
			return draw(gtx)
		})
	}
}

// Page cells are drawn here rather than through components/button: its
// Comfortable padding would truncate the digit to a sliver inside a
// density-sized ControlHeight square. A components/button styling change must
// be mirrored here by hand; radius.Md is components/button's corner.
func drawPageCell(gtx layout.Context, shaper *text.Shaper, title string, bg, fg, standsOn color.NRGBA, tok resolvedTokens, side int) layout.Dimensions {
	if bg.A != 0 {
		rad := gtx.Dp(unit.Dp(tok.radius.Md))
		rrect := clip.RRect{Rect: image.Rectangle{Max: image.Pt(side, side)}, SE: rad, SW: rad, NE: rad, NW: rad}
		paint.FillShape(gtx.Ops, bg, rrect.Op(gtx.Ops))
	}

	titleGtx := typeset.WithFill(gtx, surface.Or(bg, standsOn))
	titleGtx.Constraints.Min = image.Point{}
	titleGtx.Constraints.Max = image.Pt(side, side)

	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(titleGtx, shaper, title, tok.title, fg, 1)
	titleCall := mTitle.Stop()

	offX := (side - titleDims.Size.X) / 2
	offY := (side - titleDims.Size.Y) / 2
	if offX < 0 {
		offX = 0
	}
	if offY < 0 {
		offY = 0
	}
	st := op.Offset(image.Pt(offX, offY)).Push(gtx.Ops)
	titleCall.Add(gtx.Ops)
	st.Pop()

	return layout.Dimensions{Size: image.Pt(side, side)}
}

// A step arrow is a drawn symbol rather than text, so it takes the label's
// strength.
func chevronCellWidget(pointsRight bool, click *widget.Clickable, enabled bool, tok resolvedTokens, standsOn color.NRGBA) layout.Widget {
	fg := vgcolor.Flatten(tok.platform.Label, standsOn)
	if !enabled {
		fg = vgcolor.Flatten(tok.platform.DisabledControlText, standsOn)
	}
	return func(gtx layout.Context) layout.Dimensions {
		side := gtx.Dp(unit.Dp(tok.density.ControlHeight))
		sz := gtx.Dp(icon.Size(tok.density))
		cgtx := gtx
		cgtx.Constraints = layout.Exact(image.Pt(side, side))
		draw := func(gtx layout.Context) layout.Dimensions {
			drawChevron(gtx, side/2, side/2, sz, fg, pointsRight)
			return layout.Dimensions{Size: image.Pt(side, side)}
		}
		if click == nil || !enabled {
			return draw(cgtx)
		}
		return click.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
			semantic.EnabledOp(true).Add(gtx.Ops)
			pointershape.OverSize(gtx.Ops, image.Pt(side, side), pointer.CursorPointer)
			return draw(gtx)
		})
	}
}

// The triangle is centred at (cx, cy) and fits within an sz × sz square;
// pointsRight points the apex along +X.
func drawChevron(gtx layout.Context, cx, cy, sz int, col color.NRGBA, pointsRight bool) {
	half := float32(sz) / 2
	quarter := float32(sz) / 4
	fcx := float32(cx)
	fcy := float32(cy)

	var p clip.Path
	p.Begin(gtx.Ops)
	if pointsRight {
		p.MoveTo(f32.Pt(fcx-quarter, fcy-half))
		p.LineTo(f32.Pt(fcx+quarter, fcy))
		p.LineTo(f32.Pt(fcx-quarter, fcy+half))
	} else {
		p.MoveTo(f32.Pt(fcx+quarter, fcy-half))
		p.LineTo(f32.Pt(fcx-quarter, fcy))
		p.LineTo(f32.Pt(fcx+quarter, fcy+half))
	}
	p.Close()
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
}
