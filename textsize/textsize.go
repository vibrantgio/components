// Package textsize holds an application's one text size and ships the View
// menu's items that change it: "Actual Size", "Make Text Bigger" and "Make
// Text Smaller", with the titles of Safari's menu file and the keys of the platform's menu files. Each
// item posts a [Message]. An application adds the items to its menu bar,
// gives each Message to [State.Update] with one case in its update
// function, and combines the stream of [State.Values] into the layer of
// each window that draws the text size. It writes no other text size code:
//
//	size := textsize.New()
//	own := MenuItems()
//	menu := desktop.NewMenuBar(w, append(own, size.MenuItems()...)...)
//	size.Bind(menu, len(own))
//	models, runner := mvu.Loop(rx.Merge(w.Messages(), menu.Messages(), size.Messages()), init, update)
//
//	// In the update function:
//	case textsize.Message:
//		size.Update(m)
//
//	// The window's layer:
//	layer := rx.Map(rx.CombineLatest2(models, size.Values()), func(t rx.Tuple2[Model, textsize.Value]) layout.Widget {
//		return func(gtx layout.Context) layout.Dimensions {
//			textsize.Frame(gtx)
//			ts := t.Second.TextSize()
//			...
//		}
//	})
//
// [Frame] reads the items' keys that reach the window, and adds each key's
// Message to the window's frame. The application merges the window's
// [mvu.Window.Messages] into its loop, as it merges the menu bar's. The
// text size changes when the update takes the key's Message. Update then
// gives a new [Value] to the stream. The window gets a new frame for each
// Value that reaches its layer, and draws the Value.
//
// The application gives ts to the content: a markdown document's Style and
// a content list's SetContentRows. It gives ts to a sidebar too: the
// sidebar's rows, with their text and symbols, and its section headings
// follow the text size. The sidebar's search field, every other control,
// the toolbar and a menu keep the platform's sizes.
//
// The State keeps the choice between launches, under the application's
// name, the same name that [mvu.RememberFrame] takes:
//
//	if err := size.Keep("notes"); err != nil { ... }
//
// The text size is the application's own. The file is
// textsize.json in the application's directory of [os.UserConfigDir], beside
// the window's frame and the preferences. The State is the file's only
// writer.
//
// Only [State.Update] changes the text size after launch, writes the file
// and gives a new Value to the stream. The State keeps no set of windows
// and asks no window to draw again: each window draws again because its
// layer combines the stream.
//
// The package also ships the text size slider of Settings. Its layout
// takes the Value of the frame. A move of its knob adds a Message to the
// frame, as a key does, and the same case gives it to [State.Update]:
//
//	sl := textsize.NewSlider()
//
//	// In the layout of Settings, once each frame, with the frame's Value v:
//	sl.Layout(gtx, textsize.SliderStyle{Platform: p}, v)
//
// An application that has a text size control of its own, or a text size
// from a store of its own, gives [SetTo]'s Message to [State.Update].
//
// The package also ships the application's one Settings window, which
// shows the slider with its label. The application adds the application
// menu's Settings item, whose Message the same case gives to
// [State.Update]. It composes [mvu.Loop] and merges [State.Messages], the
// Settings window's Messages, into it, as the line above shows. It writes
// no other code for the window:
//
//	desktop.NewMenuBar(w, append(append(own, size.MenuItems()...), size.SettingsItem())...)
//
// Each item moves the text size by one step, and "Actual Size" sets the
// platform's text size. An item is disabled where it changes nothing: "Make
// Text Bigger" at the largest text size, "Make Text Smaller" at the
// smallest, and "Actual Size" at the platform's. A disabled item gives its
// key to the window, and [Frame] reads the key there. The key's
// Message changes nothing. Away from macOS no menu bar exists, and [Frame] reads the
// same three keys and no other. The keys are Cmd-+, Cmd-- and Cmd-0, with
// no Option: the platform's menu files give Cmd-+ and
// Cmd-- to the one action that makes what a window shows bigger or smaller.
// Safari alone adds Option, because it has two such actions. Cmd-= without
// Shift makes the text bigger too; the platform's reading of that key is
// UNMEASURED.
//
// Provenance. The titles and the order are RECORDED from Safari's View menu
// file, and the keys from the menu files of Preview, Mail and others, in
// `organisation/reference/macos/controls.md` under "What the platform's menu
// files hold". Safari's file holds no rule for when an item
// is disabled, so the disabled states are DERIVED from the rule that an
// item is disabled when its action changes nothing.
//
// The slider has one step for each text size, with a tick mark at each, and
// its knob stops at the tick marks only. That stop is DERIVED: the platform
// gives no reading of a text size between two steps. The slider shows a
// small A at its low end and a large A at its high end. Each A is the Body
// role's capital at the text size its end chooses: 10 pt and 16 pt. Settings
// holds no content, so the slider and its symbols keep these sizes at every
// text size. The platform's slider draws no symbols and no capture holds
// them, so their sizes are DERIVED, in
// `organisation/reference/macos/controls.md` under "What the platform's
// slider draws offscreen".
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

