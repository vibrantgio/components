// The text size page: one content list at the smallest, the platform's and
// the largest text size, side by side.

package main

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/list"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The page's own measurements. The circle's size, its inset and its ring
// are Reminders' completion circle, measured in "What a control inside a
// row measures" in organisation/reference/macos/controls.md. The circle,
// its ring and the gap after it follow the text size through
// list.State.BesideText. The circle's inset keeps its measured size.
const (
	textSizePageInset unit.Dp = 24  // the margin around the three lists
	textSizeListW     unit.Dp = 260 // the width of one list
	textSizeListGap   unit.Dp = 24  // the space between two lists
	textSizeTitleGap  unit.Dp = 8   // the space between a list's title and the list
	circleInset       unit.Dp = 15  // the space before the completion circle
	circleSize        unit.Dp = 18  // the completion circle's diameter
	circleRing        unit.Dp = 1   // the completion circle's ring width
	circleTextGap     unit.Dp = 10  // the space between the circle and the text, at the platform's text size
	// contentListRows is the number of rows a list holds. The list's height
	// holds them at the largest text size.
	contentListRows = 8
	// contentListSelected is the row the lists show selected.
	contentListSelected = 1
)

// contentListItems are the rows' text.
var contentListItems = [contentListRows]string{
	"Write the release notes",
	"Answer the support mail",
	"Book the train",
	"Review the pull request",
	"Order new toner",
	"Plan the team lunch",
	"Call the dentist",
	"Water the plants",
}

// textSizeShown are the text sizes the page shows, in the order it lays
// them out.
var textSizeShown = [3]tokens.TextSize{tokens.TextSizeSmallest, 0, tokens.TextSizeLargest}

// newTextSizeLists returns a list state for each text size the page shows.
func newTextSizeLists() [len(textSizeShown)]*list.State {
	var sts [len(textSizeShown)]*list.State
	for i := range sts {
		sts[i] = list.NewState()
	}
	return sts
}

// contentListHeight is the height of a list: its rows at the largest text
// size.
func contentListHeight(gtx layout.Context) int {
	s := list.NewState()
	s.SetContentRows(tokens.Comfortable, tokens.TextSizeLargest)
	return contentListRows * s.ContentRowHeight(gtx.Metric)
}

// pageTextSize lays out the page in the current scheme.
func (g *gallery) pageTextSize(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(g.pageBanner(c, "Text size",
			"One content list at three text sizes. In each list all rows have the same height, and that height grows with the text.")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return complayout.Inset(float32(textSizePageInset)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				cs := make([]layout.FlexChild, 0, 2*len(textSizeShown))
				for i, size := range textSizeShown {
					if i > 0 {
						cs = append(cs, layout.Rigid(complayout.HSpacer(float32(textSizeListGap))))
					}
					cs = append(cs, layout.Rigid(g.titledContentList(c, i, size)))
				}
				return layout.Flex{}.Layout(gtx, cs...)
			})
		}),
	)
}

// titledContentList lays out the content list at size under a title that
// names the text size.
func (g *gallery) titledContentList(c tokens.PlatformColors, i int, size tokens.TextSize) layout.Widget {
	title := fmt.Sprintf("%g pt", size.Points())
	if size.IsPlatform() {
		title += " (the platform's text size)"
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return g.label(gtx, title, vgcolor.Flatten(c.SecondaryLabel, c.WindowBackground), roles.SystemFont)
			}),
			layout.Rigid(complayout.VSpacer(float32(textSizeTitleGap))),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(textSizeListW), contentListHeight(gtx)))
				return g.contentList(gtx, c, g.textSizeLists[i], size)
			}),
		)
	}
}

// contentList lays out the page's content list in st at the text size size,
// across the constraints' maximum, on the window's plane. Row
// contentListSelected is selected. Each row holds the completion circle and
// one line of text in the Body role at the text size.
func (g *gallery) contentList(gtx layout.Context, c tokens.PlatformColors, st *list.State, size tokens.TextSize) layout.Dimensions {
	plane := c.WindowBackground
	paint.FillShape(gtx.Ops, plane, clip.Rect{Max: gtx.Constraints.Max}.Op())
	gtx = typeset.WithFill(gtx, plane)
	st.SetContentRows(tokens.Comfortable, size)
	st.Select(contentListSelected)
	body := roles.Body.AtTextSize(size)
	selection := vgcolor.Flatten(c.ContentListSelection, plane)
	return list.LayoutSelectable(gtx, st, contentListItems[:], func(gtx layout.Context, s string, selected bool) layout.Dimensions {
		box := image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Min.Y)
		fill := plane
		if selected {
			fill = selection
			paint.FillShape(gtx.Ops, fill, clip.Rect{Max: box}.Op())
		}
		gtx = typeset.WithFill(gtx, fill)
		beside := st.BesideText(gtx)
		circleRow(gtx, beside, vgcolor.Flatten(c.TertiaryLabel, fill), fill, box.Y)
		textX := gtx.Dp(circleInset) + beside.Dp(circleSize+circleTextGap)
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max.X = max(box.X-textX, 0)
		m := op.Record(gtx.Ops)
		dims := g.label(gtx, s, vgcolor.Flatten(c.Label, fill), body)
		call := m.Stop()
		off := op.Offset(image.Pt(textX, (box.Y-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: box}
	})
}

// circleRow draws the completion circle centred on a row h pixels tall: a
// disc in col with a disc of the row's fill inside it, one ring narrower. The
// circle's inset is in gtx, the row's context. Its size and its ring are in
// beside, the context at the list's text size.
func circleRow(gtx, beside layout.Context, col, fill color.NRGBA, h int) {
	d := beside.Dp(circleSize)
	ring := max(beside.Dp(circleRing), 1)
	at := image.Pt(gtx.Dp(circleInset), (h-d)/2)
	outer := image.Rectangle{Min: at, Max: at.Add(image.Pt(d, d))}
	paint.FillShape(gtx.Ops, col, clip.Ellipse(outer).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, fill, clip.Ellipse(outer.Inset(ring)).Op(gtx.Ops))
}
