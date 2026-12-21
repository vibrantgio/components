package textsize

import (
	"image"

	"gioui.org/layout"
	"gioui.org/text"

	"github.com/reactivego/rx"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// SettingsRowLabel is the text of the label beside the slider.
const SettingsRowLabel = "Text size"

// The row's sizes, in dp. Provenance: DERIVED, in
// `organisation/reference/macos/controls.md` under "What the Settings
// window holds". No capture holds a platform Settings window.
const (
	settingsRowHeight   = 40
	settingsSliderWidth = 240
	// sliderHeight is the platform slider's height, as
	// "What the platform's slider draws offscreen" records it.
	sliderHeight = 16
)

// rowLook is the theme's latest values that the row draws in.
type rowLook struct {
	colors tokens.PlatformColors
	shaper *text.Shaper
	body   tokens.TextStyle
}

// SettingsContent is the content of the text size's group in the
// application's Settings window. It has the type of the content of a
// Settings group, and the group needs no title. The content is one row of
// the group: the label beside the slider at the row's start, and the slider
// with its symbols at the row's end. It draws in the theme th of the
// window, with the shaper of that theme, at the latest Value of
// [State.Values]. It draws no fill of its own: the row stands on the
// surface of the group. Nothing in the row follows the text size: the
// knob's place shows it.
//
// Each subscription has a slider of its own, so each window that the
// Settings item opens starts with the knob at the text size. The slider's
// Messages reach the application's update in the Settings window's
// messages, and the one case of [Message] gives them to [State.Update].
func (s *State) SettingsContent(th rx.Observable[theme.Theme]) rx.Observable[layout.Widget] {
	looks := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[rowLook] {
		return rx.Map(rx.CombineLatest2(t.Platform, t.Typography), func(n rx.Tuple2[tokens.PlatformColors, tokens.Typography]) rowLook {
			return rowLook{colors: n.First, shaper: n.Second.Shaper(), body: n.Second.Body}
		})
	})
	return rx.Defer(func() rx.Observable[layout.Widget] {
		sl := NewSlider()
		return rx.Map(rx.CombineLatest2(looks, s.values), func(c rx.Tuple2[rowLook, Value]) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return layoutRow(gtx, sl, c.First, c.Second)
			}
		})
	})
}

// layoutRow lays out the row as wide as the constraints and as tall as
// the row, and reports that size. The label beside the slider takes its
// weight from the fill that the frame holds. The Settings window gives
// its fill to each group's content; a host that gives none gets the
// window's fill here.
func layoutRow(gtx layout.Context, sl *Slider, lk rowLook, v Value) layout.Dimensions {
	p := lk.colors
	surface, ok := typeset.Fill(gtx)
	if !ok {
		surface = p.WindowBackground
		gtx = typeset.WithFill(gtx, surface)
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(settingsRowHeight))
	gtx.Constraints = layout.Exact(size)
	layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return typeset.Text(gtx, lk.shaper, SettingsRowLabel, lk.body, vgcolor.Flatten(p.Label, surface), 1)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(settingsSliderWidth), gtx.Dp(sliderHeight)))
			return sl.Layout(gtx, SliderStyle{Platform: p, Surface: surface, Shaper: lk.shaper, Body: lk.body}, v)
		}),
	)
	return layout.Dimensions{Size: size}
}
