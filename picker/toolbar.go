package picker

import (
	"image/color"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/internal/controlface"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// Use it only where the box is a cap the caller sized and what stands
// between the caller and the trigger centres what it is given; only the
// trigger knows both widths. A pinned trigger reports the cap, not the
// control, so a caller that needs the drawn rect loses it. Only the
// horizontal axis is pinned, because the vertical one is already settled by
// whatever row the trigger stands in.
type Pin uint8

const (
	PinNone Pin = iota

	PinLeading

	PinTrailing
)

// The zero value is a resting trigger.
type ToolbarState struct {
	Hovered bool
	Pressed bool
	Focused bool

	// The part of a focused trigger's ring that lies past its own box is
	// flattened onto it; alpha zero is no answer.
	Surface color.NRGBA
}

// A pop-up holds one of several values and records no yes of its own, so
// the checked state is left unset.
func (s ToolbarState) face() controlface.State {
	return controlface.State{Hovered: s.Hovered, Pressed: s.Pressed, Focused: s.Focused, StandsOn: s.Surface}
}

type ToolbarProps struct {
	// The choice the picker currently holds, because a picker's trigger shows
	// its value.
	Title string

	// The screen-reader label. Falls back to Title when empty.
	Description string

	Pin Pin

	// If non-nil, the caller owns &Clickable as the trigger's focus tag, which
	// lets a container that drives focus itself avoid a doubled focus ring.
	// When nil the trigger owns a clickable that survives every theme emission.
	Clickable *widget.Clickable

	// The gtx argument is the context of the frame the activation is processed
	// in, so a consumer may emit mvu.MessageOp{Message: …}.Add(gtx.Ops) from
	// inside it.
	OnClick func(gtx layout.Context)

	// If non-nil, it is emitted as mvu.MessageOp on activation. Both fire when
	// both are set, from the one poll of the clickable, so neither can dispatch
	// twice.
	Message any

	// Nil uses the theme's shaper; set it only when this trigger must shape
	// with a different one, as a golden test pinning its faces does.
	Shaper *text.Shaper
}

// A chrome-variant menu is a floating surface placed against the window,
// and placing it is patterns/popover's job: a component may not reach up
// into a pattern. So the caller hands this layout.Widget to patterns/popover as its
// anchor and a [Menu] as its content. Put it only in a chrome region: it draws the platform's toolbar
// control, which the platform draws in a toolbar band and nowhere else.
func Toolbar(th rx.Observable[theme.Theme], props ToolbarProps) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Typography, t.Spacing, t.Radius, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					title:    typ.SystemFont,
					spacing:  n.Third,
					radius:   n.Fourth,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	return rx.Defer(func() rx.Observable[layout.Widget] {
		// Allocated once per subscription, so hover, press and focus survive
		// every theme emission. Used only when the caller supplies none.
		var ownClick widget.Clickable

		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			desc := props.Description
			if desc == "" {
				desc = props.Title
			}

			return func(gtx layout.Context) layout.Dimensions {
				click := props.Clickable
				if click == nil {
					click = &ownClick
				}

				// One poll, one dispatch: Clicked reports a pointer click and
				// a Space or Enter alike, so both paths leave from here.
				if click.Clicked(gtx) {
					if props.OnClick != nil {
						props.OnClick(gtx)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}

				s := controlface.State{
					Hovered: click.Hovered(),
					Pressed: click.Pressed(),
					Focused: gtx.Focused(click),
					// A live caller puts the toolbar trigger on the chrome band.
					StandsOn: tok.platform.SidebarMaterial,
				}

				return controlface.Pin(props.Pin).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					// The shadow is cast around the clickable rather than
					// inside it: it falls outside the control's own box, and
					// a Clickable clips what it wraps to that box.
					return controlface.Cast(gtx, controlface.Shadow(tok.platform), s.Focused, func(gtx layout.Context) layout.Dimensions {
						return click.Layout(gtx,
							func(gtx layout.Context) layout.Dimensions {
								semantic.ClassOp(semantic.Button).Add(gtx.Ops)
								semantic.LabelOp(props.Title).Add(gtx.Ops)
								semantic.DescriptionOp(desc).Add(gtx.Ops)
								semantic.EnabledOp(true).Add(gtx.Ops)
								return controlface.Draw(gtx, shaper, props.Title, tok.platform,
									tok.spacing, tok.title, tok.density, s)
							})
					})
				})
			}
		})
	})
}

// The shaper is required: pass tokens.Typography.Shaper(), or in a golden
// test its DeterministicShaper. The shadow reaches past the control on
// every side, so the layout.Widget paints more than it reports; in the light
// appearance the shadow alone tells the control from its band. The mark is
// not the caller's to choose, so the function takes no symbol. The height
// comes off d.ToolbarControlHeight: the platform draws a control in a
// toolbar band taller than one in a dialog. The live path registers the
// pointer area; see [Toolbar].
func RenderToolbar(
	shaper *text.Shaper,
	title string,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	titleStyle tokens.TextStyle,
	d tokens.Density,
	s ToolbarState,
) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return controlface.Cast(gtx, controlface.Shadow(p), s.face().Focused, func(gtx layout.Context) layout.Dimensions {
			return controlface.Draw(gtx, shaper, title, p, sp, titleStyle, d, s.face())
		})
	}
}

// It takes no surface: the platform gives its toolbar control an opaque
// fill of its own. It is exported so that a window deciding what its own
// chrome must clear uses the answer the trigger drew with.
func ToolbarFill(p tokens.PlatformColors, state tokens.State) color.NRGBA {
	return controlface.Fill(p, state)
}
