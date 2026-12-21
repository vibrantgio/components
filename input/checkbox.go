package input

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// 16 dp, MEASURED off save-dialog-light.png and save-dialog-dark.png, the
// "Options:" checkbox at y 372–387, x 264–279 in both appearances.
const checkboxBoxSize = unit.Dp(16)

// MEASURED off save-dialog-light.png and save-dialog-dark.png: a circular fit
// to the corner's antialiased ramp answers r = 5.04 in the light appearance
// and r = 5.34 in the dark. The platform's corner is a continuous curve, which
// is what puts a circular fit above the radius the corner is drawn at. 5 is
// what a circular corner draws.
const checkboxCornerRadius = unit.Dp(5)

// 1 dp of the focus ring lies over the box, and the other 3 dp of the band lie
// past it. MEASURED, checkbox-focused-{light,dark}.png: the box runs x 264-279
// and the ring covers x 261-264 and x 279-282 across y=380, in both schemes.
const checkboxRingOver = unit.Dp(1)

// A radio's circle uses the gap too. MEASURED, save-dialog-{light,dark}.png:
// both "Options:" squares end at column 279, and both titles' first covered
// column is 286, six columns clear. It is spent whole, where
// [control.TextLeadDp] spends its reading less the first letter's bearing.
// Here only the covered columns are visible, so the six is spent to the first
// of them. The capture's own titles begin with an S the body role's face bears
// no column on, so they are covered column for column. A title whose first
// glyph does carry a bearing stands one column further out, as it would on the
// platform.
const controlTitleGap = unit.Dp(6)

// The check mark is the platform's white mark, MEASURED off
// keyboard-shortcuts-sheet-{light,dark}.png's checked "Mission Control" box:
// 10 × 10 px, 3 px in from each side of the 16 px box, a stroke 2.06 px wide
// with its long arm at 56.6° from the horizontal. checkLine is in the box's
// own units, 16 to a side. It is the least-squares fit of a round-capped,
// round-joined stroke 2.06 wide to the mean of both captures' coverage over
// the box. Gio's clip.Stroke caps and joins round, so the stroke is the centre
// line plus checkStroke.
const (
	checkGrid   = 16.0
	checkStroke = 2.06
)

var checkLine = [3]f32.Point{
	{X: 4.07, Y: 8.80},
	{X: 6.93, Y: 12.03},
	{X: 11.73, Y: 4.75},
}

// The zero value is an unchecked, idle, enabled box.
type CheckboxRenderState struct {
	Checked  bool
	Focused  bool
	Disabled bool

	// Empty draws the box alone.
	Title string

	// The platform's keyboard focus indicator is a coverage rather than a
	// colour, and it lands on this fill. The unchecked box's fill is a step
	// apart from this colour. The zero value is the window's own plane.
	Surface color.NRGBA

	// AccentSelection is true where Surface is a selected row in the
	// accent fill with white text. On it the unchecked box is that white at
	// accentSelectionCoverage over that fill, and the title is that white.
	AccentSelection bool
}

type CheckboxProps struct {
	// The title is part of the control: the whole row operates the box. Empty
	// draws the box alone.
	Title string

	// It is the screen-reader label. Empty falls back to Title.
	Description string

	// It is the initial state, read on subscribe.
	Checked bool

	// If non-nil, it disables the checkbox when it emits true.
	Disabled rx.Observable[bool]

	// The gtx argument is the layout.Context of the frame that processes the
	// toggle, so the callback can emit an mvu.MessageOp into gtx.Ops.
	OnChange func(gtx layout.Context, checked bool)

	// If non-nil, the checkbox emits mvu.MessageOp{Message} on every toggle.
	Message any

	// Surface answers the opaque fill the checkbox stands on. The checkbox
	// calls it on every frame, so a row that becomes selected moves the
	// box's fill with it. Leave it nil where the checkbox stands on the
	// window's own plane.
	Surface func(tokens.PlatformColors) color.NRGBA

	// AccentSelection answers, on every frame, whether Surface is a
	// selected row in the accent fill with white text. Nil answers false.
	AccentSelection func() bool
}

