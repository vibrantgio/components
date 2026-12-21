package button

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/internal/controlface"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The title is the platform's own.
const FindButtonTitle = "Search"

// The measures are in points. MEASURED, voicememos-collection-search-light.png,
// a 1x capture: the button is 24 tall and a capsule, its corner a circular fit
// of 12.36 to the leading end. Thirteen clear columns lead the magnifier and
// thirteen trail the title, and four stand between the two. The magnifier
// covers 13 × 13, the toolbar field's own magnifier, which the search field
// draws in an 18 pt square. Its first covered row is 6 below the button's top,
// so the middle of what it covers is the button's centre row. The title's
// baseline is 17 below the button's top. The rim is two columns and two rows of
// #ffffff between the shadow and the fill, so it is 2 wide.
const (
	findButtonRimDp      unit.Dp = 2
	findButtonHeightDp   unit.Dp = 24
	findButtonSideDp     unit.Dp = 13
	findButtonGapDp      unit.Dp = 4
	findButtonMarkDp     unit.Dp = 18
	findButtonMarkTopDp  unit.Dp = 6
	findButtonBaselineDp unit.Dp = 17
)

type FindButtonProps struct {
	// Empty takes [FindButtonTitle].
	Title string

	// The screen reader reads it. An empty Description takes the title.
	Description string

	// It answers the content's fill; the focus ring composites over it.
	Surface func(tokens.PlatformColors) color.NRGBA

	OnClick func(gtx layout.Context)

	// A nil Message emits nothing.
	Message any

	// Clickable, if non-nil, is used instead of an internal one, as
	// [Props.Clickable] is.
	Clickable *widget.Clickable

	// Shaper overrides the theme's shaper, as [Props.Shaper] does.
	Shaper *text.Shaper
}

// Where it stands and when is the caller's.
//
// MEASURED, voicememos-collection-search-light.png: the shadow under the button
// matches the toolbar control's to within 1/255 at every row below, beside and
// above it.
func FindButton(th rx.Observable[theme.Theme], props FindButtonProps) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest2(t.Platform, t.Typography),
			func(n rx.Tuple2[tokens.PlatformColors, tokens.Typography]) resolvedTokens {
				return resolvedTokens{platform: n.First, title: n.Second.SystemFont, shaper: n.Second.Shaper()}
			},
		)
	})
	return rx.Defer(func() rx.Observable[layout.Widget] {
		var own widget.Clickable
		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			title := findButtonTitle(props.Title)
			desc := props.Description
			if desc == "" {
				desc = title
			}
			return func(gtx layout.Context) layout.Dimensions {
				click := props.Clickable
				if click == nil {
					click = &own
				}
				for click.Clicked(gtx) {
					if props.OnClick != nil {
						props.OnClick(gtx)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}
				var standsOn color.NRGBA
				if props.Surface != nil {
					standsOn = props.Surface(tok.platform)
				}
				s := RenderState{
					Surface: standsOn,
					Hovered: click.Hovered(),
					Pressed: click.Pressed(),
					Focused: gtx.Focused(click),
				}
				body := func(gtx layout.Context) layout.Dimensions {
					return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						semantic.ClassOp(semantic.Button).Add(gtx.Ops)
						semantic.LabelOp(title).Add(gtx.Ops)
						semantic.DescriptionOp(desc).Add(gtx.Ops)
						semantic.EnabledOp(true).Add(gtx.Ops)
						return drawFindButton(gtx, shaper, title, tok, s)
					})
				}
				return controlface.Cast(gtx, controlface.Shadow(tok.platform), s.Focused, body)
			}
		})
	})
}

// style is the SystemFont role. Production code uses [FindButton].
func RenderFindButton(shaper *text.Shaper, title string, p tokens.PlatformColors, style tokens.TextStyle, s RenderState) layout.Widget {
	tok := resolvedTokens{platform: p, title: style}
	title = findButtonTitle(title)
	return func(gtx layout.Context) layout.Dimensions {
		return controlface.Cast(gtx, controlface.Shadow(p), s.Focused, func(gtx layout.Context) layout.Dimensions {
			return drawFindButton(gtx, shaper, title, tok, s)
		})
	}
}

func findButtonTitle(t string) string {
	if t == "" {
		return FindButtonTitle
	}
	return t
}

// The hover and press coverages are the toolbar control's. The reference holds
// no capture of the find button under the pointer or held down.
func findButtonFill(p tokens.PlatformColors, s RenderState) color.NRGBA {
	switch controlState(s) {
	case tokens.StatePressed:
		return vgcolor.Flatten(p.PressOverlay, p.FindButtonFill)
	case tokens.StateHover:
		return vgcolor.Flatten(p.HoverOverlay, p.FindButtonFill)
	}
	return p.FindButtonFill
}

func drawFindButton(gtx layout.Context, shaper *text.Shaper, title string, tok resolvedTokens, s RenderState) layout.Dimensions {
	p := tok.platform
	fill := findButtonFill(p, s)
	fg := p.FindButtonForeground

	titleGtx := typeset.WithFill(gtx, fill)
	titleGtx.Constraints.Min = image.Point{}
	titleGtx.Constraints.Max.X = titleRoom
	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(titleGtx, shaper, title, tok.title, fg, 1)
	titleCall := mTitle.Stop()

	slot := gtx.Dp(findButtonMarkDp)
	side := gtx.Dp(findButtonSideDp)
	markW := int(icons.MagnifyingGlassDrawingSizePx(gtx, slot) + 0.5)
	titleX := side + markW + gtx.Dp(findButtonGapDp)
	h := gtx.Dp(findButtonHeightDp)
	size := image.Pt(titleX+titleDims.Size.X+side, h)

	controlface.EdgedCapsule(gtx, image.Rectangle{Max: size}, p, fill, p.FindButtonRim, findButtonRimDp, controlface.State{
		Focused:  s.Focused,
		StandsOn: surface.Or(s.Surface, p.WindowBackground),
	})

	if g := icons.Mark(icons.MagnifyingGlass); g != nil {
		// The square is placed off the drawing inside it, at a fraction of
		// a pixel, so that its first pixel stands 13 in and 6 down.
		origin := icons.MagnifyingGlassDrawingOriginPx(gtx, slot)
		x := float32(side) - origin
		y := float32(gtx.Dp(findButtonMarkTopDp)) - origin
		st := op.Affine(f32.Affine2D{}.Offset(f32.Pt(x, y))).Push(gtx.Ops)
		g(gtx, slot, fg)
		st.Pop()
	}

	y := gtx.Dp(findButtonBaselineDp) - (titleDims.Size.Y - titleDims.Baseline)
	off := op.Offset(image.Pt(titleX, y)).Push(gtx.Ops)
	titleCall.Add(gtx.Ops)
	off.Pop()

	pointershape.OverSize(gtx.Ops, size, pointer.CursorPointer)
	return layout.Dimensions{Size: size}
}
