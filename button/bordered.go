package button

import (
	"image"
	"image/color"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"

	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/controlface"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
)

// Production code uses Button with Props.Variant set to [Chrome] and Props.Icon
// set, or [BorderedShadow] around [BorderedFace] where the caller owns the
// control's widget.Clickable.
func RenderBordered(
	icon func(gtx layout.Context, sizePx int, col color.NRGBA),
	p tokens.PlatformColors,
	rad tokens.RadiusScale,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	face := BorderedFace(icon, p, rad, d, s)
	return func(gtx layout.Context) layout.Dimensions {
		return BorderedShadow(gtx, p, s, face)
	}
}

// It is separate from the shadow because gioui.org/widget's Clickable clips
// whatever it wraps to the box its layout.Widget reports, and the shadow falls
// outside the box. A caller that owns the control's Clickable lays this out
// INSIDE it and calls [BorderedShadow] AROUND it.
func BorderedFace(
	icon func(gtx layout.Context, sizePx int, col color.NRGBA),
	p tokens.PlatformColors,
	rad tokens.RadiusScale,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: p, radius: rad, density: d}
	return func(gtx layout.Context) layout.Dimensions {
		return drawBorderedSymbol(gtx, icon, tok, s)
	}
}

// w is [BorderedFace] or something wrapping it, a widget.Clickable included. A
// control of the [Form] variant casts none: the shadow was measured on a band
// and belongs to the chrome variant.
func BorderedShadow(gtx layout.Context, p tokens.PlatformColors, s RenderState, w layout.Widget) layout.Dimensions {
	if s.Variant != Chrome {
		return w(gtx)
	}
	return controlface.Cast(gtx, borderedShadow(p, s), s.Focused && !s.Disabled, w)
}

// MEASURED, the toolbar bands of mail-window.png, notes-toolbar.png and
// voicememos-window.png: a control carrying one symbol and nothing else is
// [control.ChromeMarkDp] of mark with [control.ChromeMarkSideDp] clear on each
// side, at the toolbar control's own height.
//
// A form control's corner is the measured [tokens.RadiusScale.Md]:
// save-dialog-{light,dark}.png's "Cancel" fits r = 6.11 light and 6.17 dark.
// Its mark stands in [control.FormMarkBox] rather than in the band's 24 dp box,
// which in a 24 dp control would leave the symbol no room at all.
func drawBorderedSymbol(gtx layout.Context, icon func(gtx layout.Context, sizePx int, col color.NRGBA), tok resolvedTokens, s RenderState) layout.Dimensions {
	p := tok.platform
	h := min(gtx.Dp(unit.Dp(s.Variant.Height(tok.density))), gtx.Constraints.Max.Y)
	mark, markTop := gtx.Dp(control.ChromeMarkDp), 0
	switch s.Variant {
	case Chrome:
		markTop = (h - mark) / 2
	case FindBar:
		mark = gtx.Dp(findBarMarkDp)
		markTop = (h - mark) / 2
	default:
		mark, markTop = control.FormMarkBox(gtx, h)
	}
	w := mark + 2*gtx.Dp(control.ChromeMarkSideDp)
	if s.Variant == FindBar {
		w = gtx.Dp(findBarSegmentDp)
	}
	w = min(w, gtx.Constraints.Max.X)
	size := image.Pt(w, h)
	box := image.Rectangle{Max: size}

	fill, fg := borderedColors(p, s)
	faceState := controlface.State{
		Hovered:  s.Hovered && !s.Disabled,
		Pressed:  s.Pressed && !s.Disabled,
		Focused:  s.Focused && !s.Disabled,
		Checked:  s.Checked && s.Variant != FindBar,
		StandsOn: surface.Or(s.Surface, p.SidebarMaterial),
	}
	var outer clip.RRect
	if s.Variant == Chrome {
		outer = controlface.Capsule(gtx, box, p, fill, faceState)
	} else {
		outer = controlface.PushButton(gtx, box, s.Variant.corner(gtx, tok.radius), p, fill, faceState)
	}

	// The symbol is clipped to the control's own shape so a mark wider than the
	// control is cut by the control rather than drawn past it.
	if icon != nil && mark > 0 {
		area := outer.Push(gtx.Ops)
		off := op.Offset(image.Pt((w-mark)/2, markTop)).Push(gtx.Ops)
		icon(gtx, mark, fg)
		off.Pop()
		area.Pop()
	}

	if !s.Disabled {
		pointershape.OverSize(gtx.Ops, size, pointer.CursorPointer)
	}
	return layout.Dimensions{Size: size}
}

// Emphasis reaches none of them. There is one bordered control per variant and
// the platform draws each one way.
func borderedColors(p tokens.PlatformColors, s RenderState) (fill, fg color.NRGBA) {
	if s.Disabled {
		standsOn := surface.Or(s.Surface, p.SidebarMaterial)
		fill = control.Faded(variantRestingFill(p, s.Variant), standsOn)
		return fill, vgcolor.Flatten(p.DisabledControlText, fill)
	}
	fill = variantFill(p, s.Variant, controlState(s))
	return fill, variantForeground(p, s.Variant, fill)
}

// The push button lays no hover overlay; [controlface.FormFill] holds the
// measurement.
func variantFill(p tokens.PlatformColors, v Variant, st tokens.State) color.NRGBA {
	switch v {
	case Chrome:
		return controlface.Fill(p, st)
	case FindBar:
		return findBarFill(p, st)
	}
	return controlface.FormFill(p, st)
}

func findBarFill(p tokens.PlatformColors, st tokens.State) color.NRGBA {
	switch st {
	case tokens.StatePressed:
		return vgcolor.Flatten(p.PressOverlay, p.PushButtonFill)
	case tokens.StateHover:
		return vgcolor.Flatten(p.HoverOverlay, p.PushButtonFill)
	}
	return p.PushButtonFill
}

func variantRestingFill(p tokens.PlatformColors, v Variant) color.NRGBA {
	return variantFill(p, v, tokens.StateNormal)
}

func variantForeground(p tokens.PlatformColors, v Variant, fill color.NRGBA) color.NRGBA {
	if v == Chrome {
		return controlface.Mark(p, fill)
	}
	return controlface.FormForeground(p, fill)
}

// The shadow fades with the control while it is switched off: a control that is
// not offering itself does not stand off its band as one that is. A form
// control casts none, so this is not reached there.
func borderedShadow(p tokens.PlatformColors, s RenderState) tokens.DropShadow {
	sh := controlface.Shadow(p)
	if s.Disabled {
		return control.FadedShadow(sh)
	}
	return sh
}

// Press wins over hover, because a pressed control is under the pointer by
// definition.
func controlState(s RenderState) tokens.State {
	switch {
	case s.Pressed:
		return tokens.StatePressed
	case s.Hovered:
		return tokens.StateHover
	case s.Focused:
		return tokens.StateFocus
	}
	return tokens.StateNormal
}
