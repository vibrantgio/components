// Package textsize holds an application's one text size and ships the View
// menu's items that change it: "Actual Size", "Make Text Bigger" and "Make
// Text Smaller", with the titles and keys of Safari's menu file. The items
// do their own work. An application adds them to its menu bar and reads the
// text size once each frame, with no case in its update function:
//
//	size := textsize.New(w)
//	own := MenuItems()
//	menu := desktop.NewMenuBar(w, append(own, size.MenuItems()...)...)
//	size.Bind(menu, len(own))
//
//	// In the layout of the content, once each frame:
//	ts := size.Frame(gtx)
//
// The application gives ts to the content: a markdown document's Style and
// a content list's SetContentRows. A control's title, the toolbar, a menu
// and a sidebar's rows keep the platform's sizes.
//
// The package also ships the text size slider of Settings, bound to the same
// State. A move of its knob and a menu item change the one text size:
//
//	sl := textsize.NewSlider(size)
//
//	// In the layout of Settings, once each frame:
//	sl.Layout(gtx, textsize.SliderStyle{Platform: p})
//
// Each item moves the text size by one step, and "Actual Size" sets the
// platform's text size. An item is disabled where it changes nothing: "Make
// Text Bigger" at the largest text size, "Make Text Smaller" at the
// smallest, and "Actual Size" at the platform's. A disabled item gives its
// key to the window, and [State.Frame] reads the key there and changes
// nothing. Away from macOS no menu bar exists, and [State.Frame] reads the
// same three keys and no other.
//
// Provenance. The titles, the keys and the order are RECORDED from Safari's
// View menu file, in `organisation/reference/macos/controls.md` under "What
// the platform's menu files hold". The file holds no rule for when an item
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
	"image/color"
	"math"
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
// platform's UI thread, where a menu item runs, and from the goroutine that
// lays out the window.
type State struct {
	w *mvu.Window

	mu    sync.Mutex
	size  tokens.TextSize
	bar   *desktop.MenuBar
	first int
}

// New returns a State at the platform's text size, for the window w. w
// gets a new frame when a menu item or [State.Set] changes the text size. A
// nil w gets no frame.
func New(w *mvu.Window) *State {
	return &State{w: w}
}

// MenuItems returns the three items, in order, with their titles, keys and
// disabled states at the current text size. "Make Text Bigger" has
// Option-Cmd-+, "Make Text Smaller" has Option-Cmd--, and "Actual Size"
// has Cmd-0. Each item changes the text size when it is chosen, and posts
// no message.
func (s *State) MenuItems() []desktop.MenuItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	off := disabled(s.size)
	return []desktop.MenuItem{
		ActualSize:      {Menu: Menu, Title: titles[ActualSize], Key: "0", Disabled: off[ActualSize], Do: s.reset},
		MakeTextBigger:  {Menu: Menu, Title: titles[MakeTextBigger], Key: "+", Option: true, Disabled: off[MakeTextBigger], Do: s.bigger},
		MakeTextSmaller: {Menu: Menu, Title: titles[MakeTextSmaller], Key: "-", Option: true, Disabled: off[MakeTextSmaller], Do: s.smaller},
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
// gives the nearest end. The menu items follow it, and the window gets a
// new frame when the text size changes. A slider in Settings and an
// application that keeps the choice between launches call Set.
func (s *State) Set(size tokens.TextSize) {
	s.choose(func(tokens.TextSize) tokens.TextSize { return size.Clamp() })
}

// Frame reads the three keys that reach the window and returns the text
// size for this frame. The application calls it once each frame, in the
// layout of the content. On macOS a key reaches the window only
// when its item is disabled, and there the key changes nothing. A key
// changes the text size before Frame returns it, so the frame that reads
// the key draws the new text size.
func (s *State) Frame(gtx layout.Context) tokens.TextSize {
	for {
		e, ok := gtx.Event(keyFilters...)
		if !ok {
			break
		}
		ke, ok := e.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		switch ke.Name {
		case "0":
			s.change(func(tokens.TextSize) tokens.TextSize { return 0 })
		case "=", "+":
			s.change(tokens.TextSize.Bigger)
		case "-":
			s.change(tokens.TextSize.Smaller)
		}
	}
	return s.TextSize()
}

// keyFilters are the items' keys as the window reads them. Gio names the
// key "=" on macOS and X11, and "+" on Windows and for Shift-= on macOS, so
// "Make Text Bigger" takes both names, with Shift or without it. Option is
// [key.ModAlt], and Command is [key.ModShortcut].
var keyFilters = []event.Filter{
	key.Filter{Name: "=", Required: key.ModShortcut | key.ModAlt, Optional: key.ModShift},
	key.Filter{Name: "+", Required: key.ModShortcut | key.ModAlt, Optional: key.ModShift},
	key.Filter{Name: "-", Required: key.ModShortcut | key.ModAlt},
	key.Filter{Name: "0", Required: key.ModShortcut},
}

func (s *State) reset()   { s.choose(func(tokens.TextSize) tokens.TextSize { return 0 }) }
func (s *State) bigger()  { s.choose(tokens.TextSize.Bigger) }
func (s *State) smaller() { s.choose(tokens.TextSize.Smaller) }

// choose gives s the text size next(current), and the window a new frame
// when the text size changes.
func (s *State) choose(next func(tokens.TextSize) tokens.TextSize) {
	if s.change(next) && s.w != nil {
		s.w.Window().Invalidate()
	}
}

// change gives s the text size next(current), and the bound items their
// disabled states. It reports whether the text size changed.
func (s *State) change(next func(tokens.TextSize) tokens.TextSize) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	size := next(s.size)
	if size == s.size {
		return false
	}
	s.size = size
	s.show()
	return true
}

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

	// Body is the role the symbols are drawn in. The zero value is
	// tokens.DefaultTypography.Body.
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
