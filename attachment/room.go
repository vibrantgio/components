package attachment

import (
	"image"

	"gioui.org/layout"

	"github.com/vibrantgio/mvu/desktop"
)

// Wide and tall enough that a surface is never shortened by it and never
// kept off a side.
const unboundedRoom = 1 << 20

// r is in gtx's own coordinates. A window sets it to its content area
// before it lays out what it holds.
//
// The available room is a value of the context that
// [github.com/vibrantgio/mvu/desktop] defines, so the inset that package
// pushes moves it too. It is passed on the context because Gio offers no
// readback of the transform an ancestor pushed.
func WithAvailableRoom(gtx layout.Context, r image.Rectangle) layout.Context {
	return desktop.WithAvailableRoom(gtx, r)
}

// The signature is the one a floating surface's AvailableRoom takes, so
// a caller passes the function itself. Where no window set the room, the
// result is unbounded.
func AvailableRoom(gtx layout.Context) image.Rectangle {
	if r, ok := desktop.AvailableRoom(gtx); ok {
		return r
	}
	return image.Rect(-unboundedRoom, -unboundedRoom, unboundedRoom, unboundedRoom)
}

// A layout that places its children only after measuring them asks it,
// with [HasSurfaces], to know whether a floating surface in a child has
// anything to be placed in beyond the child's own box.
func HasAvailableRoom(gtx layout.Context) bool {
	_, ok := desktop.AvailableRoom(gtx)
	return ok
}

// A layout calls it with the offset it pushes before it lays the child
// out. What gtx does not have set is not set on the result either.
func AvailableRoomAt(gtx layout.Context, off image.Point) layout.Context {
	if off == (image.Point{}) {
		return gtx
	}
	return desktop.AvailableRoomAt(surfacesAt(gtx, off), off)
}

// The caller has pushed the transform the child was placed at, or calls
// it from inside the child. A nil s places nothing.
func PlaceSurfacesAt(gtx layout.Context, s *Surfaces, off image.Point) {
	cgtx := AvailableRoomAt(gtx, off)
	PlaceSurfaces(cgtx, s, AvailableRoom(cgtx))
}
