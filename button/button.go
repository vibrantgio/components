package button

import (
	"fmt"
	"image"
	"image/color"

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
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/controlface"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// Emphasis is a colour property and nothing else: the drawn control keeps the
// density's size, the pointer target keeps that size with it, and the focus
// ring keeps its shape, width and place in every emphasis.
type Emphasis int

const (
	Filled Emphasis = iota

	Tonal

	Ghost
)

func (e Emphasis) String() string {
	switch e {
	case Filled:
		return "filled"
	case Tonal:
		return "tonal"
	case Ghost:
		return "ghost"
	}
	return fmt.Sprintf("Emphasis(%d)", int(e))
}

type Variant uint8

const (
	Form Variant = iota

	// [Emphasis] reaches nothing here. A button carrying TEXT draws the form
	// variant whatever this says: every control titled with a symbol in the
	// stored toolbar bands is bordered, and no stored band holds a toolbar
	// button with a word in it to measure one from.
	//
	// The drop shadow belongs to this variant and not to borderedness. It was
	// measured on a band (the toolbar controls of finder-window.png,
	// mail-window.png and notes-toolbar.png), and it tells a control from a
	// band it matches in the light appearance, where the platform gives both
	// #ffffff.
	Chrome

	// [Emphasis] reaches nothing here.
	//
	// MEASURED, textedit-find-empty-{light,dark}.png: Done is 48 by 20 at y
	// 38-57 with its title 11 px clear of the fill at each side, and its top
	// row's coverage steps fit a corner of about 5 px. Its title runs x 473-498
	// with a cap band of 8 rows, which is the 11 pt small system font and not
	// the 13 pt one: the title is set in SmallSystemFont.
	FindBar
)

// The provenance is on [FindBar].
const (
	findBarHeightDp    unit.Dp = 20
	findBarCornerDp    unit.Dp = 5
	findBarTitleSideDp unit.Dp = 11
)

// MEASURED, every bordered control in the five stored toolbar bands runs 36 px
// where the same machine's Save panel draws its push button and its pop-up at
// 24 (controls.md, "The toolbar control's height, capture by capture"). So a
// caller names the variant and the height follows it.
func (v Variant) Height(d tokens.Density) float32 {
	switch v {
	case Chrome:
		return d.ToolbarControlHeight
	case FindBar:
		return float32(findBarHeightDp)
	}
	return d.ControlHeight
}

// The chrome capsule takes half its height and does not ask.
func (v Variant) corner(gtx layout.Context, rad tokens.RadiusScale) int {
	if v == FindBar {
		return gtx.Dp(findBarCornerDp)
	}
	return gtx.Dp(unit.Dp(rad.Md))
}

func (v Variant) String() string {
	switch v {
	case Form:
		return "form"
	case Chrome:
		return "chrome"
	case FindBar:
		return "find bar"
	}
	return fmt.Sprintf("Variant(%d)", int(v))
}

// The zero value is Filled emphasis at rest. Production code uses Button, which
// takes the interaction half from the Gio event system and copies the emphasis
// off Props.Emphasis.
type RenderState struct {
	// It lives here because Render and RenderIcon take exactly one parameter
	// that is not a token and this is it. Zero is Filled.
	Emphasis Emphasis

	// On the text and icon paths [Chrome] is read on the symbol path alone and
	// [FindBar] on both.
	Variant Variant

	// Fill and Foreground pin a colour fixed from outside the palette, which a
	// change of scheme must not move: a destructive confirmation carrying the
	// one red its platform pins for that meaning, where a status role would
	// hand it the scheme's own idea of red instead.
	//
	// The two are one pin and are honoured together. Leave either half unset
	// (alpha zero, which is no colour a fill could use) and the emphasis takes
	// the platform's default-button pair instead, so a half-written pin renders
	// the stock button rather than an invisible title. Tonal and Ghost ignore
	// both: neither carries a fill of its own to pin.
	Fill       color.NRGBA
	Foreground color.NRGBA

	// The platform's press overlay, its seam, its control text and its disabled
	// text all carry a coverage rather than a colour, so what each lands as
	// depends on what is under it. The zero value is the window's own plane.
	Surface color.NRGBA

	Hovered  bool
	Focused  bool
	Pressed  bool
	Disabled bool

	// It is read on the bordered paths alone; the text and icon buttons ignore
	// it.
	Checked bool
}

type Props struct {
	Title string

	// The screen reader reads it. An empty Description falls back to Title.
	Description string

	Emphasis Emphasis

	Variant Variant

	// Set both or neither; the zero value keeps the emphasis' own colours.
	Fill       color.NRGBA
	Foreground color.NRGBA

	// Set it where the button does not stand on the window's own plane (on a
	// card, a selected row, a coloured fill), so that the platform's press
	// overlay, seam and text land as they do there.
	Surface color.NRGBA

	// It is read on the chrome symbol path alone; the text and icon buttons
	// ignore it.
	Checked bool

	// The painter draws into a sizePx×sizePx box at the current origin in
	// colour col, via clip.Path or clip.Stroke, so output stays
	// golden-deterministic (no font or SVG rasterisation).
	Icon func(gtx layout.Context, sizePx int, col color.NRGBA)

	// When Symbol is set, Icon is ignored. A painter in Icon has no name, so
	// beside a title it is drawn at the keyline's size.
	Symbol icons.Name

	// A nil Disabled means always enabled.
	Disabled rx.Observable[bool]

	// The gtx argument is the layout.Context active on the frame when the click
	// is processed, so a callback may emit mvu.MessageOp{Message:
	// ...}.Add(gtx.Ops).
	OnClick func(gtx layout.Context)

	// A nil Message emits nothing.
	Message any

	// The caller then owns &Clickable as the button's focus tag, usable with
	// key.FocusCmd, key.Filter{Focus: …} and an external Tab cycle, and may
	// detect activation via Clickable.Clicked(gtx). This lets a container drive
	// focus and trap Tab without a doubled focus ring. When nil the button
	// allocates and owns its own clickable.
	Clickable *widget.Clickable

	// Leave it nil in normal use: the button then shapes its title with the
	// theme's shaper, which is built once for the process and shared by every
	// component reading that typography.
	//
	// A shaper is not safe to use from two goroutines; Gio lays the layout tree
	// out on the one goroutine that runs the event loop, which is what makes
	// sharing it correct.
	Shaper *text.Shaper
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	title    tokens.TextStyle // the SystemFont role: typeface, weight, size, line height
	small    tokens.TextStyle // the SmallSystemFont role, the find bar button's title
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	density  tokens.Density
	shaper   *text.Shaper // the theme's shaper; nil in the Render/RenderIcon path
}

// A button fills the width it is given, so a fixed-size button is laid out
// inside a constrained box.
func Button(th rx.Observable[theme.Theme], props Props) rx.Observable[layout.Widget] {
	disabled := props.Disabled
	if disabled == nil {
		disabled = rx.Of(false)
	}
	icon := props.Icon
	if props.Symbol != "" {
		icon = icons.Mark(props.Symbol)
	}

	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Typography, t.Spacing, t.Radius, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					title:    typ.SystemFont,
					small:    typ.SmallSystemFont,
					spacing:  n.Third,
					radius:   n.Fourth,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	inputs := rx.CombineLatest2(resolved, disabled)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		// The clickable is allocated once per subscription, so it survives all
		// theme and disabled emissions for the lifetime of this button
		// instance.
		var ownClick widget.Clickable

		return rx.Map(inputs, func(next rx.Tuple2[resolvedTokens, bool]) layout.Widget {
			tok, dis := next.First, next.Second

			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}

			return func(gtx layout.Context) layout.Dimensions {
				// The band a focused control has straddles its own box,
				// and a Clickable clips what it wraps to that box, so the
				// band is collected inside and painted here, outside it.
				return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					if dis {
						gtx = gtx.Disabled()
					}

					click := props.Clickable
					if click == nil {
						click = &ownClick
					}

					// Clicked also handles Space/Enter via widget.Clickable.
					if click.Clicked(gtx) {
						if props.OnClick != nil {
							props.OnClick(gtx)
						}
						if props.Message != nil {
							mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
						}
					}

					hov := click.Hovered()
					prs := click.Pressed()
					foc := !dis && gtx.Focused(click)

					desc := props.Description
					if desc == "" {
						desc = props.Title
					}

					iconOnly := icon != nil && props.Title == ""

					state := RenderState{
						Emphasis:   props.Emphasis,
						Variant:    props.Variant,
						Fill:       props.Fill,
						Foreground: props.Foreground,
						Surface:    props.Surface,
						Checked:    props.Checked,
						Hovered:    hov,
						Focused:    foc,
						Pressed:    prs,
						Disabled:   dis,
					}
					chromeSymbol := iconOnly && state.Variant == Chrome
					findBarSymbol := iconOnly && state.Variant == FindBar

					// A control's pointer target is the control, so density
					// moves the target with the pixels.
					body := func(gtx layout.Context) layout.Dimensions {
						return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							semantic.ClassOp(semantic.Button).Add(gtx.Ops)
							semantic.LabelOp(props.Title).Add(gtx.Ops)
							semantic.DescriptionOp(desc).Add(gtx.Ops)
							semantic.EnabledOp(!dis).Add(gtx.Ops)
							if chromeSymbol || findBarSymbol {
								return drawBorderedSymbol(gtx, icon, tok, state)
							}
							if iconOnly {
								return drawIconButton(gtx, icon, tok, state)
							}
							return drawButton(gtx, shaper, props.Title, icon, props.Symbol, tok, state)
						})
					}
					if chromeSymbol {
						// The shadow the chrome variant casts falls outside the
						// control's own box, and a Clickable clips what it wraps
						// to that box, so it is cast around the clickable.
						return controlface.Cast(gtx, borderedShadow(tok.platform, state), state.Focused && !state.Disabled, body)
					}
					return body(gtx)
				})
			}
		})
	})
}

