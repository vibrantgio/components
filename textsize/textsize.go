package textsize

import (
	"encoding/json"
	"errors"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sync/atomic"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/slider"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/mvu/desktop"
	"github.com/vibrantgio/mvu/stream"
	"github.com/vibrantgio/theme/tokens"
)

const Menu = "View"

// The items are in the order of Safari's View menu and of [State.MenuItems].
const (
	ActualSize = iota
	MakeTextBigger
	MakeTextSmaller
	itemCount
)

// The titles are RECORDED from Safari's View menu file, in the stored
// reference under "What the platform's menu files hold".
var titles = [itemCount]string{
	ActualSize:      "Actual Size",
	MakeTextBigger:  "Make Text Bigger",
	MakeTextSmaller: "Make Text Smaller",
}

// The application makes it, keeps it and binds it before its loop starts.
// After that, only [State.Update] reads or writes the text size, on the
// goroutine of the application's update function. A window gets the text size
// from [State.Values], never from the State.
type State struct {
	value  Value
	send   rx.Observer[Value]
	values rx.Observable[Value]
	bar    *desktop.MenuBar
	first  int
	path   string
}

// The zero Value is the platform's text size. Two Values with the same text
// size can differ in the record of the change that made them, so a comparison
// of text sizes compares [Value.TextSize], not the Values.
type Value struct {
	size tokens.TextSize
	// change counts the State's changes of the text size up to this Value.
	// from and seq name the slider's Message that made the change: the
	// slider's id and the number of Messages that the slider made up to it. A
	// change that no slider made has neither.
	change uint64
	from   uint64
	seq    uint64
}

func (v Value) TextSize() tokens.TextSize { return v.size }

// It is for a slider that no State changes. A Value of ValueOf has no change
// behind it, so after a move of the knob the slider keeps the knob where the
// user put it at each Value of ValueOf.
func ValueOf(size tokens.TextSize) Value { return Value{size: size.Clamp()} }

func New() *State {
	s := &State{}
	s.send, s.values = stream.Value(s.value)
	return s
}

// A subscriber gets the current Value first, and then each Value that
// [State.Update] makes when the text size changes. A subscriber that falls
// behind gets the newest Value, not each Value.
func (s *State) Values() rx.Observable[Value] { return s.values }

// The State is the file's only writer.
const fileName = "textsize.json"

type stored struct {
	TextSize tokens.TextSize `json:"textSize"`
}

