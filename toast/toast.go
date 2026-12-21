package toast

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/reactivego/rx"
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

// A toast is a transient surface, not a control: its height hugs the message
// plus spacing-scale padding, and MinHeightDp is a legibility floor, so
// neither follows density.
const (
	// A toast takes this width when its constraints allow it.
	WidthDp = 240
	// No toast goes under this height, however short its message is.
	MinHeightDp = 36
)

type Props struct {
	Status Status
	Text   string

	// Every colour the toast paints is scaled by Alpha; a placement fades a
	// toast out with it. A non-positive Alpha is fully opaque, so the zero
	// Props paints solid; a placement that wants the toast invisible does not
	// draw it.
	Alpha float64

	// Nil uses the theme's shaper. A shaper is not safe to use from two
	// goroutines; Gio lays every layout.Widget out on the one goroutine that
	// runs the event loop, which makes sharing it correct.
	Shaper *text.Shaper
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	style    tokens.TextStyle
	shaper   *text.Shaper // nil in the Render path
}

// The toast draws no shadow: the shadow belongs to whatever places the toast,
// because only the placement knows where the surface lands.
func Toast(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest4(t.Platform, t.Spacing, t.Radius, t.Typography),
			func(n rx.Tuple4[tokens.PlatformColors, tokens.SpacingScale, tokens.RadiusScale, tokens.Typography]) resolvedTokens {
				typ := n.Fourth
				return resolvedTokens{
					platform: n.First,
					spacing:  n.Second,
					radius:   n.Third,
					style:    typ.SmallSystemFont,
					shaper:   typ.Shaper(),
				}
			},
		)
	})
	return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
		shaper := props.Shaper
		if shaper == nil {
			shaper = tok.shaper
		}
		return func(gtx layout.Context) layout.Dimensions {
			return draw(gtx, shaper, props, tok)
		}
	})
}

// It is intended for golden-image tests, static demonstrations, and callers
// that already hold the theme's tokens. Production code that has a theme
// observable uses Toast, which takes the shaper and the text style off it.
//
// Pass tokens.DefaultTypography.SmallSystemFont as style for the default
// desktop look. There is no density parameter: a toast's height is a
// legibility floor around its message, not a control height.
func Render(
	shaper *text.Shaper,
	props Props,
	colors tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	style tokens.TextStyle,
) layout.Widget {
	tok := resolvedTokens{platform: colors, spacing: sp, radius: rad, style: style}
	return func(gtx layout.Context) layout.Dimensions {
		return draw(gtx, shaper, props, tok)
	}
}

// The leading edge is the only place on the toast that identifies the status
// role, so its width has to clear the desktop's hairline band, the one to
// three px reserved for hairlines, separators and insets that are not meant to
// be looked at. It also stays inside the horizontal air that holds the message
// off from it, or it stops reading as an edge and starts reading as a pane.
func draw(gtx layout.Context, shaper *text.Shaper, props Props, tok resolvedTokens) layout.Dimensions {
	padH := gtx.Dp(unit.Dp(tok.spacing.S3))
	padV := gtx.Dp(unit.Dp(tok.spacing.S2))
	// The edge stays on the spacing scale rather than becoming a number of its
	// own, so that the air above the message and the air beside it keep their
	// ratio to it under any scale a theme emits.
	edgeW := gtx.Dp(unit.Dp(tok.spacing.S2))
	r := gtx.Dp(unit.Dp(tok.radius.Md))
	alpha := props.Alpha
	if alpha <= 0 {
		alpha = 1
	}

	w := gtx.Dp(unit.Dp(WidthDp))
	if w > gtx.Constraints.Max.X {
		w = gtx.Constraints.Max.X
	}
	if w < 0 {
		w = 0
	}

	fill := withAlpha(Fill(tok.platform), alpha)
	edge := withAlpha(Edge(tok.platform, props.Status), alpha)
	fg := withAlpha(Foreground(tok.platform), alpha)

	// The leading edge takes its width off the text's, so the trailing margin
	// stays one padH and the text stands one padH clear of the edge.
	mText := op.Record(gtx.Ops)
	textGtx := typeset.WithFill(gtx, Fill(tok.platform))
	textGtx.Constraints = layout.Constraints{
		Max: image.Pt(w-edgeW-2*padH, gtx.Constraints.Max.Y),
	}
	textDims := typeset.Text(textGtx, shaper, props.Text, tok.style, fg, 1)
	textCall := mText.Stop()

	h := textDims.Size.Y + 2*padV
	minH := gtx.Dp(unit.Dp(MinHeightDp))
	if minH < gtx.Constraints.Min.Y {
		minH = gtx.Constraints.Min.Y
	}
	if h < minH {
		h = minH
	}

	rect := clip.RRect{Rect: image.Rectangle{Max: image.Pt(w, h)}, SE: r, SW: r, NE: r, NW: r}
	paint.FillShape(gtx.Ops, fill, rect.Op(gtx.Ops))
	// The edge is clipped to the surface so it has the same rounded corners
	// the fill does, rather than squaring off the leading side.
	clipped := rect.Op(gtx.Ops).Push(gtx.Ops)
	paint.FillShape(gtx.Ops, edge, clip.Rect{Max: image.Pt(edgeW, h)}.Op())
	clipped.Pop()

	textY := padV
	if textDims.Size.Y < h-2*padV {
		textY = (h - textDims.Size.Y) / 2
	}
	textOff := op.Offset(image.Pt(edgeW+padH, textY)).Push(gtx.Ops)
	textCall.Add(gtx.Ops)
	textOff.Pop()

	return layout.Dimensions{Size: image.Pt(w, h)}
}

func Fill(p tokens.PlatformColors) color.NRGBA { return p.WindowBackground }

// The platform's label colour is flattened onto [Fill], which is what the
// message stands on. The result is opaque; the toast's own fade scales it from
// there.
func Foreground(p tokens.PlatformColors) color.NRGBA {
	return vgcolor.Flatten(p.Label, Fill(p))
}

// Info is systemBlue and not the accent, so an informational toast says "info"
// whatever colour the user has chosen in System Settings.
func Edge(p tokens.PlatformColors, status Status) color.NRGBA {
	switch status {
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

func withAlpha(c color.NRGBA, a float64) color.NRGBA {
	if a >= 1 {
		return c
	}
	out := c
	out.A = uint8(float64(c.A)*a + 0.5)
	return out
}
