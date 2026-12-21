package main

import (
	"image"

	"gioui.org/layout"
	"gioui.org/unit"

	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/slider"
	"github.com/vibrantgio/components/textsize"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

const (
	sliderPageInset unit.Dp = 24  // the margin around the grid
	sliderTitleW    unit.Dp = 120 // the width of the column of row titles
	sliderW         unit.Dp = 160
	sliderColGap    unit.Dp = 24
	sliderRowGap    unit.Dp = 20
	sliderHeadGap   unit.Dp = 12 // the space between the column titles and the first row
)

// The rows of the grid, top to bottom.
const (
	sliderRowFree = iota
	sliderRowStepped
	sliderRowTextSize
	sliderRows
)

// The columns of the grid, left to right.
const (
	sliderColEnd = iota
	sliderColMiddle
	sliderColDisabledEnd
	sliderColDisabledMiddle
	sliderCols
)

var (
	sliderRowTitles = [sliderRows]string{"Without steps", "With 7 steps", "Text size"}
	sliderColTitles = [sliderCols]string{"At the end", "In the middle", "Disabled, at the end", "Disabled, in the middle"}
)

type sliderDemo struct {
	knobs [sliderRowTextSize][sliderCols]slider.State
	sizes [sliderCols]textsize.Value
	text  [sliderCols]*textsize.Slider
}

func sliderAtEnd(col int) bool { return col == sliderColEnd || col == sliderColDisabledEnd }

// The middle of the text size slider is the platform's text size.
func newSliderDemo() *sliderDemo {
	d := &sliderDemo{}
	for col := range sliderCols {
		d.knobs[sliderRowFree][col].Value = 0.5
		d.knobs[sliderRowStepped][col].Value = 3
		if sliderAtEnd(col) {
			d.knobs[sliderRowFree][col].Value = 1
			d.knobs[sliderRowStepped][col].Value = 6
			// The page has no update and no State, so a move of the knob
			// changes no text size.
			d.sizes[col] = textsize.ValueOf(tokens.TextSizeLargest)
		}
		d.text[col] = textsize.NewSlider()
	}
	return d
}

func (g *gallery) pageSlider(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(g.pageBanner(c, "Slider",
			"A slider without steps, a slider with steps and the text size slider with a small A and a large A at its ends.")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return g.sliderGrid(gtx, c)
		}),
	)
}

func (g *gallery) sliderGrid(gtx layout.Context, c tokens.PlatformColors) layout.Dimensions {
	gtx = typeset.WithFill(gtx, c.WindowBackground)
	secondary := vgcolor.Flatten(c.SecondaryLabel, c.WindowBackground)
	cell := func(w unit.Dp, fn layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(w)
			gtx.Constraints.Max.X = gtx.Dp(w)
			return fn(gtx)
		})
	}
	row := func(title string, cols func(col int) layout.Widget) layout.FlexChild {
		cs := []layout.FlexChild{cell(sliderTitleW, func(gtx layout.Context) layout.Dimensions {
			if title == "" {
				return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
			}
			return g.label(gtx, title, secondary, roles.SystemFont)
		})}
		for col := range sliderCols {
			cs = append(cs, layout.Rigid(complayout.HSpacer(float32(sliderColGap))), cell(sliderW, cols(col)))
		}
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cs...)
		})
	}
	rows := []layout.FlexChild{
		row("", func(col int) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return g.label(gtx, sliderColTitles[col], secondary, roles.SmallSystemFont)
			}
		}),
		layout.Rigid(complayout.VSpacer(float32(sliderHeadGap))),
	}
	for r := range sliderRows {
		if r > 0 {
			rows = append(rows, layout.Rigid(complayout.VSpacer(float32(sliderRowGap))))
		}
		rows = append(rows, row(sliderRowTitles[r], func(col int) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return g.slider(gtx, c, r, col)
			}
		}))
	}
	return complayout.Inset(float32(sliderPageInset)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
}

func (g *gallery) slider(gtx layout.Context, c tokens.PlatformColors, r, col int) layout.Dimensions {
	disabled := col == sliderColDisabledEnd || col == sliderColDisabledMiddle
	switch r {
	case sliderRowTextSize:
		return g.sliders.text[col].Layout(gtx, textsize.SliderStyle{
			Platform: c,
			Disabled: disabled,
			Shaper:   g.shaper,
			Body:     roles.Body,
		}, g.sliders.sizes[col])
	case sliderRowStepped:
		return slider.Style{Min: 0, Max: 6, Steps: 7, Disabled: disabled, Platform: c}.Layout(gtx, &g.sliders.knobs[r][col])
	}
	return slider.Style{Min: 0, Max: 1, Disabled: disabled, Platform: c}.Layout(gtx, &g.sliders.knobs[r][col])
}
