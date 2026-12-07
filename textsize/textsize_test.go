package textsize_test

import (
	"testing"
	"time"

	"gioui.org/app"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/mvu/desktop"
	"github.com/vibrantgio/theme/tokens"
)

// bound is a State whose items a menu bar holds after one item of the
// application's own, as an application declares them.
func bound(t *testing.T) (*textsize.State, *desktop.MenuBar) {
	t.Helper()
	w := mvu.NewWindow(app.Title("text size test"))
	s := textsize.New(w)
	own := []desktop.MenuItem{{Menu: "File", Title: "New Note", Key: "n", Msg: struct{}{}}}
	bar := desktop.NewMenuBar(w, append(own, s.MenuItems()...)...)
	s.Bind(bar, len(own))
	return s, bar
}

// choose gives the message of it to s, as the application's update
// function gives it.
func choose(s *textsize.State, it desktop.MenuItem) {
	s.Update(it.Msg.(textsize.Message))
}

// states is each item's disabled state in the bar, in the items' order.
func states(bar *desktop.MenuBar) [3]bool {
	var off [3]bool
	for i := range off {
		off[i] = bar.Item(1 + i).Disabled
	}
	return off
}

// The items have the titles, keys and order of Safari's View menu file,
// and at the platform's text size only "Actual Size" is disabled.
func TestTheItemsHaveSafarisTitlesAndKeys(t *testing.T) {
	items := textsize.New(nil).MenuItems()
	want := []desktop.MenuItem{
		{Menu: "View", Title: "Actual Size", Key: "0", Disabled: true},
		{Menu: "View", Title: "Make Text Bigger", Key: "+"},
		{Menu: "View", Title: "Make Text Smaller", Key: "-"},
	}
	if len(items) != len(want) {
		t.Fatalf("%d items, want %d", len(items), len(want))
	}
	for i, it := range items {
		w := want[i]
		if it.Menu != w.Menu || it.Title != w.Title || it.Key != w.Key || it.Option || it.Control || it.Disabled != w.Disabled {
			t.Errorf("item %d is %q in %q with key %q Control=%v disabled=%v, want %q in %q with key %q Control=false disabled=%v",
				i, it.Title, it.Menu, it.Key, it.Control, it.Disabled, w.Title, w.Menu, w.Key, w.Disabled)
		}
		if _, ok := it.Msg.(textsize.Message); !ok {
			t.Errorf("item %q posts %T, want a textsize.Message", it.Title, it.Msg)
		}
	}
}

// Each item moves the one text size by one step, and "Actual Size" sets
// the platform's text size. An item is disabled at the end of the range,
// where it changes nothing, and choosing it there changes nothing.
func TestEachItemIsDisabledWhereItChangesNothing(t *testing.T) {
	s, bar := bound(t)
	bigger := func() { choose(s, bar.Item(2)) }
	smaller := func() { choose(s, bar.Item(3)) }
	actual := func() { choose(s, bar.Item(1)) }
	if got, want := states(bar), [3]bool{true, false, false}; got != want {
		t.Fatalf("at the platform's text size the items' disabled states are %v, want %v", got, want)
	}
	for range 10 {
		bigger()
	}
	if got := s.TextSize(); got != tokens.TextSizeLargest {
		t.Fatalf("after ten steps bigger the text size is %d, want the largest, %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("at the largest text size the items' disabled states are %v, want %v", got, want)
	}
	actual()
	if got := s.TextSize(); got != 0 {
		t.Fatalf("after Actual Size the text size is %d, want the platform's, 0", got)
	}
	for range 10 {
		smaller()
	}
	if got := s.TextSize(); got != tokens.TextSizeSmallest {
		t.Fatalf("after ten steps smaller the text size is %d, want the smallest, %d", got, tokens.TextSizeSmallest)
	}
	if got, want := states(bar), [3]bool{false, false, true}; got != want {
		t.Errorf("at the smallest text size the items' disabled states are %v, want %v", got, want)
	}
	bigger()
	if got, want := s.TextSize(), tokens.TextSizeSmallest+1; got != want {
		t.Errorf("one step bigger from the smallest gives %d, want %d", got, want)
	}
	if got, want := states(bar), [3]bool{false, false, false}; got != want {
		t.Errorf("one step above the smallest the items' disabled states are %v, want %v", got, want)
	}
}

// The zero Message asks for nothing: it changes neither the text size nor
// the items.
func TestTheZeroMessageDoesNothing(t *testing.T) {
	s, bar := bound(t)
	s.Update(textsize.Message{})
	if got := s.TextSize(); got != 0 {
		t.Errorf("the zero Message gives text size %d, want the platform's, 0", got)
	}
	if got, want := states(bar), [3]bool{true, false, false}; got != want {
		t.Errorf("after the zero Message the items' disabled states are %v, want %v", got, want)
	}
}

// The slider's Message moves the text size from outside the menu, and the
// items follow it. A value outside the range gives the nearest end.
func TestTheSlidersMessageMovesTheItemsWithTheTextSize(t *testing.T) {
	s, bar := bound(t)
	s.Update(textsize.SetMessage(tokens.TextSizeLargest + 4))
	if got := s.TextSize(); got != tokens.TextSizeLargest {
		t.Fatalf("the slider's Message beyond the largest gives %d, want %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("after the slider's Message for the largest the items' disabled states are %v, want %v", got, want)
	}
	if got := textsize.New(nil).MenuItems(); got[0].Disabled != true {
		t.Error("a new State's Actual Size is enabled, want it disabled at the platform's text size")
	}
	if got := s.MenuItems(); !got[1].Disabled || got[0].Disabled {
		t.Errorf("MenuItems at the largest text size: Make Text Bigger disabled=%v, Actual Size disabled=%v; want true, false", got[1].Disabled, got[0].Disabled)
	}
}

// The stream of the Settings window's Messages never waits: with no reader
// it holds the latest Message and drops the older ones.
func TestTheSettingsStreamHoldsTheLatestMessage(t *testing.T) {
	s := textsize.New(nil)
	if _, ok := s.Pending(); ok {
		t.Fatal("a new State's stream holds a Message")
	}
	done := make(chan struct{})
	go func() {
		for i := range 100 {
			s.Post(textsize.SetMessage(tokens.TextSizeAt(i % tokens.TextSizeSteps)))
		}
		s.Post(textsize.SetMessage(tokens.TextSizeLargest))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("101 Messages with no reader did not return within five seconds")
	}
	m, ok := s.Pending()
	if !ok || m != textsize.SetMessage(tokens.TextSizeLargest) {
		t.Errorf("the stream holds %v (%v), want the last Message, %v", m, ok, textsize.SetMessage(tokens.TextSizeLargest))
	}
	if m, ok := s.Pending(); ok {
		t.Errorf("the stream holds a second Message %v, want one only", m)
	}
}

// window is a State whose keys are read through a real input.Router, the
// way Frame reads them once each frame. The frame gives each key's Message
// to the State, as the application's update gives it.
type window struct {
	s   *textsize.State
	r   *gioinput.Router
	ops *op.Ops
}

func (w *window) frame() tokens.TextSize {
	w.ops.Reset()
	gtx := layout.Context{Ops: w.ops, Source: w.r.Source()}
	for _, msg := range textsize.KeyMessages(gtx) {
		w.s.Update(msg)
	}
	w.r.Frame(w.ops)
	return w.s.TextSize()
}

func (w *window) press(name key.Name, mods key.Modifiers) tokens.TextSize {
	w.r.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press})
	return w.frame()
}

