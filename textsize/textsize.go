// Package textsize holds an application's one text size and ships the View
// menu's items that change it: "Actual Size", "Make Text Bigger" and "Make
// Text Smaller", with the titles of Safari's menu file and the keys of the platform's menu files. Each
// item posts a [Message]. An application adds the items to its menu bar,
// gives each Message to [State.Update] with one case in its update
// function, and reads the text size once each frame. It writes no other
// text size code:
//
//	size := textsize.New(w)
//	own := MenuItems()
//	menu := desktop.NewMenuBar(w, append(own, size.MenuItems()...)...)
//	size.Bind(menu, len(own))
//
//	// In the update function:
//	case textsize.Message:
//		size.Update(m)
//
//	// In the layout of the content, once each frame:
//	ts := size.Frame(gtx)
//
// Frame reads the items' keys that reach the window, and adds each key's
// Message to the window's frame. The application merges the window's
// [mvu.Window.Messages] into its loop, as it merges the menu bar's. The
// text size changes when the update takes the key's Message, and the next
// frame draws it.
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
// Each window that shows the text size gets a new frame when it changes:
// the window given to [New], and each window that [State.AddWindow] adds,
// as Settings adds its own window while it is open.
//
// The package also ships the text size slider of Settings, bound to the same
// State. A move of its knob and a menu item change the one text size:
//
//	sl := textsize.NewSlider(size)
//
//	// In the layout of Settings, once each frame:
//	sl.Layout(gtx, textsize.SliderStyle{Platform: p})
//
// The package also ships the application's one Settings window, which
// shows the slider with its label. The application adds the application
// menu's Settings item, whose Message the same case gives to
// [State.Update], and writes no other code for the window:
//
//	desktop.NewMenuBar(w, append(append(own, size.MenuItems()...), size.SettingsItem())...)
//
// Each item moves the text size by one step, and "Actual Size" sets the
// platform's text size. An item is disabled where it changes nothing: "Make
// Text Bigger" at the largest text size, "Make Text Smaller" at the
// smallest, and "Actual Size" at the platform's. A disabled item gives its
// key to the window, and [State.Frame] reads the key there. The key's
// Message changes nothing. Away from macOS no menu bar exists, and [State.Frame] reads the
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
	"sync"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/vibrantgio/components/slider"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/mvu/desktop"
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

// State holds an application's one text size. It is safe for use from the
// goroutine of the application's update function and from the goroutine
// that lays out the window.
type State struct {
	mu      sync.Mutex
	size    tokens.TextSize
	bar     *desktop.MenuBar
	first   int
	path    string
	windows map[*windowRef]struct{}

	settingsOnce sync.Once
	settings     *settingsWindow
}

// windowRef is one addition of a window. Two additions of one window are
// two refs, and each removal takes away its own.
type windowRef struct{ w *mvu.Window }

// New returns a State at the platform's text size, for the window w. w
// gets a new frame when the text size changes. A nil w gets no frame.
func New(w *mvu.Window) *State {
	s := &State{windows: make(map[*windowRef]struct{})}
	if w != nil {
		s.windows[&windowRef{w}] = struct{}{}
	}
	return s
}

// AddWindow makes w get a new frame each time the text size changes, until
// remove is called. A window that shows the slider while it is open calls
// AddWindow when it opens and remove when it closes. A nil w gets no frame.
func (s *State) AddWindow(w *mvu.Window) (remove func()) {
	if w == nil {
		return func() {}
	}
	ref := &windowRef{w}
	s.mu.Lock()
	s.windows[ref] = struct{}{}
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.windows, ref)
			s.mu.Unlock()
		})
	}
}

// fileName is the name of the file that keeps the text size.
const fileName = "textsize.json"

// stored is the content of the file.
type stored struct {
	TextSize tokens.TextSize `json:"textSize"`
}