// Menu is the title of the menu that holds the items.
const Menu = "View"

// The items, in the order of Safari's View menu and of
// [State.MenuItems]. Safari puts Zoom In before "Make Text Bigger" and
// Zoom Out before "Make Text Smaller".
const (
	ActualSize = iota
	MakeTextBigger
	MakeTextSmaller
	itemCount
)

// titles holds each item's title, as Safari's View menu file holds it.
var titles = [itemCount]string{
	ActualSize:      "Actual Size",
	MakeTextBigger:  "Make Text Bigger",
	MakeTextSmaller: "Make Text Smaller",
}

// State holds an application's one text size. The application makes it,
// keeps it and binds it before its loop starts. After that, only
// [State.Update] reads or writes the text size, on the goroutine of the
// application's update function. A window gets the text size from
// [State.Values], never from the State.
type State struct {
	value  Value
	send   rx.Observer[Value]
	values rx.Observable[Value]
	bar    *desktop.MenuBar
	first  int
	path   string

	// The Settings window's forward writes post, on a goroutine of its own,
	// and the application's loop reads posted. See [State.Messages].
	post   rx.Observer[Message]
	posted rx.Observable[Message]

	// took holds the seq of the last Message of each slider that Update
	// took. A new subscription to [State.Messages] gives the last Message
	// again, and Update must not apply it after a newer change.
	took map[uint64]uint64

	// Update makes the window on the goroutine of the application's update
	// function. The window's goroutine starts after that write, so its
	// reads need no lock.
	settings *settingsWindow
}

// Value is one text size that [State.Update] gave to the stream of
// [State.Values]. A Value does not change. The zero Value is the
// platform's text size. Two Values with the same text size can differ in
// the record of the change that made them, so a comparison of text sizes
// compares [Value.TextSize], not the Values.
type Value struct {
	size tokens.TextSize
	// change is the State's count of changes of the text size up to this
	// Value. from and seq name the slider's Message that made the change:
	// the slider's id and the number of Messages that the slider made up
	// to it. A change that no slider made has neither.
	change uint64
	from   uint64
	seq    uint64
}

// TextSize returns the text size of v.
func (v Value) TextSize() tokens.TextSize { return v.size }

// ValueOf returns the Value of size, for a slider that no State changes. A
// size outside the range gives the nearest end. A Value of ValueOf has no
// change behind it, so after a move of the knob the slider keeps the knob
// where the user put it at each Value of ValueOf.
func ValueOf(size tokens.TextSize) Value { return Value{size: size.Clamp()} }

// New returns a State at the platform's text size.
func New() *State {
	s := &State{took: make(map[uint64]uint64)}
	s.send, s.values = stream.Value(s.value)
	s.post, s.posted = stream.Value(Message{})
	return s
}

// Values returns the stream of the text size. A subscriber gets the
// current Value first, and then each Value that [State.Update] makes when
// the text size changes. A subscriber that falls behind gets the newest
// Value, not each Value. Each window that draws the text size combines the
// stream into its layer, and gets a new frame for each Value that reaches
// it.
func (s *State) Values() rx.Observable[Value] { return s.values }

// fileName is the name of the file that keeps the text size.
const fileName = "textsize.json"

