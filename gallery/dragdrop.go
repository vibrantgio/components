package main

import (
	"image"
	"slices"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/dragdrop"
	complayout "github.com/vibrantgio/components/layout"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// These measurements belong to the page, not to a component.
const (
	dragPageInset unit.Dp = 24 // the margin around the two lists
	dragListW     unit.Dp = 280
	dragListGap   unit.Dp = 24
	dragTitleGap  unit.Dp = 8  // the space between a list's title and its box
	dragBoxPad    unit.Dp = 4  // the space inside a box above the first row
	dragRowInsetX unit.Dp = 10 // the space before a row's text
	// A box is one row taller than the items of both lists, so the place after
	// the last item always has a row of its own.
	dragBoxRows = 9
)

var dragRowH = unit.Dp(tokens.Comfortable.ContentListRowHeight)

var dragTitles = [2]string{"Inbox", "Today"}

type dragDemo struct {
	st    dragdrop.State
	lists [2][]string
}

func newDragDemo() *dragDemo {
	return &dragDemo{lists: [2][]string{
		{
			"Write the release notes",
			"Answer the support mail",
			"Book the train",
			"Review the pull request",
			"Order new toner",
			"Plan the team lunch",
		},
		{
			"Call the dentist",
			"Water the plants",
		},
	}}
}

func (d *dragDemo) apply(m dragdrop.Move) {
	from := d.lists[m.From.Sequence]
	row := from[m.From.Index]
	d.lists[m.From.Sequence] = slices.Delete(from, m.From.Index, m.From.Index+1)
	to := d.lists[m.To.Sequence]
	d.lists[m.To.Sequence] = slices.Insert(to, m.Index(), row)
}

func (g *gallery) pageDragDrop(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(g.pageBanner(c, "Drag and drop",
			"Drag a row to another place in its list or into the other list. Escape keeps it where it was.")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return complayout.Inset(float32(dragPageInset)).Layout(gtx, g.dragLists(c))
		}),
	)
}

func (g *gallery) dragLists(c tokens.PlatformColors) layout.Widget {
	d := g.drag
	style := dragdrop.FromTokens(c)
	return func(gtx layout.Context) layout.Dimensions {
		listW := gtx.Dp(dragListW)
		titleH := g.dragTitleHeight(gtx, c)
		boxH := 2*gtx.Dp(dragBoxPad) + dragBoxRows*gtx.Dp(dragRowH)
		size := image.Pt(2*listW+gtx.Dp(dragListGap), titleH+gtx.Dp(dragTitleGap)+boxH)
		// The drag area takes the maximum constraints as its own size.
		gtx.Constraints = layout.Exact(size)
		dims := d.st.Layout(gtx, style, g.dragImage(c), func(gtx layout.Context) layout.Dimensions {
			for seq := range d.lists {
				x := seq * (listW + gtx.Dp(dragListGap))
				off := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
				g.dragList(gtx, c, seq, listW, titleH, boxH)
				off.Pop()
			}
			return layout.Dimensions{Size: size}
		})
		if moves := d.st.Update(); len(moves) > 0 {
			for _, m := range moves {
				d.apply(m)
			}
			// This frame drew the rows before the move.
			gtx.Execute(op.InvalidateCmd{})
		}
		return dims
	}
}

func (g *gallery) dragTitleHeight(gtx layout.Context, c tokens.PlatformColors) int {
	m := op.Record(gtx.Ops)
	h := g.label(gtx, dragTitles[0], vgcolor.Flatten(c.Label, c.WindowBackground), bold(roles.Body)).Size.Y
	m.Stop()
	return h
}

func (g *gallery) dragList(gtx layout.Context, c tokens.PlatformColors, seq, w, titleH, boxH int) {
	d := g.drag
	g.label(gtx, dragTitles[seq], vgcolor.Flatten(c.Label, c.WindowBackground), bold(roles.Body))

	top := titleH + gtx.Dp(dragTitleGap)
	box := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
	defer box.Pop()
	fill := c.ControlBackground
	paint.FillShape(gtx.Ops, fill, clip.Rect{Max: image.Pt(w, boxH)}.Op())
	border := vgcolor.Flatten(c.Separator, fill)
	lw := max(gtx.Dp(1), 1)
	for _, r := range []image.Rectangle{
		image.Rect(0, 0, w, lw),
		image.Rect(0, boxH-lw, w, boxH),
		image.Rect(0, 0, lw, boxH),
		image.Rect(w-lw, 0, w, boxH),
	} {
		paint.FillShape(gtx.Ops, border, clip.Rect(r).Op())
	}
	gtx = typeset.WithFill(gtx, fill)

	// The rows and the line stand inside the border.
	rowW := w - 2*lw
	rowH := gtx.Dp(dragRowH)
	y := gtx.Dp(dragBoxPad)
	for i, row := range d.lists[seq] {
		off := op.Offset(image.Pt(lw, y)).Push(gtx.Ops)
		ig := gtx
		ig.Constraints = layout.Exact(image.Pt(rowW, rowH))
		d.st.Item(ig, dragdrop.Place{Sequence: seq, Index: i}, 0, func(gtx layout.Context) layout.Dimensions {
			return g.dragRow(gtx, c, row)
		})
		off.Pop()
		y += rowH
	}
	off := op.Offset(image.Pt(lw, y)).Push(gtx.Ops)
	eg := gtx
	eg.Constraints = layout.Exact(image.Pt(rowW, boxH-gtx.Dp(dragBoxPad)-y))
	d.st.End(eg, seq, len(d.lists[seq]), 0)
	off.Pop()
}

func (g *gallery) dragRow(gtx layout.Context, c tokens.PlatformColors, s string) layout.Dimensions {
	size := gtx.Constraints.Min
	// The label measures its own line box, so that the text is centred.
	gtx.Constraints.Min = image.Point{}
	m := op.Record(gtx.Ops)
	dims := g.label(gtx, s, vgcolor.Flatten(c.Label, c.ControlBackground), roles.Body)
	call := m.Stop()
	off := op.Offset(image.Pt(gtx.Dp(dragRowInsetX), (size.Y-dims.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	return layout.Dimensions{Size: size}
}

// The image has no fill of its own, as the platform draws the image of a
// dragged list row.
func (g *gallery) dragImage(c tokens.PlatformColors) dragdrop.Image {
	return func(gtx layout.Context, from dragdrop.Place) layout.Dimensions {
		return g.dragRow(gtx, c, g.drag.lists[from.Sequence][from.Index])
	}
}
