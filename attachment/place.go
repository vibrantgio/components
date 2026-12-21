package attachment

import "image"

type Side int

const (
	Top Side = iota
	Bottom
	Left
	Right
)

func (s Side) Opposite() Side {
	switch s {
	case Top:
		return Bottom
	case Bottom:
		return Top
	case Left:
		return Right
	default:
		return Left
	}
}

func (s Side) Vertical() bool { return s == Top || s == Bottom }

func Beside(anchor image.Rectangle, size image.Point, side Side, gap int) image.Rectangle {
	midX := (anchor.Min.X + anchor.Max.X) / 2
	midY := (anchor.Min.Y + anchor.Max.Y) / 2
	var at image.Point
	switch side {
	case Top:
		at = image.Pt(midX-size.X/2, anchor.Min.Y-gap-size.Y)
	case Bottom:
		at = image.Pt(midX-size.X/2, anchor.Max.Y+gap)
	case Left:
		at = image.Pt(anchor.Min.X-gap-size.X, midY-size.Y/2)
	default:
		at = image.Pt(anchor.Max.X+gap, midY-size.Y/2)
	}
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

// anchor is in the coordinates room is in. The result is zero where the
// anchor stands at or past the room's edge on that side.
func SideRoom(anchor image.Rectangle, side Side, gap int, room image.Rectangle) int {
	var n int
	switch side {
	case Top:
		n = anchor.Min.Y - gap - room.Min.Y
	case Bottom:
		n = room.Max.Y - anchor.Max.Y - gap
	case Left:
		n = anchor.Min.X - gap - room.Min.X
	default:
		n = room.Max.X - anchor.Max.X - gap
	}
	return max(n, 0)
}

// anchor is in the coordinates room is in. Where neither side holds the
// surface whole, the caller has the surface scroll inside itself in the
// length the side it took has.
func TakeSide(anchor image.Rectangle, size image.Point, preferred Side, gap int, room image.Rectangle) Side {
	length := size.Y
	if !preferred.Vertical() {
		length = size.X
	}
	here := SideRoom(anchor, preferred, gap, room)
	if length <= here {
		return preferred
	}
	there := SideRoom(anchor, preferred.Opposite(), gap, room)
	if length <= there || there > here {
		return preferred.Opposite()
	}
	return preferred
}

// A span longer than the room is left where it is, since moving it
// against one edge only moves what is cut off to the other.
func Inward(lo, length, roomLo, roomHi int) int {
	if length > roomHi-roomLo {
		return lo
	}
	if lo+length > roomHi {
		lo = roomHi - length
	}
	return max(lo, roomLo)
}

// The axis side places r on is left alone: that is [TakeSide]'s.
func ShiftInward(r image.Rectangle, side Side, room image.Rectangle, inset int) image.Rectangle {
	if side.Vertical() {
		x := Inward(r.Min.X, r.Dx(), room.Min.X+inset, room.Max.X-inset)
		return r.Add(image.Pt(x-r.Min.X, 0))
	}
	y := Inward(r.Min.Y, r.Dy(), room.Min.Y+inset, room.Max.Y-inset)
	return r.Add(image.Pt(0, y-r.Min.Y))
}