// Production code uses Button, which reads titleStyle and d off the theme.
// titleStyle is the SystemFont role's whole text style, and the SmallSystemFont
// role's for the [FindBar] variant. Pass tokens.PlatformLight,
// tokens.DefaultTypography.SystemFont and tokens.Comfortable for the default
// desktop look.
//
// The title box is titleStyle.LineHeight tall, so the button's height derives
// from the type role rather than from which letters the title happens to
// contain. Handing the number to gioui.org/widget.Label does not achieve that
// (it changes nothing on a single line), so the layout goes through
// theme/typeset.
//
// The drawn height is max(d.ControlHeight, LineHeight):
// [tokens.Density.ControlHeight] is a floor, not a height.
func Render(
	shaper *text.Shaper,
	title string,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	titleStyle tokens.TextStyle,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, radius: rad, title: titleStyle, density: d}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawButton(gtx, shaper, title, nil, "", tok, s)
		})
	}
}

// Pass tokens.Comfortable for the default desktop look. Production code uses
// Button with Props.Icon and, when a container drives focus, Props.Clickable.
func RenderIcon(
	icon func(gtx layout.Context, sizePx int, col color.NRGBA),
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, radius: rad, density: d}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawIconButton(gtx, icon, tok, s)
		})
	}
}

// Room enough that no single-line title this library draws is broken or elided
// by it, which is what makes the measured width the title's own.
const titleRoom = 1 << 20

