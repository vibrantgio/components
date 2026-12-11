package textsize

import (
	"sync"

	"gioui.org/layout"
	"gioui.org/text"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// Current returns the Value that s holds, as the stream gave it last. Only
// the goroutine that calls Update calls it.
func (s *State) Current() Value { return s.value }

// Held returns the text size that s holds. Only the goroutine that calls
// Update calls it.
func (s *State) Held() tokens.TextSize { return s.value.size }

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

// SetsTo reports the text size that m sets, and whether m sets one. A
// slider's Message and SetTo's Message for one text size set the same.
func SetsTo(m mvu.Message) (tokens.TextSize, bool) {
	msg, ok := m.(Message)
	if !ok || msg.action != setTextSize {
		return 0, false
	}
	return msg.size, true
}

// CollectSliderMessages makes each slider append its Messages to msgs, in
// place of the frame, until the returned func is called. A test's own
// op.Ops has no mvu collector, so the test reads the Messages here and
// gives them to Update, as the application's update does.
func CollectSliderMessages() (msgs *[]Message, restore func()) {
	msgs = new([]Message)
	old := addMessage
	addMessage = func(_ layout.Context, msg Message) { *msgs = append(*msgs, msg) }
	return msgs, func() { addMessage = old }
}

// Post gives msg to the stream of Messages, as the Settings window gives
// each Message of its frames.
func (s *State) Post(msg mvu.Message) { s.post(msg) }

// Queued returns the Messages that the stream of Messages holds, and
// leaves them there.
func (s *State) Queued() []mvu.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]mvu.Message(nil), s.queue...)
}

// Pending returns the first Message that the stream of Messages holds, if
// any, and takes it out.
func (s *State) Pending() (mvu.Message, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return nil, false
	}
	m := s.queue[0]
	s.queue = s.queue[1:]
	return m, true
}

// RenderSettingsThrough makes each Settings window draw wrap(layer) in
// place of its own layer, in its real window, until the returned func is
// called. The window, its frames and its Messages stay the platform's.
func RenderSettingsThrough(wrap func(layer rx.Observable[layout.Widget]) rx.Observable[layout.Widget]) (restore func()) {
	old := renderSettings
	renderSettings = func(w *mvu.Window, layer rx.Observable[layout.Widget]) error {
		return old(w, wrap(layer))
	}
	return func() { renderSettings = old }
}

// KeyMessages reads the frame's presses of the three keys and returns the
// Message of each, as Frame adds them to the frame.
func KeyMessages(gtx layout.Context) []Message { return keyMessages(gtx) }

// Knob returns the place of sl's knob, in steps from the low end. Only the
// goroutine that lays sl out calls it.
func (sl *Slider) Knob() float32 { return sl.knob.Value }

// StaticSettingsTheme draws the Settings window from the default theme in
// place of the platform's live theme, until the returned func is called.
func StaticSettingsTheme() (restore func()) {
	old := settingsTheme
	settingsTheme = func() rx.Observable[theme.Theme] { return rx.Of(theme.Default()) }
	return func() { settingsTheme = old }
}

// SettingsLayer returns the Settings window's layer, which the window
// renders.
func (s *State) SettingsLayer() rx.Observable[layout.Widget] {
	return s.settingsWindow().layer(s.values)
}

// SettingsTextSize returns the text size of the Value that the Settings
// window's last frame drew. Only the Settings window's goroutine calls it.
func (s *State) SettingsTextSize() tokens.TextSize { return s.settingsWindow().slider.last.size }

// SettingsKnob returns the place of the Settings window's knob, in steps
// from the low end. Only the Settings window's goroutine calls it.
func (s *State) SettingsKnob() float32 { return s.settingsWindow().slider.knob.Value }

// SettingsWindow returns the open Settings window, or nil.
func (s *State) SettingsWindow() *mvu.Window { return s.settingsWindow().one.Window() }

// LayoutSettings draws the Settings window's content with sh in the colour
// set p, at the text size that s holds. Only the goroutine that calls
// Update calls it.
func (s *State) LayoutSettings(gtx layout.Context, sh *text.Shaper, p tokens.PlatformColors) layout.Dimensions {
	return layoutSettings(gtx, sh, s.settingsWindow().slider, p, s.value)
}
