package icons_test

import (
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/icons"
)

// Two goroutines draw one set, as two windows of one application do. Gio reads
// a replayed drawing without the set's lock, so the race detector reports a
// build that writes to memory that a replayed drawing uses.
func TestTwoWindowsDrawFromOneSet(t *testing.T) {
	s := icons.New("darwin")
	mark := s.Mark(icons.SidebarLeft)
	window := func(frames int, size func(frame int) int) {
		var r input.Router
		var ops op.Ops
		for i := range frames {
			ops.Reset()
			gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
			mark(gtx, size(i), black)
			r.Frame(&ops)
		}
	}
	window(1, func(int) int { return 16 })

	done := make(chan struct{})
	go func() {
		defer close(done)
		window(400, func(int) int { return 16 })
	}()
	window(200, func(i int) int { return 17 + i })
	<-done
}
