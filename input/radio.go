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
)

// The circle is the checkbox's measured side length: the two controls stand
// beside each other in one form, so one of them being wider than the other is
// a defect. MEASURED, system-settings-grouped-box-light.png and -dark.png: the
// selected "Automatically based on mouse or trackpad" radio at x 253–268, y
// 696–711, both appearances agreeing to the pixel. A least-squares circle
// fitted to that disc's sub-pixel edges lands on a centre of (261.00, 704.00)
// with r = 8.17, rms 0.084 px, light and r = 8.12, rms 0.073 px, dark. The fit
// sits a fifth of a pixel over 8 because it reads an antialiased rim.
// radioDotSize is MEASURED off the same two captures: the same fit to the
// white dot reads 5.00 px across, r = 2.50 at an rms of 0.025 px light and
// 0.024 px dark.
const (
	radioCircleSize = checkboxBoxSize
	radioDotSize    = unit.Dp(5)
)

// All fields default to false (normal/unselected/idle).
type RadioRenderState struct {
	Selected bool
	Focused  bool
	Disabled bool

	// Empty draws the disc alone.
	Title string

	// The platform's keyboard focus indicator is a coverage rather than a
	// colour, and it lands on this fill. The zero value is the window's own
	// plane.
	Surface color.NRGBA
}

type RadioProps struct {
	// The title is part of the control: the whole row operates it. Empty draws
	// the disc alone.
	Title string

	// It is the screen-reader label. Empty falls back to Title.
	Description string

	// It is the initial state, read on subscribe.
	Selected bool

	// If non-nil, it disables the radio when it emits true.
	Disabled rx.Observable[bool]

	// The gtx argument is the layout.Context of the frame that processes the
	// toggle, so the callback can emit an mvu.MessageOp into gtx.Ops.
	OnChange func(gtx layout.Context, selected bool)

	// If non-nil, the radio emits mvu.MessageOp{Message} on every toggle.
	Message any
}

func Radio(th rx.Observable[theme.Theme], props RadioProps) rx.Observable[layout.Widget] {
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
		b.Value = props.Selected

		return rx.Map(inputs, func(next rx.Tuple2[resolvedTokens, bool]) layout.Widget {
			tok, dis := next.First, next.Second

			return func(gtx layout.Context) layout.Dimensions {
				if dis {
					gtx = gtx.Disabled()
				}

				if b.Update(gtx) {
					if props.OnChange != nil {
						props.OnChange(gtx, b.Value)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}

				foc := !dis && gtx.Focused(&b)

				// The title beside the symbol operates the radio too, as it
				// does on the platform. The focus band straddles the disc, and
				// a Clickable clips what it wraps, so the band is collected
				// inside and painted here, outside it.
				return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						semantic.RadioButton.Add(gtx.Ops)
						if desc := props.Description; desc != "" || props.Title != "" {
							if desc == "" {
								desc = props.Title
							}
							semantic.DescriptionOp(desc).Add(gtx.Ops)
						}
						return drawRadio(gtx, tok, RadioRenderState{
							Selected: b.Value,
							Focused:  foc,
							Disabled: dis,
							Title:    props.Title,
						})
					})
				})
			}
		})
	})
}

// Production code uses Radio. The parameters are [RenderCheckbox]'s and mean
// the same things.
func RenderRadio(
	shaper *text.Shaper,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	body tokens.TextStyle,
	s RadioRenderState,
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
			return drawRadio(gtx, tok, s)
		})
	}
}

