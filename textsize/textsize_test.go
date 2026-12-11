package textsize_test

import (
	"testing"
	"time"

	"gioui.org/app"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/reactivego/rx"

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
	s := textsize.New()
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
	items := textsize.New().MenuItems()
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
	if got := s.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("after ten steps bigger the text size is %d, want the largest, %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("at the largest text size the items' disabled states are %v, want %v", got, want)
	}
	actual()
	if got := s.Held(); got != 0 {
		t.Fatalf("after Actual Size the text size is %d, want the platform's, 0", got)
	}
	for range 10 {
		smaller()
	}
	if got := s.Held(); got != tokens.TextSizeSmallest {
		t.Fatalf("after ten steps smaller the text size is %d, want the smallest, %d", got, tokens.TextSizeSmallest)
	}
	if got, want := states(bar), [3]bool{false, false, true}; got != want {
		t.Errorf("at the smallest text size the items' disabled states are %v, want %v", got, want)
	}
	bigger()
	if got, want := s.Held(), tokens.TextSizeSmallest+1; got != want {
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
	if got := s.Held(); got != 0 {
		t.Errorf("the zero Message gives text size %d, want the platform's, 0", got)
	}
	if got, want := states(bar), [3]bool{true, false, false}; got != want {
		t.Errorf("after the zero Message the items' disabled states are %v, want %v", got, want)
	}
}

// SetTo's Message moves the text size from outside the menu, and the
// items follow it. A value outside the range gives the nearest end.
func TestSetToMovesTheItemsWithTheTextSize(t *testing.T) {
	s, bar := bound(t)
	s.Update(textsize.SetTo(tokens.TextSizeLargest + 4))
	if got := s.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("SetTo beyond the largest gives %d, want %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("after SetTo the largest the items' disabled states are %v, want %v", got, want)
	}
	if got := textsize.New().MenuItems(); got[0].Disabled != true {
		t.Error("a new State's Actual Size is enabled, want it disabled at the platform's text size")
	}
	if got := s.MenuItems(); !got[1].Disabled || got[0].Disabled {
		t.Errorf("MenuItems at the largest text size: Make Text Bigger disabled=%v, Actual Size disabled=%v; want true, false", got[1].Disabled, got[0].Disabled)
	}
}

// The stream of the Settings window's Messages never waits: with no reader
// it holds the latest Message and drops the older ones.
func TestTheSettingsStreamHoldsTheLatestMessage(t *testing.T) {
	s := textsize.New()
	if m, ok := s.Posted(); ok {
		t.Fatalf("a new State's stream holds the Message %v", m)
	}
	done := make(chan struct{})
	go func() {
		for i := range 100 {
			s.Post(textsize.SetTo(tokens.TextSizeAt(i % tokens.TextSizeSteps)))
		}
		s.Post(textsize.SetTo(tokens.TextSizeLargest))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("101 Messages with no reader did not return within five seconds")
	}
	if m, ok := s.Posted(); !ok || m != textsize.SetTo(tokens.TextSizeLargest) {
		t.Errorf("the stream holds %v (%v), want the last Message, %v", m, ok, textsize.SetTo(tokens.TextSizeLargest))
	}
}

// subscribe gives each Message of s's stream to got, as the application's
// loop reads it.
func subscribe(s *textsize.State, got chan<- textsize.Message) rx.Subscription {
	return s.Messages().Subscribe(rx.GoroutineContext(), func(m mvu.Message, _ error, done bool) {
		if !done {
			got <- m.(textsize.Message)
		}
	})
}

// read takes the next Message of got, and fails when none comes within
// five seconds.
func read(t *testing.T, got <-chan textsize.Message, what string) textsize.Message {
	t.Helper()
	select {
	case m := <-got:
		return m
	case <-time.After(5 * time.Second):
		t.Fatalf("the loop read no %s within five seconds", what)
		return textsize.Message{}
	}
}

// none fails when got gives a Message within 200 ms.
func none(t *testing.T, got <-chan textsize.Message, why string) {
	t.Helper()
	select {
	case m := <-got:
		t.Errorf("the loop read %v, want no Message: %s", m, why)
	case <-time.After(200 * time.Millisecond):
	}
}

// The application's loop reads each Message that the stream holds when the
// loop is free, and nothing from a new State.
func TestTheSettingsStreamGivesItsMessagesToTheLoop(t *testing.T) {
	s := textsize.New()
	got := make(chan textsize.Message, 8)
	sub := subscribe(s, got)
	defer sub.Unsubscribe()
	none(t, got, "a new State's stream holds no Message")
	s.Post(textsize.SetTo(tokens.TextSizeSmallest))
	if m := read(t, got, "first Message"); m != textsize.SetTo(tokens.TextSizeSmallest) {
		t.Fatalf("the loop read %v, want %v", m, textsize.SetTo(tokens.TextSizeSmallest))
	}
	s.Post(textsize.SetTo(tokens.TextSizeAt(1)))
	if m := read(t, got, "second Message"); m != textsize.SetTo(tokens.TextSizeAt(1)) {
		t.Fatalf("the loop read %v, want %v", m, textsize.SetTo(tokens.TextSizeAt(1)))
	}
}

// While the loop's update runs, a newer Message replaces the one that the
// loop has not read, so the loop reads two Messages only.
func TestTheSettingsStreamDropsWhileTheUpdateRuns(t *testing.T) {
	s := textsize.New()
	got := make(chan textsize.Message, 8)
	busy := make(chan struct{})
	first := true
	sub := s.Messages().Subscribe(rx.GoroutineContext(), func(m mvu.Message, _ error, done bool) {
		if done {
			return
		}
		got <- m.(textsize.Message)
		if first {
			first = false
			<-busy
		}
	})
	defer sub.Unsubscribe()
	s.Post(textsize.SetTo(tokens.TextSizeSmallest))
	read(t, got, "first Message")
	// The update holds the first Message. Three more arrive.
	s.Post(textsize.SetTo(tokens.TextSizeAt(1)))
	s.Post(textsize.SetTo(tokens.TextSizeAt(2)))
	time.Sleep(50 * time.Millisecond)
	s.Post(textsize.SetTo(tokens.TextSizeLargest))
	close(busy)
	if m := read(t, got, "second Message"); m != textsize.SetTo(tokens.TextSizeLargest) {
		t.Fatalf("after the update the loop read %v, want the latest Message, %v", m, textsize.SetTo(tokens.TextSizeLargest))
	}
	none(t, got, "the loop read two Messages already")
}

// A new subscription to the stream gives the last slider Message again.
// The update takes it, and the text size stays where a later change put it.
func TestANewSubscriptionChangesNoTextSize(t *testing.T) {
	s := textsize.New()
	slider := textsize.SliderMessage(7, 1, tokens.TextSizeLargest)
	s.Post(slider)
	got := make(chan textsize.Message, 8)
	first := subscribe(s, got)
	s.Update(read(t, got, "slider Message"))
	first.Unsubscribe()
	if s.Held() != tokens.TextSizeLargest {
		t.Fatalf("after the slider Message the text size is %d, want %d", s.Held(), tokens.TextSizeLargest)
	}
	values := s.Current()

	again := subscribe(s, got)
	s.Update(read(t, got, "slider Message again"))
	if s.Current() != values {
		t.Errorf("the slider Message again made the Value %+v, want no new Value after %+v", s.Current(), values)
	}

	s.Update(s.MenuItems()[textsize.MakeTextSmaller].Msg.(textsize.Message))
	smaller := s.Held()
	again.Unsubscribe()
	third := subscribe(s, got)
	defer third.Unsubscribe()
	s.Update(read(t, got, "slider Message after the menu"))
	if s.Held() != smaller {
		t.Errorf("the slider Message again after the menu gave the text size %d, want the menu's, %d", s.Held(), smaller)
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
	return w.s.Held()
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
	w := &window{s: textsize.New(), r: new(gioinput.Router), ops: new(op.Ops)}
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
