package scrollbar

import "gioui.org/layout"

// The returned values are in the range [0,1] with start <= end. If there is
// nothing to scroll (no elements or a zero-length position), it returns
// (0, 1).
//
// This is a port of material's unexported fromListPosition
// (gioui.org/widget/material/list.go).
func FromListPosition(lp layout.Position, elements int, majorAxisSize int) (start, end float32) {
	if elements == 0 || lp.Length == 0 {
		return 0, 1
	}

	lengthEstPx := float32(lp.Length)
	elementLenEstPx := lengthEstPx / float32(elements)

	listOffsetF := float32(lp.Offset)
	listOffsetL := float32(lp.OffsetLast)

	viewportStart := clamp1((float32(lp.First)*elementLenEstPx + listOffsetF) / lengthEstPx)
	viewportEnd := clamp1((float32(lp.First+lp.Count)*elementLenEstPx + listOffsetL) / lengthEstPx)
	viewportFraction := viewportEnd - viewportStart

	visiblePx := float32(majorAxisSize)
	visibleFraction := visiblePx / lengthEstPx

	err := visibleFraction - viewportFraction
	adjStart := viewportStart
	adjEnd := viewportEnd
	if viewportFraction < 1 {
		startShare := viewportStart / (1 - viewportFraction)
		endShare := (1 - viewportEnd) / (1 - viewportFraction)
		startErr := startShare * err
		endErr := endShare * err

		adjStart -= startErr
		adjEnd += endErr
	}
	return adjStart, adjEnd
}

func clamp1(v float32) float32 {
	if v >= 1 {
		return 1
	} else if v <= 0 {
		return 0
	}
	return v
}
