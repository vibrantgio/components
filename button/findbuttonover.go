package button

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// MEASURED, voicememos-collection-search-light.png, a 1x capture: the find
// button's bottom is y=1277 and the waveform's track starts at y=1312, 35 clear
// rows below it.
const findButtonFootDp unit.Dp = 35

// MEASURED, voicememos-collection-search-light.png: the find button's top is
// y=1253. The shadow above it stops in a flat line across its whole width:
// y=1243 is 1-2/255 darker than #ffffff, and y=1242 is #ffffff at every column.
// The region's foot is y=1243, 10 rows above the find button.
const findButtonBandTopDp unit.Dp = 10

// A fixed band keeps this room above its track for the find button.
const FindButtonRoomDp = findButtonBandTopDp + findButtonHeightDp + findButtonFootDp

// band, if non-nil, is the fixed band the column keeps at its foot: it takes
// its own height at the bottom, and content takes the rest. The caller passes
// find while the search field on chrome holds a query that filters the
// collection, and nil when the field is empty. A band keeps [FindButtonRoomDp]
// above its track.
//
// MEASURED, voicememos-collection-search-light.png: the find button's box runs
// x 1013-1097 in a content column that runs x 377-1732. 636 columns lead it and
// 635 trail it, so its centre line stands 0.5 pt trailing of the column's.
//
// Give it the content column's own share of the window, so that a sidebar
// beside the column keeps the find button off it.
func FindButtonOver(content, band, find layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		foot := size.Y
		var bandCall op.CallOp
		if band != nil {
			bgtx := gtx
			bgtx.Constraints.Min = image.Pt(size.X, 0)
			m := op.Record(gtx.Ops)
			d := band(bgtx)
			bandCall = m.Stop()
			foot = max(size.Y-d.Size.Y, 0)
		}

		cgtx := gtx
		cgtx.Constraints = layout.Exact(image.Pt(size.X, foot))
		content(cgtx)

		if band != nil {
			off := op.Offset(image.Pt(0, foot)).Push(gtx.Ops)
			bandCall.Add(gtx.Ops)
			off.Pop()
		}

		if find == nil {
			return layout.Dimensions{Size: size}
		}
		fgtx := gtx
		fgtx.Constraints.Min = image.Point{}
		m := op.Record(gtx.Ops)
		d := find(fgtx)
		call := m.Stop()
		x := (size.X - d.Size.X + 1) / 2
		y := max(foot-gtx.Dp(findButtonFootDp)-d.Size.Y, 0)
		if band != nil {
			y = foot + gtx.Dp(findButtonBandTopDp)
		}
		off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: size}
	}
}