// appName is the same name that [mvu.RememberFrame] takes. The application
// calls Keep once, at launch, before its loop starts and before the window
// draws: Keep asks no window to draw again. With no file, or an unreadable or
// damaged one, s keeps its text size and the next change writes the file. Keep
// reports an error only when appName is empty or the platform has no config
// directory.
func (s *State) Keep(appName string) error {
	if appName == "" {
		return errors.New("textsize: Keep needs an application name")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	s.KeepIn(filepath.Join(dir, appName, fileName))
	return nil
}

// KeepIn is [State.Keep] with the file at path. A test gives it a path in a
// temporary directory. KeepIn gives the kept text size to the stream of
// [State.Values] before any window subscribes, so it asks no window to draw
// again: the window's first frame draws the kept text size.
func (s *State) KeepIn(path string) {
	kept, ok := load(path)
	s.path = path
	if ok {
		s.value.size = kept.Clamp()
		s.send.Next(s.value)
		s.show()
	}
}

func load(path string) (tokens.TextSize, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	var v stored
	if err := json.Unmarshal(data, &v); err != nil {
		return 0, false
	}
	return v.TextSize, true
}

// A failed write is dropped: the next change writes the file again.
func save(path string, size tokens.TextSize) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(stored{TextSize: size}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}

// The application calls MenuItems before its loop starts.
func (s *State) MenuItems() []desktop.MenuItem {
	off := disabled(s.value.size)
	return []desktop.MenuItem{
		ActualSize:      {Menu: Menu, Title: titles[ActualSize], Key: "0", Disabled: off[ActualSize], Msg: Message{action: actualSize}},
		MakeTextBigger:  {Menu: Menu, Title: titles[MakeTextBigger], Key: "+", Disabled: off[MakeTextBigger], Msg: Message{action: makeTextBigger}},
		MakeTextSmaller: {Menu: Menu, Title: titles[MakeTextSmaller], Key: "-", Disabled: off[MakeTextSmaller], Msg: Message{action: makeTextSmaller}},
	}
}

// The zero Message does nothing.
type Message struct {
	action action
	size   tokens.TextSize
	// from is the id of the slider that made the Message, and seq is the
	// number of Messages that the slider made up to this one. SetTo's
	// Message has neither.
	from uint64
	seq  uint64
}

// An application gives it to [State.Update] from its update function.
func SetTo(size tokens.TextSize) Message {
	return Message{action: setTextSize, size: size}
}

type action int

const (
	_ action = iota
	actualSize
	makeTextBigger
	makeTextSmaller
	setTextSize
)

// A Message that changes nothing gives no Value. Update never blocks. The
// application calls it from its update function, never from a platform
// callback. Before its loop starts, the application may give it SetTo's
// Message to set the first text size.
func (s *State) Update(msg Message) {
	switch msg.action {
	case actualSize:
		s.choose(func(tokens.TextSize) tokens.TextSize { return 0 }, Message{})
	case makeTextBigger:
		s.choose(tokens.TextSize.Bigger, Message{})
	case makeTextSmaller:
		s.choose(tokens.TextSize.Smaller, Message{})
	case setTextSize:
		s.choose(func(tokens.TextSize) tokens.TextSize { return msg.size.Clamp() }, msg)
	}
}

// bar holds the items of [State.MenuItems] from declaration index first, in
// order. The application calls Bind once, before its loop starts.
func (s *State) Bind(bar *desktop.MenuBar, first int) {
	s.bar, s.first = bar, first
	s.show()
}

// The application calls it once each frame, in the layout of the content. The
// text size changes after the frame that reads the key, and that frame draws
// the Value from before it. Frame needs the gtx of the window's frame. A
// Message added to a private op.Ops never arrives. On macOS a key reaches the
// window only when its item is disabled, and there its Message changes
// nothing.
func Frame(gtx layout.Context) {
	for _, msg := range keyMessages(gtx) {
		mvu.MessageOp{Message: msg}.Add(gtx.Ops)
	}
}

func keyMessages(gtx layout.Context) []Message {
	var msgs []Message
	for {
		e, ok := gtx.Event(keyFilters...)
		if !ok {
			return msgs
		}
		ke, ok := e.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		switch ke.Name {
		case "0":
			msgs = append(msgs, Message{action: actualSize})
		case "=", "+":
			msgs = append(msgs, Message{action: makeTextBigger})
		case "-":
			msgs = append(msgs, Message{action: makeTextSmaller})
		}
	}
}

// Gio names the key "=" on macOS and X11, and "+" on Windows and for Shift-=
// on macOS, so "Make Text Bigger" takes both names, with Shift or without it.
//
// The keys have no Option: the platform's menu files give Cmd-+ and Cmd-- to
// the one action that makes what a window shows bigger or smaller. Safari
// alone adds Option, because it has two such actions. The keys are RECORDED
// from the menu files of Preview, Mail and others, in the stored reference
// under "What the platform's menu files hold". Cmd-= without Shift makes the
// text bigger too; the platform's reading of that key is UNMEASURED.
var keyFilters = []event.Filter{
	key.Filter{Name: "=", Required: key.ModShortcut, Optional: key.ModShift},
	key.Filter{Name: "+", Required: key.ModShortcut, Optional: key.ModShift},
	key.Filter{Name: "-", Required: key.ModShortcut},
	key.Filter{Name: "0", Required: key.ModShortcut},
}

// msg names the slider that made the change, if a slider made it. Only
// [State.Update] calls choose.
func (s *State) choose(next func(tokens.TextSize) tokens.TextSize, msg Message) {
	size := next(s.value.size)
	if size == s.value.size {
		return
	}
	s.value = Value{size: size, change: s.value.change + 1, from: msg.from, seq: msg.seq}
	s.show()
	if s.path != "" {
		save(s.path, size)
	}
	s.send.Next(s.value)
}

// [desktop.MenuBar.Set] crosses to no native code for an item whose state does
// not change.
func (s *State) show() {
	if s.bar == nil {
		return
	}
	off := disabled(s.value.size)
	for i := range itemCount {
		s.bar.Set(s.first+i, titles[i], off[i])
	}
}

// Safari's file holds no rule for when an item is disabled, so the disabled
// states are DERIVED from the rule that an item is disabled when its action
// changes nothing.
func disabled(size tokens.TextSize) [itemCount]bool {
	return [itemCount]bool{
		ActualSize:      size.IsPlatform(),
		MakeTextBigger:  size.IsLargest(),
		MakeTextSmaller: size.IsSmallest(),
	}
}

// Allocate it once and keep it across frames. The window's goroutine owns it:
// each field is a frame value.
type Slider struct {
	id   uint64
	knob slider.State

	// sent is the text size of the last Message that the slider made, seq
	// is the number of Messages that it made, and sentAt is the count of
	// changes of the Value that the frame drew when the slider made the
	// last one.
	sent   tokens.TextSize
	seq    uint64
	sentAt uint64
}

func NewSlider() *Slider {
	return &Slider{id: sliderIDs.Add(1)}
}

// No other slider of the process has the id that it gives a slider. A Value
// names the slider whose Message made it by this id.
var sliderIDs atomic.Uint64

type SliderStyle struct {
	Platform tokens.PlatformColors

	// The slider stands on this opaque fill. The zero value is the window's
	// own fill.
	Surface color.NRGBA

	Disabled bool

	// It is required: Gio's shaper is not safe on two goroutines, so each
	// window gives the shaper of its own theme.
	Shaper *text.Shaper

	// Body is at the platform's text size. The slider gives each symbol the
	// text size of its end. The zero value is tokens.DefaultTypography.Body.
	Body tokens.TextStyle
}

// The knob stops at the tick marks only. That stop is DERIVED: the platform
// gives no reading of a text size between two steps. Each A is the Body role's
// capital at the text size its end chooses: 10 pt and 16 pt. Settings holds no
// content, so the slider and its symbols keep these sizes at every text size.
// The platform's slider draws no symbols and no capture holds them, so their
// sizes are DERIVED, in the stored reference under "What the platform's slider
// draws offscreen".
func (st SliderStyle) Style() slider.Style {
	sh := st.Shaper
	if sh == nil {
		panic("textsize: SliderStyle needs a Shaper")
	}
	body := st.Body
	if body.Size == 0 {
		body = tokens.DefaultTypography.Body
	}
	return slider.Style{
		Min:      0,
		Max:      float32(tokens.TextSizeSteps - 1),
		Steps:    tokens.TextSizeSteps,
		Disabled: st.Disabled,
		Platform: st.Platform,
		Surface:  st.Surface,
		Low:      slider.TextSymbol(sh, "A", body.AtTextSize(tokens.TextSizeSmallest)),
		High:     slider.TextSymbol(sh, "A", body.AtTextSize(tokens.TextSizeLargest)),
	}
}

// v is the Value that the window's layer gave to this frame.
//
// The slider keeps the text size of its last Message as a frame value. Until a
// Value shows that the State took that Message, each frame puts the knob
// there, and the next move steps from there. So the knob does not go back
// while the update runs, and two arrow keys before the update give two steps.
func (sl *Slider) Layout(gtx layout.Context, style SliderStyle, v Value) layout.Dimensions {
	st := style.Style()
	sl.knob.Value = float32(sl.shown(v).Position())
	if st.Update(gtx, &sl.knob) {
		sl.sent = tokens.TextSizeAt(int(math.Round(float64(sl.knob.Value))))
		sl.seq++
		sl.sentAt = v.change
		addMessage(gtx, Message{action: setTextSize, size: sl.sent, from: sl.id, seq: sl.seq})
	}
	return st.Layout(gtx, &sl.knob)
}

// A Message that the update takes and that changes nothing makes no Value, and
// the slider's last Message then names the text size of v.
func (sl *Slider) shown(v Value) tokens.TextSize {
	if sl.seq == 0 {
		return v.size
	}
	if v.change == sl.sentAt || (v.from == sl.id && v.seq < sl.seq) {
		return sl.sent
	}
	return v.size
}

// A test replaces it to read the slider's Messages from a frame that mvu does
// not collect.
var addMessage = func(gtx layout.Context, msg Message) {
	mvu.MessageOp{Message: msg}.Add(gtx.Ops)
}