// Keep gives s the text size that the application appName kept, and keeps
// each later change for the next launch. The application calls Keep once,
// at launch. With no file, or an unreadable or damaged one, s keeps its
// text size and the next change writes the file. A kept value outside the
// range gives the nearest end. Keep reports an error only when appName is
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
// temporary directory.
func (s *State) KeepIn(path string) {
	kept, ok := load(path)
	s.mu.Lock()
	s.path = path
	s.mu.Unlock()
	if ok {
		s.apply(func(tokens.TextSize) tokens.TextSize { return kept.Clamp() }, false)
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
// [State.Update] changes the text size.
func (s *State) MenuItems() []desktop.MenuItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	off := disabled(s.size)
	return []desktop.MenuItem{
		ActualSize:      {Menu: Menu, Title: titles[ActualSize], Key: "0", Disabled: off[ActualSize], Msg: Message{actualSize}},
		MakeTextBigger:  {Menu: Menu, Title: titles[MakeTextBigger], Key: "+", Disabled: off[MakeTextBigger], Msg: Message{makeTextBigger}},
		MakeTextSmaller: {Menu: Menu, Title: titles[MakeTextSmaller], Key: "-", Disabled: off[MakeTextSmaller], Msg: Message{makeTextSmaller}},
	}
}

// Message is what the text size's menu items, its Settings item and its
// keys in [State.Frame] post.
// The application's update function gives each Message to [State.Update]
// with one case:
//
//	case textsize.Message:
//		size.Update(m)
//
// Only the items and [State.Frame] make a Message. The zero Message does
// nothing.
type Message struct{ action action }

// action is what a [Message] asks for.
type action int

const (
	_ action = iota
	actualSize
	makeTextBigger
	makeTextSmaller
	openSettings
)

// Update performs the action of msg. "Actual Size", "Make Text Bigger" and
// "Make Text Smaller" change the text size as their titles say, keep it for
// the next launch, and give each window that shows the text size a new
// frame. Settings opens the application's one Settings window, or brings it
// to the front when it is open. Update never blocks. The application calls
// it from its update function, never from a platform callback.
func (s *State) Update(msg Message) {
	switch msg.action {
	case actualSize:
		s.choose(func(tokens.TextSize) tokens.TextSize { return 0 })
	case makeTextBigger:
		s.choose(tokens.TextSize.Bigger)
	case makeTextSmaller:
		s.choose(tokens.TextSize.Smaller)
	case openSettings:
		s.settingsWindow().one.Show()
	}
}

// Bind tells s that bar holds the items of [State.MenuItems] from
// declaration index first, in order. s then keeps each item's disabled
// state with the text size. Bind gives the items the state of the current
// text size at once.
func (s *State) Bind(bar *desktop.MenuBar, first int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bar, s.first = bar, first
	s.show()
}

// TextSize returns the current text size.
func (s *State) TextSize() tokens.TextSize {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.size
}

// Set gives s the text size size, inside the range: a value outside it
// gives the nearest end. The menu items follow it, and each window that
// shows the text size gets a new frame when the text size changes. The
// slider in Settings calls Set.
func (s *State) Set(size tokens.TextSize) {
	s.choose(func(tokens.TextSize) tokens.TextSize { return size.Clamp() })
}

// Frame reads the three keys that reach the window and returns the text
// size for this frame. The application calls it once each frame, in the
// layout of the content. A key adds its item's [Message] to the frame with
// [mvu.MessageOp], and the application's update gives the Message to
// [State.Update], as it gives the item's. So the text size changes after
// the frame that reads the key, which draws the text size from before it.
// The next frame after the update draws the new text size. Frame needs the gtx of the window's frame. A Message
// added to a private op.Ops never arrives. On macOS a key reaches the
// window only when its item is disabled, and there its Message changes
// nothing.
func (s *State) Frame(gtx layout.Context) tokens.TextSize {
	for _, msg := range keyMessages(gtx) {
		mvu.MessageOp{Message: msg}.Add(gtx.Ops)
	}
	return s.TextSize()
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
			msgs = append(msgs, Message{actualSize})
		case "=", "+":
			msgs = append(msgs, Message{makeTextBigger})
		case "-":
			msgs = append(msgs, Message{makeTextSmaller})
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

// choose gives s the text size next(current) and keeps it for the next
// launch.
func (s *State) choose(next func(tokens.TextSize) tokens.TextSize) {
	s.apply(next, true)
}

// apply gives s the text size next(current) and the bound items their
// disabled states. When the text size changes, apply writes it to the kept
// file if keep is set, and gives each window that shows the text size a
// new frame. The write happens under s.mu, so the file holds the changes
// in their order and ends with the last one.
func (s *State) apply(next func(tokens.TextSize) tokens.TextSize, keep bool) {
	s.mu.Lock()
	size := next(s.size)
	if size == s.size {
		s.mu.Unlock()
		return
	}
	s.size = size
	s.show()
	if keep && s.path != "" {
		save(s.path, size)
	}
	windows := make([]*mvu.Window, 0, len(s.windows))
	for ref := range s.windows {
		windows = append(windows, ref.w)
	}
	s.mu.Unlock()
	for _, w := range windows {
		invalidate(w)
	}
}

// invalidate gives w a new frame. A test replaces it to count the frames.
var invalidate = func(w *mvu.Window) { w.Window().Invalidate() }

// show gives each bound item its disabled state at the current text size.
// [desktop.MenuBar.Set] crosses to no native code for an item whose state
// does not change. s.mu is held.
func (s *State) show() {
	if s.bar == nil {
		return
	}
	off := disabled(s.size)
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

// Slider is the text size slider of Settings, bound to a [State]. Allocate
// it once and keep it across frames.
type Slider struct {
	size *State
	knob slider.State
}

// NewSlider returns the text size slider bound to size.
func NewSlider(size *State) *Slider {
	return &Slider{size: size}
}

// SliderStyle is how the text size slider is drawn for one frame.
type SliderStyle struct {
	// Platform is the colour set the slider is drawn from.
	Platform tokens.PlatformColors

	// Surface is the opaque fill the slider stands on. The zero value is
	// the window's own fill.
	Surface color.NRGBA

	// Disabled draws the slider disabled. It then takes no input.
	Disabled bool

	// Shaper draws the symbols. The zero value is the theme's shaper,
	// tokens.DefaultTypography.Shaper().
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

// Layout reads the text size, takes the frame's events and draws the
// slider. A move of the knob sets the text size through [State.Set]. A
// menu item that changed the text size moves the knob in the next frame.
func (sl *Slider) Layout(gtx layout.Context, style SliderStyle) layout.Dimensions {
	st := style.Style()
	sl.knob.Value = float32(sl.size.TextSize().Position())
	if st.Update(gtx, &sl.knob) {
		sl.size.Set(tokens.TextSizeAt(int(math.Round(float64(sl.knob.Value)))))
	}
	return st.Layout(gtx, &sl.knob)
}