// stored is the content of the file.
type stored struct {
	TextSize tokens.TextSize `json:"textSize"`
}

// Messages returns the Messages of the application's one Settings window,
// for each window that the Settings item opens. The application composes
// [mvu.Loop], merges the stream into it once, as it merges
// [mvu.Window.Messages], and the one case of [Message] gives each to
// [State.Update]. An application that does not merge the stream gets a
// slider that changes nothing, and nothing reports it.
//
// The Settings window holds only the slider, and each slider Message sets
// a whole text size. So the stream keeps only the newest Message: a newer
// Message replaces a Message that the stream has not given out. The merge
// of the application's loop can hold one Message that it took from the
// stream. Then the loop reads that older Message before the newest one.
// The Settings window never waits for the application's loop. When the
// application does not merge the stream, the Settings window keeps
// drawing, and the text size does not change. The knob stays where the
// user put it until another change of the text size comes.
//
// A new subscriber gets the last Message again, and Update ignores a
// slider Message that it took before.
func (s *State) Messages() rx.Observable[mvu.Message] {
	return rx.Map(s.posted.Filter(func(m Message) bool { return m.action != 0 }), func(m Message) mvu.Message { return m })
}

// Keep gives s the text size that the application appName kept, and keeps
// each later change for the next launch. The application calls Keep once,
// at launch, before its loop starts and before the window draws: Keep asks
// no window to draw again.
// With no file, or an unreadable or damaged one, s keeps its text size and
// the next change writes the file. A kept value outside the range gives
// the nearest end. Keep reports an error only when appName is
// empty or the platform has no config directory.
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
// temporary directory. KeepIn writes no file. It gives the kept text size
// to the stream of [State.Values] before any window subscribes, so it asks
// no window to draw again: the window's first frame draws the kept text
// size.
func (s *State) KeepIn(path string) {
	kept, ok := load(path)
	s.path = path
	if ok {
		s.value.size = kept.Clamp()
		s.send.Next(s.value)
		s.show()
	}
}

// load reads the text size from path. It reports false for a missing,
// unreadable or damaged file.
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

// save writes size to path, with the intermediate directories. A failed
// write is dropped: the next change writes the file again.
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

// MenuItems returns the three items, in order, with their titles, keys and
// disabled states at the current text size. "Make Text Bigger" has
// Cmd-+, "Make Text Smaller" has Cmd--, and "Actual Size"
// has Cmd-0. Each item posts a [Message] when it is chosen, and
// [State.Update] changes the text size. The application calls MenuItems
// before its loop starts.
func (s *State) MenuItems() []desktop.MenuItem {
	off := disabled(s.value.size)
	return []desktop.MenuItem{
		ActualSize:      {Menu: Menu, Title: titles[ActualSize], Key: "0", Disabled: off[ActualSize], Msg: Message{action: actualSize}},
		MakeTextBigger:  {Menu: Menu, Title: titles[MakeTextBigger], Key: "+", Disabled: off[MakeTextBigger], Msg: Message{action: makeTextBigger}},
		MakeTextSmaller: {Menu: Menu, Title: titles[MakeTextSmaller], Key: "-", Disabled: off[MakeTextSmaller], Msg: Message{action: makeTextSmaller}},
	}
}

// Message is what the text size's menu items, its Settings item, its keys
// in [Frame] and its [Slider] post, and what [SetTo] returns.
// The application's update function gives each Message to [State.Update]
// with one case:
//
//	case textsize.Message:
//		size.Update(m)
//
// The zero Message does nothing.
type Message struct {
	action action
	// size is the text size that a Message of SetTo or of a slider names.
	size tokens.TextSize
	// from is the id of the slider that made the Message, and seq is the
	// number of Messages that the slider made up to this one. SetTo's
	// Message has neither.
	from uint64
	seq  uint64
}

// SetTo returns the Message that sets the text size to size. A size
// outside the range gives the nearest end. An application gives it to
// [State.Update] from its update function: for a text size control of its
// own, or for a text size that it keeps in a store of its own.
func SetTo(size tokens.TextSize) Message {
	return Message{action: setTextSize, size: size}
}

// action is what a [Message] asks for.
type action int