// The window reads the three keys and no other: Cmd-= and Cmd-+, with
// Shift or without it, Cmd-minus and Cmd-0. Option-Cmd with these keys
// changes nothing. Cmd-= without Shift is UNMEASURED on the platform. Away
// from macOS these are the only way to the text size by keyboard. At the
// end of the range a key changes nothing, as on macOS the disabled item's
// key reaches the window and changes nothing there.
func TestTheWindowReadsTheThreeKeys(t *testing.T) {
	w := &window{s: textsize.New(nil), r: new(gioinput.Router), ops: new(op.Ops)}
	w.frame()
	option := key.ModShortcut | key.ModAlt
	cmd := key.ModShortcut
	for _, p := range []struct {
		name key.Name
		mods key.Modifiers
		want tokens.TextSize
	}{
		{"=", cmd, 1},
		{"+", cmd | key.ModShift, 2},
		{"+", cmd, 3},
		{"-", option, 3},
		{"0", cmd, 0},
		{"=", option, 0},
		{"+", option | key.ModShift, 0},
		{"=", cmd | key.ModShift, 1},
		{"0", cmd, 0},
		{"-", cmd, -1},
		{"-", cmd, -2},
		{"-", cmd, -3},
		{"-", cmd, -3},
		{"-", cmd | key.ModShift, -3},
		{"-", option | key.ModShift, -3},
		{"-", option, -3},
		{"0", option, -3},
		{"0", cmd, 0},
	} {
		if got := w.press(p.name, p.mods); got != p.want {
			t.Errorf("%v-%s: the text size is %d, want %d", p.mods, p.name, got, p.want)
		}
	}
}

// Frame changes no text size: the frame that reads a key returns the text
// size from before it. The key's Message changes the text size in the
// application's update.
func TestFrameChangesNoTextSize(t *testing.T) {
	s := textsize.New(nil)
	r, ops := new(gioinput.Router), new(op.Ops)
	frame := func() tokens.TextSize {
		ops.Reset()
		size := s.Frame(layout.Context{Ops: ops, Source: r.Source()})
		r.Frame(ops)
		return size
	}
	frame()
	r.Queue(key.Event{Name: "=", Modifiers: key.ModShortcut, State: key.Press})
	if got := frame(); got != 0 {
		t.Errorf("the frame that reads Cmd-= returns text size %d, want the platform's, 0", got)
	}
	if got := s.TextSize(); got != 0 {
		t.Errorf("after the frame that reads Cmd-= the text size is %d, want the platform's, 0", got)
	}
}
