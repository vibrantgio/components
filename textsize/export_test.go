package textsize

import (
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// Only the goroutine that calls Update calls it.
func (s *State) Current() Value { return s.value }

// Only the goroutine that calls Update calls it.
func (s *State) Held() tokens.TextSize { return s.value.size }

func SetsTo(m mvu.Message) (tokens.TextSize, bool) {
	msg, ok := m.(Message)
	if !ok || msg.action != setTextSize {
		return 0, false
	}
	return msg.size, true
}

// Each slider appends its Messages to msgs until restore is called. A test's
// own op.Ops has no mvu collector, so the test reads the Messages here and
// gives them to Update, as the application's update does.
func CollectSliderMessages() (msgs *[]Message, restore func()) {
	msgs = new([]Message)
	old := addMessage
	addMessage = func(_ layout.Context, msg Message) { *msgs = append(*msgs, msg) }
	return msgs, func() { addMessage = old }
}

func KeyMessages(gtx layout.Context) []Message { return keyMessages(gtx) }

// The place is in steps from the low end. Only the goroutine that lays sl out
// calls it.
func (sl *Slider) Knob() float32 { return sl.knob.Value }

// Only the goroutine that calls Update calls it.
func (s *State) LayoutRow(gtx layout.Context, sl *Slider, sh *text.Shaper, p tokens.PlatformColors) layout.Dimensions {
	return layoutRow(gtx, sl, rowLook{colors: p, shaper: sh, body: tokens.DefaultTypography.Body}, s.value)
}