func Checkbox(th rx.Observable[theme.Theme], props CheckboxProps) rx.Observable[layout.Widget] {
	disabled := props.Disabled
	if disabled == nil {
		disabled = rx.Of(false)
	}

	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest4(t.Platform, t.Typography, t.Spacing, t.Density),
			func(n rx.Tuple4[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					body:     typ.SystemFont,
					capBand:  typ.FaceMetrics(typ.SystemFont).CapHeight,
					spacing:  n.Third,
					density:  n.Fourth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	inputs := rx.CombineLatest2(resolved, disabled)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		var b widget.Bool
		b.Value = props.Checked

		return rx.Map(inputs, func(next rx.Tuple2[resolvedTokens, bool]) layout.Widget {
			tok, dis := next.First, next.Second

			return func(gtx layout.Context) layout.Dimensions {
				if dis {
					gtx = gtx.Disabled()
				}

				// Update runs before Layout so that the callbacks fire on this
				// frame. b.Layout drains the event queue again and finds
				// nothing.
				if b.Update(gtx) {
					if props.OnChange != nil {
						props.OnChange(gtx, b.Value)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}

				foc := !dis && gtx.Focused(&b)

				// The title beside the symbol operates the box too, as it does
				// on the platform. The focus band straddles the symbol's box,
				// and a Clickable clips what it wraps, so the band is
				// collected inside and painted here, outside it.
				return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						semantic.CheckBox.Add(gtx.Ops)
						if desc := props.Description; desc != "" || props.Title != "" {
							if desc == "" {
								desc = props.Title
							}
							semantic.DescriptionOp(desc).Add(gtx.Ops)
						}
						return drawCheckbox(gtx, tok, CheckboxRenderState{
							Checked:         b.Value,
							Focused:         foc,
							Disabled:        dis,
							Title:           props.Title,
							Surface:         standsOn(props.Surface, tok.platform),
							AccentSelection: props.AccentSelection != nil && props.AccentSelection(),
						})
					})
				})
			}
		})
	})
}

// Production code uses Checkbox. Pass tokens.DefaultTypography.SystemFont and
// a shaper for the default desktop look; a state with no title reaches
// neither, and a nil shaper is then harmless. The static path always renders
// at tokens.Comfortable.
func RenderCheckbox(
	shaper *text.Shaper,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	body tokens.TextStyle,
	s CheckboxRenderState,
) layout.Widget {
	tok := resolvedTokens{
		platform: p,
		body:     body,
		capBand:  body.FaceMetrics().CapHeight,
		spacing:  sp,
		density:  tokens.Comfortable,
		shaper:   shaper,
	}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawCheckbox(gtx, tok, s)
		})
	}
}