func drawButton(gtx layout.Context, shaper *text.Shaper, title string, icon func(gtx layout.Context, sizePx int, col color.NRGBA), name icons.Name, tok resolvedTokens, s RenderState) layout.Dimensions {
	if s.Variant == FindBar {
		return drawFindBarButton(gtx, shaper, title, icon, name, tok, s)
	}
	padH := gtx.Dp(unit.Dp(tok.density.PaddingX))
	minH := gtx.Dp(unit.Dp(tok.density.ControlHeight))
	// MEASURED, save-dialog-{light,dark}.png, the push button's own corner:
	// a circular fit to the per-row coverage of "Cancel"'s corners, its
	// extremes pinned, gives r = 6.11 light (rms 0.088 px) and r = 6.17 dark
	// (rms 0.069), all four corners agreeing to the hundredth — which is
	// RadiusScale.Md. Every circular fit in that reference sits above the
	// radius drawn, the platform's corner being a continuous curve.
	rad := gtx.Dp(unit.Dp(tok.radius.Md))

	bg, fg, ringOut, ringOver := buttonColors(tok.platform, s)

	// The title is measured with the width it needs rather than the width the
	// caller's box leaves it: a button's box is a budget and not a cap. Capping
	// the title here would have it elided into a box the platform would have
	// widened instead.
	titleGtx := typeset.WithFill(gtx, fillOr(bg, surface.Or(s.Surface, tok.platform.WindowBackground)))
	titleGtx.Constraints.Min = image.Pt(0, 0)
	titleGtx.Constraints.Max.X = titleRoom

	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(titleGtx, shaper, title, tok.title, fg, 1)
	titleCall := mTitle.Stop()
	group := newTitleGroup(gtx, titleCall, titleDims.Size, icon, name, tok.title, fg)

	// The platform sizes a push button to its own title and holds a minimum
	// under it, which is what a caller's box states here.
	btnW := gtx.Constraints.Max.X
	if btnW < group.size.X+2*padH {
		btnW = group.size.X + 2*padH
	}
	btnH := group.size.Y
	if btnH < minH {
		btnH = minH
	}
	btnSize := image.Pt(btnW, btnH)

	rrect := clip.RRect{Rect: image.Rectangle{Max: btnSize}, SE: rad, SW: rad, NE: rad, NW: rad}
	paint.FillShape(gtx.Ops, bg, rrect.Op(gtx.Ops))

	// The focus ring does not grow the box the button reports.
	if s.Focused {
		focus.Ring(gtx, image.Rectangle{Max: btnSize}, rad, ringOut, ringOver)
	}

	group.add(gtx, (btnW-group.size.X)/2, btnH)

	if !s.Disabled {
		pointershape.OverSize(gtx.Ops, btnSize, pointer.CursorPointer)
	}

	return layout.Dimensions{Size: btnSize}
}

