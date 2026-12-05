package textsize

import "github.com/vibrantgio/mvu"

// CountFrames replaces the new frame of a window with a count, until the
// returned func is called.
func CountFrames() (frames map[*mvu.Window]int, restore func()) {
	frames = make(map[*mvu.Window]int)
	old := invalidate
	invalidate = func(w *mvu.Window) { frames[w]++ }
	return frames, func() { invalidate = old }
}
