package breadcrumb

import (
	"image"
	"image/color"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/internal/surface"
	complayout "github.com/vibrantgio/components/layout"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// A nil OnClick makes the segment a non-interactive current location.
// Conventionally the last item has a nil OnClick; the package does not
// enforce this.
type Item struct {
	Title   string
	OnClick func(gtx layout.Context)
}

// An empty Items renders to zero Dimensions.
type Props struct {
	Items []Item

	// Zero takes DefaultChevron. It is stated rather than derived because the
	// separator is drawn and not typeset: nothing in the title's text style
	// says how large a mark beside it should be. The chevron covers 8 of the
	// square's 24 units across and 14 down, so this is the square the mark
	// stands in and not the figure's own extent.
	Chevron unit.Dp

	// Nil shapes the titles with the theme's shaper. Set it only when this
	// instance must shape with a different shaper than the theme provides.
	//
	// A shaper is not safe to use from two goroutines; Gio lays every
	// layout.Widget out on the one goroutine that runs the event loop,
	// which is what makes sharing it correct.
	Shaper *text.Shaper

	// The trail draws no fill of its own, so its titles and separators are
	// drawn straight on this, and the platform's label and secondary label
	// are a coverage rather than a colour. The zero value is the window
	// background.
	Surface color.NRGBA
}

// Props.Items is read when the stream is built. A trail that changes as
// the user navigates wants Trail instead, which takes its segments per
// frame.
func Breadcrumb(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := resolveTokens(th)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		clicks := make([]*widget.Clickable, len(props.Items))
		for i := range clicks {
			clicks[i] = new(widget.Clickable)
		}

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			return func(gtx layout.Context) layout.Dimensions {
				for i := range props.Items {
					if props.Items[i].OnClick != nil && clicks[i].Clicked(gtx) {
						props.Items[i].OnClick(gtx)
					}
				}
				return drawBreadcrumb(gtx, shaper, props.Items, clicks, tok.platform, props.Surface, tok.spacing, tok.title, props.Chevron)
			}
		})
	})
}

// Golden-image tests and static demonstrations call it; production code
// calls Breadcrumb. Pass tokens.DefaultTypography.SystemFont as title for
// the default desktop look. There is no density parameter: a breadcrumb
// trail is a text row, not a control.
//
// sp is unread: the row's one gap is [separatorGapDp]. It stays in the
// signature, which is the shape the library's static render paths share.
func Render(
	shaper *text.Shaper,
	props Props,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	title tokens.TextStyle,
) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return drawBreadcrumb(gtx, shaper, props.Items, nil, p, props.Surface, sp, title, props.Chevron)
	}
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	title    tokens.TextStyle
	shaper   *text.Shaper // nil in the Render path
}

func resolveTokens(th rx.Observable[theme.Theme]) rx.Observable[resolvedTokens] {
	return rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest3(t.Platform, t.Spacing, t.Typography),
			func(n rx.Tuple3[tokens.PlatformColors, tokens.SpacingScale, tokens.Typography]) resolvedTokens {
				typ := n.Third
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Second,
					title:    typ.SystemFont,
					shaper:   typ.Shaper(),
				}
			},
		)
	})
}

// It is components/icon's own size at the comfortable density, and the
// box patterns/sidebar gives this same chevron. No capture in the
// reference holds the platform's path bar, so the square its separator
// stands in is unmeasured and this is the nearest reading the reference
// carries. The figure covers 6.7 by 11.7 px of it.
const DefaultChevron unit.Dp = 20

// A zero or negative size is no size at all, not an invisible separator.
func chevronSize(d unit.Dp) unit.Dp {
	if d <= 0 {
		return DefaultChevron
	}
	return d
}

// No capture in the reference holds the platform's path bar, so the room
// that bar leaves around its separator is unmeasured: this is the eight
// the platform leaves beside a mark in its sidebar, the nearest reading
// the reference carries. It is not a step of the spacing scale because it
// is measured from the drawn figure, which the square says nothing about.
const separatorGapDp unit.Dp = 8