const (
	_ action = iota
	actualSize
	makeTextBigger
	makeTextSmaller
	openSettings
	setTextSize
)

// Update performs the action of msg. "Actual Size", "Make Text Bigger" and
// "Make Text Smaller" change the text size as their titles say, and the
// Message of [SetTo] or of a slider gives the text size it names. Each change is kept for
// the next launch, and gives a new [Value] to the stream of
// [State.Values]. A Message that changes nothing gives no Value. A
// slider's Message that is not newer than the last one of that slider that
// Update took changes nothing. Settings opens the application's one Settings window, or brings it
// to the front when it is open. Update never blocks. The application calls
// it from its update function, never from a platform callback. Before its
// loop starts, the application may give it SetTo's Message to set the
// first text size.
func (s *State) Update(msg Message) {
	switch msg.action {
	case actualSize:
		s.choose(func(tokens.TextSize) tokens.TextSize { return 0 }, Message{})
	case makeTextBigger:
		s.choose(tokens.TextSize.Bigger, Message{})
	case makeTextSmaller:
		s.choose(tokens.TextSize.Smaller, Message{})
	case setTextSize:
		if msg.from != 0 {
			if seq, ok := s.took[msg.from]; ok && msg.seq <= seq {
				return
			}
			s.took[msg.from] = msg.seq
		}
		s.choose(func(tokens.TextSize) tokens.TextSize { return msg.size.Clamp() }, msg)
	case openSettings:
		s.settingsWindow().one.Show()
	}
}

// Bind tells s that bar holds the items of [State.MenuItems] from
// declaration index first, in order. s then keeps each item's disabled
// state with the text size. Bind gives the items the state of the current
// text size at once. The application calls Bind once, before its loop
// starts.
func (s *State) Bind(bar *desktop.MenuBar, first int) {
	s.bar, s.first = bar, first
	s.show()
}

// Frame reads the three keys that reach the window. The application calls
// it once each frame, in the layout of the content. A key adds its item's
// [Message] to the frame with [mvu.MessageOp], and the application's update
// gives the Message to [State.Update], as it gives the item's. So the text
// size changes after the frame that reads the key, and that frame draws
// the Value from before it. The window's next frame after the update draws
// the new Value. Frame needs the gtx of the window's frame. A Message added
// to a private op.Ops never arrives. On macOS a key reaches the window
// only when its item is disabled, and there its Message changes nothing.
func Frame(gtx layout.Context) {
	for _, msg := range keyMessages(gtx) {
		mvu.MessageOp{Message: msg}.Add(gtx.Ops)
	}
}

// keyMessages reads the frame's presses of the three keys and returns the
// Message of each, in order.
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

// keyFilters are the items' keys as the window reads them. Gio names the
// key "=" on macOS and X11, and "+" on Windows and for Shift-= on macOS, so
// "Make Text Bigger" takes both names, with Shift or without it. Command is
// [key.ModShortcut]. Option-Cmd with these keys changes nothing.
var keyFilters = []event.Filter{
	key.Filter{Name: "=", Required: key.ModShortcut, Optional: key.ModShift},
	key.Filter{Name: "+", Required: key.ModShortcut, Optional: key.ModShift},
	key.Filter{Name: "-", Required: key.ModShortcut},
	key.Filter{Name: "0", Required: key.ModShortcut},
}

// choose gives s the text size next(current) and the bound items their
// disabled states. When the text size changes, choose writes it to the
// kept file and gives the new Value to the stream. msg names the slider
// that made the change, if a slider made it. Only [State.Update] calls
// choose.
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

// show gives each bound item its disabled state at the current text size.
// [desktop.MenuBar.Set] crosses to no native code for an item whose state
// does not change.
func (s *State) show() {
	if s.bar == nil {
		return
	}
	off := disabled(s.value.size)
	for i := range itemCount {
		s.bar.Set(s.first+i, titles[i], off[i])
	}
}

// disabled is each item's disabled state at size: an item is disabled where
// its action changes nothing.
func disabled(size tokens.TextSize) [itemCount]bool {
	return [itemCount]bool{
		ActualSize:      size.IsPlatform(),
		MakeTextBigger:  size.IsLargest(),
		MakeTextSmaller: size.IsSmallest(),
	}
}