func drawIconButton(gtx layout.Context, icon func(gtx layout.Context, sizePx int, col color.NRGBA), tok resolvedTokens, s RenderState) layout.Dimensions {
	side := gtx.Dp(unit.Dp(tok.density.ControlHeight))
	rad := gtx.Dp(unit.Dp(tok.radius.Md)) // the measured push-button corner; see drawButton
	sz := image.Pt(side, side)

	bg, fg, ringOut, ringOver := buttonColors(tok.platform, s)

	rrect := clip.RRect{Rect: image.Rectangle{Max: sz}, SE: rad, SW: rad, NE: rad, NW: rad}
	paint.FillShape(gtx.Ops, bg, rrect.Op(gtx.Ops))

	if s.Focused {
		focus.Ring(gtx, image.Rectangle{Max: sz}, rad, ringOut, ringOver)
	}

	if icon != nil {
		symbol := gtx.Dp(unit.Dp(tok.density.SymbolSize))
		if symbol < 1 || symbol > side {
			symbol = side
		}
		pad := (side - symbol) / 2
		off := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
		icon(gtx, symbol, fg)
		off.Pop()
	}

	if !s.Disabled {
		pointershape.OverSize(gtx.Ops, sz, pointer.CursorPointer)
	}
	return layout.Dimensions{Size: sz}
}

