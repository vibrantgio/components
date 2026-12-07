package textsize

import (
	"sync"

	"gioui.org/layout"
	"gioui.org/text"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// CountFrames replaces the new frame of a window with a count, until the
// returned func is called.
func CountFrames() (frames map[*mvu.Window]int, restore func()) {
	frames = make(map[*mvu.Window]int)
	old := invalidate
	invalidate = func(w *mvu.Window) { frames[w]++ }
	return frames, func() { invalidate = old }
}

// FakeSettings replaces the Settings window's drawing with a run that
// draws nothing and waits until closeWindow is called for its window. opened
// gets each window whose run starts. No native window opens.
func FakeSettings() (opened chan *mvu.Window, closeWindow func(*mvu.Window), restore func()) {
	opened = make(chan *mvu.Window, 4)
	var mu sync.Mutex
	closes := make(map[*mvu.Window]chan struct{})
	old := renderSettings
	renderSettings = func(w *mvu.Window, _ rx.Observable[layout.Widget]) error {
		c := make(chan struct{})
		mu.Lock()
		closes[w] = c
		mu.Unlock()
		opened <- w
		<-c
		return nil
	}
	closeWindow = func(w *mvu.Window) {
		mu.Lock()
		c := closes[w]
		mu.Unlock()
		if c != nil {
			close(c)
		}
	}
	return opened, closeWindow, func() { renderSettings = old }
}

// KeyMessages reads the frame's presses of the three keys and returns the
// Message of each, as Frame adds them to the frame.
func KeyMessages(gtx layout.Context) []Message { return keyMessages(gtx) }

// SettingsWindow returns the open Settings window, or nil.
func (s *State) SettingsWindow() *mvu.Window { return s.settingsWindow().one.Window() }

// LayoutSettings draws the Settings window's content with sh in the colour
// set p.
func (s *State) LayoutSettings(gtx layout.Context, sh *text.Shaper, p tokens.PlatformColors) layout.Dimensions {
	return layoutSettings(gtx, sh, s.settingsWindow().slider, p)
}
