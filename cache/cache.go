package cache

import "gioui.org/op"

// Allocate one FrameCache per region, inside an rx.Defer or other long-lived
// closure, so that the buffer survives across frames. It is not safe for concurrent use:
// call it on the Gio frame goroutine only.
//
// A component that changes every frame gains nothing from it: the cache check
// is pure overhead there. Measured on an Apple M1 (Experiment B, darwin/arm64):
// a call.Add replay of 200 nodes takes ~9 µs against ~211 µs for a re-record.
type FrameCache struct {
	ops   *op.Ops
	call  op.CallOp
	valid bool
}

func New() *FrameCache {
	return &FrameCache{ops: new(op.Ops)}
}

// draw must record exactly the drawing commands for this region into the
// op.Ops it receives. It must not retain that *op.Ops across calls.
//
// Compute dirty in screen-pixel space, not in model space: a sub-pixel move
// does not warrant a re-record.
func (c *FrameCache) Draw(dst *op.Ops, dirty bool, draw func(*op.Ops)) {
	if !dirty && c.valid {
		c.call.Add(dst)
		return
	}
	c.ops.Reset()
	macro := op.Record(c.ops)
	draw(c.ops)
	c.call = macro.Stop()
	c.valid = true
	c.call.Add(dst)
}

// Call it when the visual state changes outside the dirty path, for example
// on a theme change or after an explicit resize.
func (c *FrameCache) Invalidate() {
	c.valid = false
}