// An unused part comes back at alpha zero, which is no colour a fill could
// use.
//
// Every one of them is opaque. The platform's press overlay, control text and
// disabled text each carry a coverage, and the platform composites those in
// encoded sRGB where Gio's rasterizer would composite them in linear light. So
// each is flattened here onto the fill it actually lands on, and Gio is handed
// a colour rather than a coverage.
//
// No emphasis draws an edge, in any state. MEASURED,
// save-dialog-{light,dark}.png: the "Cancel" push button's boundary steps in
// one row or column from the sheet to its own fill on every side, with no
// stroke of a third value anywhere on it. MEASURED,
// control-pressed-{light,dark}.png: the held "Cancel" reads the same way.
//
// MEASURED, control-pressed-{light,dark}.png: a held push button reads #d5d5d5
// and #474d52, the press overlay straight over the push button's fill with no
// hover beneath it. No stored capture holds a control with no fill of its own
// under the pointer, so nothing measures the Ghost case and it takes the hover
// overlay over the surface it stands on. Neither state capture holds the
// DEFAULT button, so the press overlay composites over the default fill on the
// same rule as everywhere else.
//
// The platform draws a disabled default action as an ordinary disabled button,
// so every emphasis that carries a fill falls back to the push button's fill
// first and fades from there. MEASURED, save-dialog-{light,dark}.png: the
// switched-off "Options:" checkbox reads #f2f2f2 and #2e3439 against the
// enabled pop-up's #ececec and #333a3f seventeen rows above it on the same
// sheet.
func buttonColors(p tokens.PlatformColors, s RenderState) (bg, fg, ringOut, ringOver color.NRGBA) {
	standsOn := surface.Or(s.Surface, p.WindowBackground)

	switch s.Emphasis {
	case Tonal:
		bg, fg = p.PushButtonFill, p.ControlText

	case Ghost:
		fg = p.ControlText

	default: // Filled
		if pinnedFill(s) {
			bg, fg = s.Fill, s.Foreground
		} else {
			bg, fg = p.DefaultButtonFill, p.AlternateSelectedControlText
		}
	}

	if s.Disabled {
		fg = p.DisabledControlText
		if s.Emphasis != Ghost {
			bg = control.Faded(p.PushButtonFill, standsOn)
		}
	}

	// Under the pointer the push button (Filled and Tonal) lays no overlay:
	// MEASURED, save-panel-cancel-{rest,hover}-{light,dark}.png differ in 0
	// pixels. A press wins over a hover: the two are one answer and not two
	// laid on each other.
	if !s.Disabled {
		switch {
		case s.Pressed:
			bg = vgcolor.Flatten(p.PressOverlay, fillOr(bg, standsOn))
		case s.Hovered && s.Emphasis == Ghost:
			bg = vgcolor.Flatten(p.HoverOverlay, fillOr(bg, standsOn))
		}
	}
	beneath := fillOr(bg, standsOn)
	return bg, vgcolor.Flatten(fg, beneath), focus.RingColor(p, standsOn), focus.RingColor(p, beneath)
}

// Alpha zero is no fill.
func fillOr(bg, standsOn color.NRGBA) color.NRGBA {
	if bg.A == 0 {
		return standsOn
	}
	return bg
}

// Both halves must be there: a fill is no fill at alpha zero, and a foreground
// at alpha zero would draw a title nobody can read.
func pinnedFill(s RenderState) bool {
	return s.Fill.A != 0 && s.Foreground.A != 0
}

// It does not take the width the caller leaves it, because the platform sizes
// Done to its title.
func drawFindBarButton(gtx layout.Context, shaper *text.Shaper, title string, icon func(gtx layout.Context, sizePx int, col color.NRGBA), name icons.Name, tok resolvedTokens, s RenderState) layout.Dimensions {
	p := tok.platform
	fill, fg := borderedColors(p, s)

	titleGtx := typeset.WithFill(gtx, fill)
	titleGtx.Constraints.Min = image.Pt(0, 0)
	titleGtx.Constraints.Max.X = titleRoom
	mTitle := op.Record(gtx.Ops)
	style := tok.title
	if tok.small.Size > 0 {
		style = tok.small
	}
	titleDims := typeset.Text(titleGtx, shaper, title, style, fg, 1)
	titleCall := mTitle.Stop()
	group := newTitleGroup(gtx, titleCall, titleDims.Size, icon, name, style, fg)

	h := gtx.Dp(findBarHeightDp)
	w := max(group.size.X+2*gtx.Dp(findBarTitleSideDp), gtx.Constraints.Min.X)
	size := image.Pt(w, h)
	controlface.PushButton(gtx, image.Rectangle{Max: size}, FindBar.corner(gtx, tok.radius), p, fill, controlface.State{
		Focused:  s.Focused && !s.Disabled,
		StandsOn: surface.Or(s.Surface, p.SidebarMaterial),
	})

	group.add(gtx, (w-group.size.X)/2, h)

	if !s.Disabled {
		pointershape.OverSize(gtx.Ops, size, pointer.CursorPointer)
	}
	return layout.Dimensions{Size: size}
}
