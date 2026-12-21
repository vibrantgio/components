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

const SettingsRowLabel = "Text size"

// The row's sizes are in dp. Provenance: DERIVED, in the stored reference
// under "What the Settings window holds". No capture holds a platform Settings
// window.
const (
	settingsRowHeight   = 40
	settingsSliderWidth = 240
	// The stored reference records the platform slider's height under "What
	// the platform's slider draws offscreen".
	sliderHeight = 16
)

type rowLook struct {
	colors tokens.PlatformColors
	shaper *text.Shaper
	body   tokens.TextStyle
}

// The Settings group that holds the content needs no title. Each subscription
// has a slider of its own, so each window that the Settings item opens starts
// with the knob at the text size.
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

// The label beside the slider takes its weight from the fill that the frame
// holds. The Settings window gives its fill to each group's content; a host
// that gives none gets the window's fill here.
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