func drawRadio(gtx layout.Context, tok resolvedTokens, s RadioRenderState) layout.Dimensions {
	// The symbol keeps its 16 dp circle at every density. The footprint is the
	// density's checkbox row, which the radio stands in beside the box, and
	// the pointer target: the platform gives a pointer the button's row, never
	// its circle.
	circleSz := gtx.Dp(radioCircleSize)
	ctlSz := gtx.Dp(unit.Dp(tok.density.CheckboxRowHeight))
	if ctlSz < circleSz {
		ctlSz = circleSz
	}

	cx := ctlSz / 2
	cy := ctlSz / 2

	outerRect := image.Rectangle{
		Min: image.Pt(cx-circleSz/2, cy-circleSz/2),
		Max: image.Pt(cx+circleSz/2, cy+circleSz/2),
	}

	// The symbol is drawn with fills only: clip.Stroke's anti-aliasing varies
	// between GPU context initialisations and these are golden-tested.
	standsOn := surface.Or(s.Surface, tok.platform.WindowBackground)

	// The dot is drawn on the disc's own centre, which its odd measured
	// diameter cannot reach from a whole-pixel rectangle: the platform's dot
	// straddles the boundary the centre falls on. The shape carries the half
	// pixel its rectangle is short of that centre, which is nothing at all
	// when the scale makes the diameter even.
	fillDot := func(c color.NRGBA) {
		dotSz := gtx.Dp(radioDotSize)
		r := image.Rectangle{
			Min: image.Pt(cx-dotSz/2, cy-dotSz/2),
			Max: image.Pt(cx-dotSz/2+dotSz, cy-dotSz/2+dotSz),
		}
		off := f32.Pt(
			float32(cx)-float32(r.Min.X+r.Max.X)/2,
			float32(cy)-float32(r.Min.Y+r.Max.Y)/2,
		)
		defer op.Affine(f32.Affine2D{}.Offset(off)).Push(gtx.Ops).Pop()
		paint.FillShape(gtx.Ops, c, clip.Ellipse(r).Op(gtx.Ops))
	}

	switch {
	case s.Disabled:
		// No capture holds a switched-off radio button, so this is the
		// checkbox's reading carried across: the two controls stand beside
		// each other in one form and the platform draws them as one family.
		fill := tok.platform.DisabledControlFill
		paint.FillShape(gtx.Ops, fill, clip.Ellipse(outerRect).Op(gtx.Ops))
		if s.Selected {
			// No stored capture holds a switched-off selected radio, so the
			// dot takes the colour the switched-off title takes beside it, as
			// the check does. No contrast floor applies here either: the
			// platform draws its switched-off controls below any floor.
			fillDot(vgcolor.Flatten(tok.platform.TertiaryLabel, fill))
		}

	case s.Selected:
		// MEASURED, system-settings-radios-{light,dark}.png: #157bf5 light and
		// #1b81fb dark over the whole disc, with no edge.
		paint.FillShape(gtx.Ops, tok.platform.AccentFill, clip.Ellipse(outerRect).Op(gtx.Ops))
		fillDot(tok.platform.AlternateSelectedControlText)

	default:
		// The disc's fill is the platform's separator flattened onto the
		// surface the disc stands on. MEASURED,
		// system-settings-radios-{light,dark}.png: r 8, #dfdfdf on the grouped
		// box's #f7f7f7 light, #3f4346 on #2a2f32 dark, and one fill from edge
		// to edge. MEASURED, finder-view-options-{light,dark}.png: #e6e6e6 on
		// #ffffff light, #393d3e on #232829 dark. Each value is the separator
		// to the byte.
		paint.FillShape(gtx.Ops, uncheckedFill(tok.platform, standsOn, false), clip.Ellipse(outerRect).Op(gtx.Ops))
	}

	// No capture holds a focused radio button, so the ring takes the field's
	// placement, 2 dp over the disc and 2 dp past it: that placement is
	// unmeasured for the radio button. The ring composites over the disc and
	// recolours nothing, so a focused chosen radio keeps the accent that says
	// it is chosen.
	if s.Focused && !s.Disabled {
		discFill := uncheckedFill(tok.platform, standsOn, false)
		if s.Selected {
			discFill = tok.platform.AccentFill
		}
		focus.RingEllipse(gtx, outerRect,
			focus.RingColor(tok.platform, standsOn), focus.RingColor(tok.platform, discFill))
	}

	titleFg := vgcolor.Flatten(tok.platform.Label, standsOn)
	if s.Disabled {
		titleFg = vgcolor.Flatten(tok.platform.TertiaryLabel, standsOn)
	}
	w := ctlSz
	if beside := titleBeside(gtx, tok, outerRect.Max.X, ctlSz, s.Title, titleFg); beside > 0 {
		w = outerRect.Max.X + beside
	}

	return layout.Dimensions{Size: image.Pt(w, ctlSz)}
}