// It answers zero when there is no title. A checkbox and a radio draw their
// titles with it, so the two cannot drift. The cap band, baseline up to the
// cap height, is centred on the symbol's row. MEASURED,
// save-dialog-{light,dark}.png: "Show startup screen" caps run y 375–385
// against a square of y 372–387, a band centre of 380.0 against the square's
// 379.5. The offset may be negative: the body role's line box is taller than
// the measured 22 px row, so the line box hangs above the row while the band
// sits where the platform puts it.
func titleBeside(gtx layout.Context, tok resolvedTokens, symbolRight, rowH int, title string, fg color.NRGBA) int {
	if title == "" {
		return 0
	}
	gap := gtx.Dp(controlTitleGap)

	inner := gtx
	inner.Constraints = layout.Constraints{Max: image.Pt(gtx.Constraints.Max.X-symbolRight-gap, gtx.Constraints.Max.Y)}
	if inner.Constraints.Max.X < 1 {
		inner.Constraints.Max.X = 1
	}

	mTitle := op.Record(gtx.Ops)
	dims := typeset.Text(inner, tok.shaper, title, tok.body, fg, 1)
	call := mTitle.Stop()

	st := op.Offset(image.Pt(symbolRight+gap, capBandOffset(gtx, tok, rowH, dims))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()

	return gap + dims.Size.X
}

func drawCheckbox(gtx layout.Context, tok resolvedTokens, s CheckboxRenderState) layout.Dimensions {
	// The symbol keeps its measured 16 dp box at every density. The footprint
	// is the density's checkbox row and the pointer target: the platform gives
	// a pointer the checkbox's row, never its symbol.
	boxSz := gtx.Dp(checkboxBoxSize)
	ctlSz := gtx.Dp(unit.Dp(tok.density.CheckboxRowHeight))
	if ctlSz < boxSz {
		ctlSz = boxSz
	}

	offX := (ctlSz - boxSz) / 2
	offY := (ctlSz - boxSz) / 2

	boxRect := image.Rectangle{
		Min: image.Pt(offX, offY),
		Max: image.Pt(offX+boxSz, offY+boxSz),
	}
	boxRad := gtx.Dp(checkboxCornerRadius)
	rrectOuter := clip.RRect{Rect: boxRect, SE: boxRad, SW: boxRad, NE: boxRad, NW: boxRad}

	standsOn := surface.Or(s.Surface, tok.platform.WindowBackground)

	switch {
	case s.Disabled:
		// MEASURED, save-panel-untinted-{light,dark}.png: the two switched-off
		// "Options:" checkboxes read #f2f2f2 light and #292929 dark on the
		// sheet, with no edge column in either scheme.
		fill := tok.platform.DisabledControlFill
		paint.FillShape(gtx.Ops, fill, rrectOuter.Op(gtx.Ops))
		if s.Checked {
			// No stored capture holds a switched-off checked box, so the mark
			// takes the colour the switched-off title takes beside it: the
			// platform's tertiary label, which reproduces the measured #bdbdbd
			// light and #595f62 dark of both checkbox titles on the sheet. No
			// contrast floor applies: the platform draws its switched-off
			// controls below any floor, and the title measures |Lc| 35.6 light
			// and -16.1 dark on the sheet.
			drawCheck(gtx, boxRect, boxSz, vgcolor.Flatten(tok.platform.TertiaryLabel, fill))
		}

	case s.Checked:
		// Without the mark, a list of checked boxes carries completion in hue
		// alone, which is the one channel a reader may not have. The fill is
		// the accent the platform draws, not controlAccentColor: MEASURED, the
		// Keyboard Shortcuts sheet's checked box reads #157bf5 light and
		// #1b81fb dark.
		paint.FillShape(gtx.Ops, tok.platform.AccentFill, rrectOuter.Op(gtx.Ops))
		drawCheck(gtx, boxRect, boxSz, tok.platform.AlternateSelectedControlText)

	default:
		// The step is the platform's separator flattened onto the fill the box
		// stands on. MEASURED, the find bar's Replace box: #e6e6e6 on #ffffff
		// light, #343434 on #1e1e1e dark, #393e42 on the tinted #23292e, each
		// the separator to the byte. MEASURED, the Keyboard Shortcuts sheet's
		// list: #d8d8d8 on the row's #efefef light, #4a4d50 on #363a3d dark,
		// the separator again.
		paint.FillShape(gtx.Ops, uncheckedFill(tok.platform, standsOn, s.AccentSelection), rrectOuter.Op(gtx.Ops))
	}

	// The ring is in the slack the density's footprint holds around the
	// symbol, so nothing about the control moves when it takes the keyboard.
	// At a footprint tighter than 22 dp the band reaches past the footprint,
	// which is why focus.RingOver defers it rather than drawing it in place.
	if s.Focused && !s.Disabled {
		// The box has no edge, so no field edge is under the band. MEASURED,
		// checkbox-focused-{light,dark}.png: the band's column over the box
		// reads the indicator over the box's #e6e6e6 light and #343434 dark,
		// at the coverage it has over the sheet.
		boxFill := uncheckedFill(tok.platform, standsOn, s.AccentSelection)
		if s.Checked {
			boxFill = tok.platform.AccentFill
		}
		focus.RingOver(gtx, checkboxRingOver, boxRect, boxRad,
			focus.RingColor(tok.platform, standsOn), focus.RingColor(tok.platform, boxFill))
	}

	// MEASURED, save-dialog-{light,dark}.png: an enabled title on that sheet
	// reads #272727 and #dddfdf, which is what the platform's label lands on
	// over it, where both switched-off checkbox titles read #bdbdbd and
	// #595f62.
	titleFg := vgcolor.Flatten(tok.platform.Label, standsOn)
	switch {
	case s.Disabled:
		titleFg = vgcolor.Flatten(tok.platform.TertiaryLabel, standsOn)
	case s.AccentSelection:
		titleFg = tok.platform.AlternateSelectedControlText
	}
	w := ctlSz
	if beside := titleBeside(gtx, tok, boxRect.Max.X, ctlSz, s.Title, titleFg); beside > 0 {
		// The row's height stays the measured one whatever the title's line
		// box is.
		w = boxRect.Max.X + beside
	}

	return layout.Dimensions{Size: image.Pt(w, ctlSz)}
}

// It is the coverage of the selection's white text colour for the unchecked
// box on a selected row in the accent fill. MEASURED,
// keyboard-shortcuts-row-selected-{light,dark}.png: the box reads #4086e5 on
// the selection's #1068de light and #3e7dd8 on #0e5dce dark, with no edge.
// Solved per channel, white's coverage is 0.201, 0.199 and 0.212 light, 0.199,
// 0.198 and 0.204 dark.
const accentSelectionCoverage = 51

func uncheckedFill(p tokens.PlatformColors, standsOn color.NRGBA, accentSelection bool) color.NRGBA {
	if accentSelection {
		white := p.AlternateSelectedControlText
		white.A = accentSelectionCoverage
		return vgcolor.Flatten(white, standsOn)
	}
	return vgcolor.Flatten(p.Separator, standsOn)
}

func drawCheck(gtx layout.Context, boxRect image.Rectangle, boxSz int, foreground color.NRGBA) {
	scale := float32(boxSz) / checkGrid
	org := f32.Pt(float32(boxRect.Min.X), float32(boxRect.Min.Y))
	var check clip.Path
	check.Begin(gtx.Ops)
	for i, u := range checkLine {
		at := org.Add(f32.Pt(u.X*scale, u.Y*scale))
		if i == 0 {
			check.MoveTo(at)
		} else {
			check.LineTo(at)
		}
	}
	paint.FillShape(gtx.Ops, foreground, clip.Stroke{
		Path:  check.End(),
		Width: checkStroke * scale,
	}.Op())
}
