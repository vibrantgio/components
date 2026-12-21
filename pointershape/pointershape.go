package pointershape

import (
	"image"

	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// Gio's pointer.Cursor op carries no bounds: it records the shape on the clip
// area that encloses it, and the router takes the first shape among a hit
// area's ancestors, so an unbounded op gives its shape to every region inside
// the area around it. CursorDefault is the zero value of an area's cursor, so
// declaring it shields a region from nothing.
//
// area is in the caller's own coordinates. The shape holds for this frame
// alone, and an empty area declares nothing.
// Declare the shape after the region has registered its own input: the router
// scans a frame's areas newest first and, on meeting a region's input area,
// carries on from that area's parent, so a shape declared before the region's
// own event.Op is stepped over. A region whose content is replayed inside
// its input area, as widget.Clickable replays it, already declares after.
func Over(ops *op.Ops, area image.Rectangle, shape pointer.Cursor) {
	if area.Empty() {
		return
	}
	defer clip.Rect(area).Push(ops).Pop()
	shape.Add(ops)
}

func OverSize(ops *op.Ops, size image.Point, shape pointer.Cursor) {
	Over(ops, image.Rectangle{Max: size}, shape)
}
