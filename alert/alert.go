package alert

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/internal/surface"
	complayout "github.com/vibrantgio/components/layout"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The zero value is Info.
type Status int

const (
	Info Status = iota
	Success
	Warning
	Error
)

// An empty Title omits the title row; a nil Body draws only the icon and the title.
type Props struct {
	Status Status
	Title  string
	Body   layout.Widget

	// Nil shapes the title with the theme's shaper. Set it only when this
	// instance must shape with a different shaper than the theme provides.
	//
	// A shaper is not safe to use from two goroutines; Gio lays every
	// layout.Widget out on the one goroutine that runs the event loop,
	// which is what makes sharing it correct.
	Shaper *text.Shaper

	// The hairline is painted as a shape the box's own fill is inset inside,
	// so the platform's separator, a coverage rather than a colour, lands on
	// this fill. The zero value is the window background.
	Surface color.NRGBA
}

func Alert(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest4(t.Platform, t.Spacing, t.Radius, t.Typography),
			func(n rx.Tuple4[tokens.PlatformColors, tokens.SpacingScale, tokens.RadiusScale, tokens.Typography]) resolvedTokens {
				typ := n.Fourth
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Second,
					radius:   n.Third,
					title:    typ.Headline,
					shaper:   typ.Shaper(),
				}
			},
		)
	})
	return rx.Defer(func() rx.Observable[layout.Widget] {
		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			return func(gtx layout.Context) layout.Dimensions {
				return drawAlert(gtx, shaper, props, tok.platform, tok.spacing, tok.radius, tok.title)
			}
		})
	})
}

// Golden-image tests and static demonstrations call it; production code
// calls Alert. Pass tokens.DefaultTypography.Headline as title for the
// default desktop look. There is no density parameter: an alert is a surface
// sized by its content, not a control.
func Render(
	shaper *text.Shaper,
	props Props,
	colors tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	title tokens.TextStyle,
) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return drawAlert(gtx, shaper, props, colors, sp, rad, title)
	}
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	title    tokens.TextStyle
	shaper   *text.Shaper // nil in the Render path
}

const iconDp = 20

func drawAlert(gtx layout.Context, shaper *text.Shaper, props Props, colors tokens.PlatformColors, sp tokens.SpacingScale, rad tokens.RadiusScale, title tokens.TextStyle) layout.Dimensions {
	r := gtx.Dp(unit.Dp(rad.Lg))

	mark := Mark(colors, props.Status)
	bg := colors.ControlBackground
	// The hairline lands on the surface the box stands on and the title on
	// the box's own fill, so each of the platform's names is flattened onto
	// what is actually under it.
	edge := vgcolor.Flatten(colors.Separator, surface.Or(props.Surface, colors.WindowBackground))

	// The content is measured before the box is filled, so the fill can
	// take the depth the text took. Recording it keeps the paint order:
	// fill first, text over it.
	rec := op.Record(gtx.Ops)
	inner := layout.UniformInset(unit.Dp(sp.S4)).Layout(typeset.WithFill(gtx, bg), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
			layout.Rigid(iconWidget(iconDp, mark)),
			layout.Rigid(complayout.HSpacer(sp.S3)),
			layout.Flexed(1, contentColumn(shaper, props, colors, sp, title)),
		)
	})
	content := rec.Stop()

	size := image.Pt(gtx.Constraints.Max.X, min(max(inner.Size.Y, gtx.Constraints.Min.Y), gtx.Constraints.Max.Y))
	// An in-flow box on this platform is the fill it stands on with a
	// hairline around it, and the colour that says which status this is
	// belongs to the symbol, not to the field behind the text.
	//
	// Two fills rather than a stroke: a stroke is centred on its path, so a
	// one-dp line on the box's own edge reached a white page as two rows of
	// half coverage, and the box showed no edge. Filling the box in the
	// separator and the inset box in the fill lands the hairline on whole
	// pixels at the coverage the platform recorded.
	edgePx := max(gtx.Dp(1), 1)
	rrect := clip.RRect{Rect: image.Rectangle{Max: size}, SE: r, SW: r, NE: r, NW: r}
	innerR := max(r-edgePx, 0)
	innerBox := clip.RRect{
		Rect: image.Rectangle{Min: image.Pt(edgePx, edgePx), Max: size.Sub(image.Pt(edgePx, edgePx))},
		SE:   innerR, SW: innerR, NE: innerR, NW: innerR,
	}
	paint.FillShape(gtx.Ops, edge, rrect.Op(gtx.Ops))
	paint.FillShape(gtx.Ops, bg, innerBox.Op(gtx.Ops))
	content.Add(gtx.Ops)

	return layout.Dimensions{Size: size}
}

// All four statuses share this chevron shape and differ by colour only;
// the per-status icon set arrives with components/icon.
func iconWidget(sizeDp float32, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := gtx.Dp(unit.Dp(sizeDp))
		drawChevron(gtx, sz/2, sz/2, sz, col)
		return layout.Dimensions{Size: image.Pt(sz, sz)}
	}
}

func contentColumn(shaper *text.Shaper, props Props, colors tokens.PlatformColors, sp tokens.SpacingScale, title tokens.TextStyle) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var ws []layout.Widget
		if props.Title != "" {
			ws = append(ws, titleWidget(shaper, props.Title, vgcolor.Flatten(colors.Label, colors.ControlBackground), title))
		}
		if props.Body != nil {
			if len(ws) > 0 {
				ws = append(ws, complayout.VSpacer(sp.S1))
			}
			ws = append(ws, props.Body)
		}
		if len(ws) == 0 {
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
		}
		return complayout.Col(gtx, ws...)
	}
}

func titleWidget(shaper *text.Shaper, title string, fg color.NRGBA, style tokens.TextStyle) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// SemiBold is the fallback so the title keeps its emphasis against
		// the body when style gives only a size.
		return typeset.TextWeight(gtx, shaper, title, style, fg, 1, font.SemiBold)
	}
}

func drawChevron(gtx layout.Context, cx, cy, sz int, col color.NRGBA) {
	half := float32(sz) / 2
	quarter := float32(sz) / 4
	fcx := float32(cx)
	fcy := float32(cy)

	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(fcx-quarter, fcy-half))
	p.LineTo(f32.Pt(fcx+quarter, fcy))
	p.LineTo(f32.Pt(fcx-quarter, fcy+half))
	p.Close()
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
}

// Info is systemBlue and not the accent: an informational box in the
// accent would show whatever colour the user chose in System Settings,
// and under a red accent it would say "error" more loudly than an Error
// alert does.
//
// It is exported so that what is set beside an alert uses the colour the
// alert drew with: re-deriving it at the call site is how two answers appear.
func Mark(p tokens.PlatformColors, s Status) color.NRGBA {
	switch s {
	case Error:
		return p.SystemRed
	case Success:
		return p.SystemGreen
	case Warning:
		return p.SystemOrange
	default:
		return p.SystemBlue
	}
}