// The chevron covers 8 of the mark box's 24 units across, so a square of
// c leaves c/3 clear on each side of the figure and the row owes only the
// rest.
func separatorSpacer(chevron unit.Dp) unit.Dp {
	if gap := separatorGapDp - chevron/3; gap > 0 {
		return gap
	}
	return 0
}

// The spacing scale reaches it and is unread: the row's one gap is
// [separatorGapDp], measured from the figure the separator draws.
func drawBreadcrumb(
	gtx layout.Context,
	shaper *text.Shaper,
	items []Item,
	clicks []*widget.Clickable,
	p tokens.PlatformColors,
	standsOn color.NRGBA,
	_ tokens.SpacingScale,
	style tokens.TextStyle,
	chevron unit.Dp,
) layout.Dimensions {
	if len(items) == 0 {
		return layout.Dimensions{}
	}

	// The trail draws no fill, so every foreground it draws is flattened
	// onto the surface it stands on.
	standsOn = surface.Or(standsOn, p.WindowBackground)
	chevronCol := vgcolor.Flatten(p.SecondaryLabel, standsOn)

	fg := titleColor(p, standsOn)

	square := chevronSize(chevron)
	gap := float32(separatorSpacer(square))

	children := make([]layout.FlexChild, 0, 2*len(items)-1)
	for i, item := range items {
		if i > 0 {
			children = append(children,
				layout.Rigid(complayout.HSpacer(gap)),
				layout.Rigid(chevronWidget(square, chevronCol)),
				layout.Rigid(complayout.HSpacer(gap)),
			)
		}
		children = append(children, layout.Rigid(segmentWidget(shaper, item, clickFor(clicks, i), fg, style)))
	}
	gtx = typeset.WithFill(gtx, standsOn)
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

// It takes no index because the path bar sets every place in the one
// colour. No capture in the reference holds a path bar, so the label and
// the secondary label are the nearest measured readings: in Finder's own
// window at 1x the sidebar's row titles plateau at #191919 over the pane's
// #fafaf9, and its section headings at #7b7b7b.
func titleColor(p tokens.PlatformColors, standsOn color.NRGBA) color.NRGBA {
	return vgcolor.Flatten(p.Label, standsOn)
}

// Nil when the caller laid out no clickable for it: the static Render
// path passes none at all, and a frame-time trail passes none for an
// inert segment.
func clickFor(clicks []*widget.Clickable, i int) *widget.Clickable {
	if i >= len(clicks) {
		return nil
	}
	return clicks[i]
}

func segmentWidget(shaper *text.Shaper, item Item, click *widget.Clickable, fg color.NRGBA, style tokens.TextStyle) layout.Widget {
	title := titleWidget(shaper, item.Title, fg, style)
	if click == nil || item.OnClick == nil {
		return title
	}
	return func(gtx layout.Context) layout.Dimensions {
		return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.LabelOp(item.Title).Add(gtx.Ops)
			semantic.EnabledOp(true).Add(gtx.Ops)
			// No shape is declared over a place: the trail stands on
			// chrome, and the platform's path bar keeps the arrow there.
			return title(gtx)
		})
	}
}

func titleWidget(shaper *text.Shaper, title string, fg color.NRGBA, style tokens.TextStyle) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return typeset.Text(gtx, shaper, title, style, fg, 1)
	}
}

// The figure is the set's chevron-right mark, measured off Finder's own
// toolbar chevrons at 8 by 14 px in the 24-unit mark box. A set that
// cannot resolve the name leaves the square empty rather than drawing a
// figure of this package's own, so the row's measure does not move with
// the set.
func chevronWidget(sizeDp unit.Dp, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := gtx.Dp(sizeDp)
		if mark := icons.Mark(icons.ChevronRight); mark != nil {
			mark(gtx, sz, col)
		}
		return layout.Dimensions{Size: image.Pt(sz, sz)}
	}
}
