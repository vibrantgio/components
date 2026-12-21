package attachment

import (
	"image"
	"maps"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vibrantgio/mvu/desktop"
)

const surfacesKey = "github.com/vibrantgio/components/attachment.Surfaces"

// A layout that places a child only after measuring it cannot pass the
// available room into the child: the child's offset is decided after the
// child is laid out, and Gio offers no readback of the transform it then
// pushes.
//
// A callback draws in the coordinates the surface's anchor was laid out in.
// The layout therefore calls PlaceSurfaces inside the transform it placed the
// child at, and a child that moves a floating surface by an offset of its own
// sets a Surfaces of its own for it: with [AvailableRoomAt] where the offset
// is known before the surface is laid out, and with WithSurfaces and
// [PlaceSurfacesAt] where it is not.
type Surfaces struct {
	draws []func(gtx layout.Context, room image.Rectangle)
}

// A layout calls it for each child it places only after measuring it,
// lays the child out with the returned context, and then calls
// [PlaceSurfacesAt] with the offset it placed the child at. The room is
// removed because it cannot be moved by an offset not yet decided.
func WithSurfaces(gtx layout.Context) (layout.Context, *Surfaces) {
	s := new(Surfaces)
	values := maps.Clone(gtx.Values)
	if values == nil {
		values = make(map[string]any, 1)
	}
	values[surfacesKey] = s
	gtx.Values = values
	return desktop.WithoutAvailableRoom(gtx), s
}

// room is the available room in the child's coordinates. The callbacks
// are called once: s is empty afterwards. A nil s draws nothing. A layout
// that placed the child at an offset calls [PlaceSurfacesAt] instead.
func PlaceSurfaces(gtx layout.Context, s *Surfaces, room image.Rectangle) {
	if s == nil {
		return
	}
	draws := s.draws
	s.draws = nil
	if outer := surfacesFrom(gtx); outer != nil && outer != s {
		outer.draws = append(outer.draws, draws...)
		return
	}
	for _, draw := range draws {
		draw(gtx, room)
	}
}

func surfacesAt(gtx layout.Context, off image.Point) layout.Context {
	outer := surfacesFrom(gtx)
	if outer == nil || off == (image.Point{}) {
		return gtx
	}
	values := maps.Clone(gtx.Values)
	inner := new(Surfaces)
	values[surfacesKey] = inner
	gtx.Values = values
	outer.draws = append(outer.draws, func(gtx layout.Context, room image.Rectangle) {
		st := op.Offset(off).Push(gtx.Ops)
		PlaceSurfaces(gtx, inner, room.Sub(off))
		st.Pop()
	})
	return gtx
}

// A layout that places its children only after measuring them and cannot
// read the available room itself asks it, and collects its children's
// surfaces only where a layout above it places them.
func HasSurfaces(gtx layout.Context) bool { return surfacesFrom(gtx) != nil }

// Nil where none is set.
func surfacesFrom(gtx layout.Context) *Surfaces {
	s, _ := gtx.Values[surfacesKey].(*Surfaces)
	return s
}

// A component that floats a surface calls it as it is laid out. Where it
// reports true, the layout that set the Surfaces draws the surface later
// and the component draws nothing now; where it reports false, the
// component draws the surface at once.
func Record(gtx layout.Context, draw func(gtx layout.Context, room image.Rectangle)) bool {
	s := surfacesFrom(gtx)
	if s == nil {
		return false
	}
	s.draws = append(s.draws, draw)
	return true
}
