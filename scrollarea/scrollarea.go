package scrollarea

import (
	"gioui.org/gesture"

	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

// Allocate a State once per scrollable region and reuse it on every frame. The
// zero State is ready to use: an area scrolled to its leading edge that has
// not been laid out yet.
type State struct {
	scroll gesture.Scroll
	// A scrollbar.State, which embeds gioui.org/widget.Scrollbar, is used
	// rather than widget.Scrollbar directly, so &sb can be passed to
	// scrollbar.Style.Layout while ScrollDistance remains reachable via
	// promotion.
	sb scrollbar.State

	// The offset is in pixels, always within [0, MaxOffset].
	offset int
	// The widths are the ones the most recent layout measured: the child
	// at its natural width, and the window onto it.
	content, viewport int
}

func NewState() *State { return &State{} }

// The offset is in pixels: zero at the leading edge and [State.MaxOffset] at
// the trailing one.
func (s *State) Offset() int { return s.offset }

// The clamp uses the geometry the last layout measured. Until a frame has
// measured the content there is no overflow to speak of, so every offset
// clamps to zero. A caller opening a region at a position lays it out once —
// off-screen, or on the frame before — and sets the offset then.
func (s *State) SetOffset(px int) { s.offset = clamp(px, 0, s.MaxOffset()) }

// px is positive toward the trailing edge and negative toward the leading one.
// A caller may ask for more than there is and get the end rather than a
// viewport of nothing.
func (s *State) ScrollBy(px int) { s.SetOffset(s.offset + px) }

// The child's natural width is in pixels as the most recent layout measured
// it, and zero before the first layout.
func (s *State) Content() int { return s.content }

// The width of the window the content is shown through is in pixels as the
// most recent layout measured it, and zero before the first layout.
func (s *State) Viewport() int { return s.viewport }

func (s *State) MaxOffset() int { return max(s.content-s.viewport, 0) }

func (s *State) Overflows() bool { return s.MaxOffset() > 0 }

// start and end are in [0,1] with start <= end, the form components/scrollbar
// takes. Content that fits reports the whole range (0, 1), which is how a
// scrollbar is told to draw nothing.
func (s *State) Fractions() (start, end float32) {
	if s.content <= 0 || s.viewport >= s.content {
		return 0, 1
	}
	total := float32(s.content)
	return float32(s.offset) / total, float32(s.offset+s.viewport) / total
}

type Style struct{}

func FromTokens(p tokens.PlatformColors) Style {
	return Style{}
}

// hi below lo yields lo, which is what an empty range means here: nowhere to
// scroll to.
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return max(hi, lo)
	}
	return v
}
