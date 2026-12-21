package textsize_test

import (
	"testing"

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

// The menu bar holds the items after one item of the application's own, as an
// application declares them.
func bound(t *testing.T) (*textsize.State, *desktop.MenuBar) {
	t.Helper()
	w := mvu.NewWindow(app.Title("text size test"))
	s := textsize.New()
	own := []desktop.MenuItem{{Menu: "File", Title: "New Note", Key: "n", Msg: struct{}{}}}
	bar := desktop.NewMenuBar(w, append(own, s.MenuItems()...)...)
	s.Bind(bar, len(own))
	return s, bar
}

func choose(s *textsize.State, it desktop.MenuItem) {
	s.Update(it.Msg.(textsize.Message))
}

func states(bar *desktop.MenuBar) [3]bool {
	var off [3]bool
	for i := range off {
		off[i] = bar.Item(1 + i).Disabled
	}
	return off
}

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

// Its keys are read through a real input.Router. The frame gives each key's
// Message to the State, as the application's update gives it.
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

// Cmd-= without Shift is UNMEASURED on the platform.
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
