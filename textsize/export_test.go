package textsize

import (
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// Current returns the Value that s holds, as the stream gave it last. Only
// the goroutine that calls Update calls it.
func (s *State) Current() Value { return s.value }

// Held returns the text size that s holds. Only the goroutine that calls
// Update calls it.
func (s *State) Held() tokens.TextSize { return s.value.size }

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

// KeyMessages reads the frame's presses of the three keys and returns the
// Message of each, as Frame adds them to the frame.
func KeyMessages(gtx layout.Context) []Message { return keyMessages(gtx) }

// Knob returns the place of sl's knob, in steps from the low end. Only the
// goroutine that lays sl out calls it.
func (sl *Slider) Knob() float32 { return sl.knob.Value }

// LayoutRow draws the text size's row with sl and sh, in the colour set p
// and the default typography's Body role, at the Value that s holds. Only
// the goroutine that calls Update calls it.
func (s *State) LayoutRow(gtx layout.Context, sl *Slider, sh *text.Shaper, p tokens.PlatformColors) layout.Dimensions {
	return layoutRow(gtx, sl, rowLook{colors: p, shaper: sh, body: tokens.DefaultTypography.Body}, s.value)
}
