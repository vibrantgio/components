package list

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vibrantgio/components/attachment"
)

type placedRow struct {
	size     image.Point
	surfaces *attachment.Surfaces
}

// The list decides a row's offset only after it has measured the row, and it
// moves every row by the scroll. A row's tooltip that read the available room
// as it is would be placed against edges moved by the row's offset and the
// scroll. Where gtx has the available room or an [attachment.Surfaces] set,
// each row is therefore laid out with a Surfaces of its own, and the surfaces
// of every row in view are placed at the row's offset once the list has placed
// its rows. A row scrolled out of view has its anchor out of view, so its
// surfaces are not placed and are dismissed.
func (s *State) layoutRows(gtx layout.Context, n int, rowFn layout.ListElement) layout.Dimensions {
	if s.content.height > 0 {
		rowFn = contentRow(s.content.px(gtx.Metric), rowFn)
	}
	rowFn = s.heights.recorded(n, rowFn)
	if !attachment.HasSurfaces(gtx) && !attachment.HasAvailableRoom(gtx) {
		return s.l.Layout(gtx, n, rowFn)
	}
	rows := map[int]placedRow{}
	dims := s.l.Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
		gtx, rs := attachment.WithSurfaces(gtx)
		d := rowFn(gtx, i)
		rows[i] = placedRow{size: d.Size, surfaces: rs}
		return d
	})
	// The rows in view are placed one after the other from the first one in
	// view, which the scroll has moved up by the position's offset; the
	// list's rows are aligned to its leading edge.
	y := -s.l.Position.Offset
	for i := s.l.Position.First; i < s.l.Position.First+s.l.Position.Count; i++ {
		r, ok := rows[i]
		if !ok {
			break
		}
		off := image.Pt(0, y)
		st := op.Offset(off).Push(gtx.Ops)
		attachment.PlaceSurfacesAt(gtx, r.surfaces, off)
		st.Pop()
		y += r.size.Y + s.l.Gap
	}
	return dims
}
