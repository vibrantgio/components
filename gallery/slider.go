// The slider page: a slider without steps, a slider with steps and the text
// size slider with its symbols, enabled and disabled, with the knob at the
// high end and in the middle.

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

// The page's own measurements.
const (
	sliderPageInset unit.Dp = 24  // the margin around the grid
	sliderTitleW    unit.Dp = 120 // the width of the column of row titles
	sliderW         unit.Dp = 160 // the width of one slider
	sliderColGap    unit.Dp = 24  // the space between two columns
	sliderRowGap    unit.Dp = 20  // the space between two rows
	sliderHeadGap   unit.Dp = 12  // the space between the column titles and the first row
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

// sliderRowTitles and sliderColTitles name the rows and the columns.
var (
	sliderRowTitles = [sliderRows]string{"Without steps", "With 7 steps", "Text size"}
	sliderColTitles = [sliderCols]string{"At the end", "In the middle", "Disabled, at the end", "Disabled, in the middle"}
)

// sliderDemo holds the page's sliders: a state for each slider, and the
// text size slider's knob for each column of the text size row.
type sliderDemo struct {
	knobs [sliderRowTextSize][sliderCols]slider.State
	// text is the text size slider's knob in each column. The page draws
	// the text size slider's style with a knob of its own: no update takes
	// the Messages of a textsize.Slider here.
	text [sliderCols]slider.State
}

// sliderAtEnd reports whether column col shows the knob at the high end.
func sliderAtEnd(col int) bool { return col == sliderColEnd || col == sliderColDisabledEnd }

// newSliderDemo returns the page's sliders with the knobs where the columns
// say: at the high end, or in the middle. The middle of the text size slider
// is the platform's text size.
func newSliderDemo() *sliderDemo {
	d := &sliderDemo{}
	for col := range sliderCols {
		d.knobs[sliderRowFree][col].Value = 0.5
		d.knobs[sliderRowStepped][col].Value = 3
		d.text[col].Value = float32(tokens.TextSize(0).Position())
		if sliderAtEnd(col) {
			d.knobs[sliderRowFree][col].Value = 1
			d.knobs[sliderRowStepped][col].Value = 6
			d.text[col].Value = float32(tokens.TextSizeLargest.Position())
		}
	}
	return d
}

// pageSlider lays out the page in the current scheme.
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

// sliderGrid lays out the page's grid with its margin in the scheme c: the
// column titles, then a row of four sliders under a title for each kind.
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

// slider lays out the slider of row r and column col in the scheme c.
func (g *gallery) slider(gtx layout.Context, c tokens.PlatformColors, r, col int) layout.Dimensions {
	disabled := col == sliderColDisabledEnd || col == sliderColDisabledMiddle
	switch r {
	case sliderRowTextSize:
		return textsize.SliderStyle{
			Platform: c,
			Disabled: disabled,
			Shaper:   g.shaper,
			Body:     roles.Body,
		}.Style().Layout(gtx, &g.sliders.text[col])
	case sliderRowStepped:
		return slider.Style{Min: 0, Max: 6, Steps: 7, Disabled: disabled, Platform: c}.Layout(gtx, &g.sliders.knobs[r][col])
	}
	return slider.Style{Min: 0, Max: 1, Disabled: disabled, Platform: c}.Layout(gtx, &g.sliders.knobs[r][col])
}
