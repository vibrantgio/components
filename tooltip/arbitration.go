package tooltip

// It is a plain value, with no mutex, no atomics and no observable, because
// every write and every read happens during layout, on the single goroutine
// Gio runs a frame on.
//
// One Arbiter per window is the only scope a lock-free value is safe at.
// Create one in the window's composition root and hand it to every tooltip in
// that window's tree. Two tooltips that both forget an Arbiter can be up
// together: a cosmetic fault anyone can see, which the package trades against
// a race nobody can.
//
// The incumbent stops painting on the first frame it is laid out after losing
// top: in the same frame when the claimant comes earlier in the layout.Widget
// tree, on the next frame when it does not, because one already laid out
// cannot un-paint.
type Arbiter struct {
	// Nil when no tooltip is visible. The state pointer is the identity: it is
	// unique per subscription for as long as anything can reference it.
	top *tooltipState
}

func NewArbiter() *Arbiter { return new(Arbiter) }

// Whichever tooltip held top is hidden by this very store, because a tooltip
// paints only while it holds top.
func (a *Arbiter) claim(st *tooltipState) { a.top = st }

// A tooltip that was already overtaken does not hold top and releasing is then
// a no-op, which is what keeps a departing straggler from hiding the tooltip
// that replaced it.
func (a *Arbiter) release(st *tooltipState) {
	if a.top == st {
		a.top = nil
	}
}

// A holder whose subscription has gone is swept out here, since every tooltip
// of the set calls isTop on every frame it lays out.
func (a *Arbiter) isTop(st *tooltipState) bool {
	if a.top != nil && a.top.dropped.Load() {
		a.top = nil
	}
	return a.top == st
}
