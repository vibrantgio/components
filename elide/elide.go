package elide

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

const Ellipsis = "…"

// An address is not prose: its ends carry the host and the leaf, which is
// what a reader is looking for, and the middle is the part that can go. So
// the platform elides an address in the middle.
//
// The width is measured in the role style names, at the weight
// [typeset.Text] shapes it in. Text at a width that holds nothing at all is
// returned unchanged: a caller given no room is better served by the start of
// the line than by an ellipsis alone. The odd character goes to the start,
// because the start of an address is what says which thing it is at all.
func Middle(gtx layout.Context, sh *text.Shaper, txt string, style tokens.TextStyle, width int) string {
	if txt == "" || width <= 0 {
		return txt
	}
	if typeset.LineWidth(gtx, sh, txt, style, font.Normal) <= width {
		return txt
	}
	r := []rune(txt)
	// Keep is monotone in the width it wants — a character added to either
	// end only widens the line — so the most that fits is found by halving
	// the range rather than by stepping down it.
	lo, hi := 0, len(r)-1
	best := ""
	for lo <= hi {
		mid := (lo + hi) / 2
		cut := keep(r, mid)
		if typeset.LineWidth(gtx, sh, cut, style, font.Normal) <= width {
			best, lo = cut, mid+1
		} else {
			hi = mid - 1
		}
	}
	if best == "" {
		// Not even the ellipsis fits. The line is drawn clipped either way,
		// and the start of it is the half that says something.
		return txt
	}
	return best
}

func keep(r []rune, n int) string {
	head := (n + 1) / 2
	tail := n - head
	return string(r[:head]) + Ellipsis + string(r[len(r)-tail:])
}