// Slider is the text size slider of Settings. Allocate it once and keep it
// across frames. The window's goroutine owns it: each field is a frame
// value.
type Slider struct {
	id   uint64
	knob slider.State

	// sent is the text size of the last Message that the slider made, seq
	// is the number of Messages that it made, and sentAt is the count of
	// changes of the Value that the frame drew when the slider made the
	// last one. last is the Value of the slider's last frame: a test reads
	// it to know which Value the Settings window drew.
	sent   tokens.TextSize
	seq    uint64
	sentAt uint64
	last   Value
}

// NewSlider returns a text size slider.
func NewSlider() *Slider {
	return &Slider{id: sliderIDs.Add(1)}
}

// sliderIDs gives each slider an id that no other slider of the process
// has. A Value names the slider whose Message made it by this id.
var sliderIDs atomic.Uint64

// SliderStyle is how the text size slider is drawn for one frame.
type SliderStyle struct {
	// Platform is the colour set the slider is drawn from.
	Platform tokens.PlatformColors

	// Surface is the opaque fill the slider stands on. The zero value is
	// the window's own fill.
	Surface color.NRGBA

	// Disabled draws the slider disabled. It then takes no input.
	Disabled bool

	// Shaper draws the symbols. The zero value is
	// tokens.DefaultTypography.Shaper(). Gio's shaper is not safe on two
	// goroutines, so a slider in a second window takes the shaper of that
	// window's theme.
	Shaper *text.Shaper

	// Body is the role the symbols are drawn in, at the platform's text
	// size. The slider gives each symbol the text size of its end. The zero
	// value is tokens.DefaultTypography.Body.
	Body tokens.TextStyle
}

// Style returns the slider's style for one frame: one step for each text
// size, the small A at the low end and the large A at the high end.
func (st SliderStyle) Style() slider.Style {
	sh := st.Shaper
	if sh == nil {
		sh = tokens.DefaultTypography.Shaper()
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

// Layout takes the frame's events and draws the slider at v, the Value
// that the window's layer gave to this frame. A move of the knob adds a
// [Message] that names the new text size to the frame with
// [mvu.MessageOp], and changes no text size. The application's update
// gives the Message to [State.Update].
//
// The slider keeps the text size of its last Message as a frame value.
// Until a Value shows that the State took that Message, each frame puts
// the knob there, and the next move steps from there. So the knob does not
// go back while the update runs, and two arrow keys before the update give
// two steps. After that, each frame puts the knob at v. A Value that
// another change of the text size made, such as a menu item's, also puts
// the knob at v. When no update takes the Message and nothing else changes
// the text size, the knob stays where the user put it.
func (sl *Slider) Layout(gtx layout.Context, style SliderStyle, v Value) layout.Dimensions {
	st := style.Style()
	sl.last = v
	sl.knob.Value = float32(sl.shown(v).Position())
	if st.Update(gtx, &sl.knob) {
		sl.sent = tokens.TextSizeAt(int(math.Round(float64(sl.knob.Value))))
		sl.seq++
		sl.sentAt = v.change
		addMessage(gtx, Message{action: setTextSize, size: sl.sent, from: sl.id, seq: sl.seq})
	}
	return st.Layout(gtx, &sl.knob)
}

// shown is the text size where the knob stands in a frame that draws v. It
// is the text size of the slider's last Message while no Value after the
// one that the slider saw has come, or while v comes from an older Message
// of this slider. Else it is the text size of v. A Message that the update
// takes and that changes nothing makes no Value, and the slider's last
// Message then names the text size of v.
func (sl *Slider) shown(v Value) tokens.TextSize {
	if sl.seq == 0 {
		return v.size
	}
	if v.change == sl.sentAt || (v.from == sl.id && v.seq < sl.seq) {
		return sl.sent
	}
	return v.size
}

// addMessage adds msg to the frame of gtx. A test replaces it to read the
// slider's Messages from a frame that mvu does not collect.
var addMessage = func(gtx layout.Context, msg Message) {
	mvu.MessageOp{Message: msg}.Add(gtx.Ops)
}
