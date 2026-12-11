package textsize_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/op"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/theme/tokens"
)

// A new State that keeps the same file has the choice of the last launch,
// and the bound items follow it.
func TestTheChoiceIsTheSameAfterANewLaunch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "textsize.json")

	first := textsize.New()
	first.KeepIn(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Keep with no file wrote the file (stat: %v), want no write before a change", err)
	}
	items := first.MenuItems()
	choose(first, items[textsize.MakeTextBigger])
	choose(first, items[textsize.MakeTextBigger])
	if got := first.Held(); got != 2 {
		t.Fatalf("after two steps bigger the text size is %d, want 2", got)
	}

	second := textsize.New()
	second.KeepIn(path)
	if got := second.Held(); got != 2 {
		t.Fatalf("the new launch has the text size %d, want the kept 2", got)
	}
	if off := second.MenuItems(); off[textsize.ActualSize].Disabled {
		t.Error("after the new launch Actual Size is disabled, want it enabled away from the platform's text size")
	}

	// SetTo, the keys and the menu write the same file, and the
	// file ends with the last change.
	second.Update(textsize.SetTo(tokens.TextSizeSmallest))
	w := &window{s: second, r: new(gioinput.Router), ops: new(op.Ops)}
	w.frame()
	w.press("=", key.ModShortcut)
	third := textsize.New()
	third.KeepIn(path)
	if got, want := third.Held(), tokens.TextSizeSmallest+1; got != want {
		t.Errorf("after SetTo the smallest and one key step bigger the next launch has %d, want %d", got, want)
	}
}

// A damaged file gives the platform's text size, and a kept value outside
// the range gives the nearest end.
func TestAKeptValueIsClampedAndADamagedFileIsIgnored(t *testing.T) {
	dir := t.TempDir()
	damaged := filepath.Join(dir, "damaged.json")
	if err := os.WriteFile(damaged, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := textsize.New()
	s.KeepIn(damaged)
	if got := s.Held(); got != 0 {
		t.Errorf("a damaged file gives the text size %d, want the platform's, 0", got)
	}

	far := filepath.Join(dir, "far.json")
	if err := os.WriteFile(far, []byte(`{"textSize": 40}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s = textsize.New()
	s.KeepIn(far)
	if got := s.Held(); got != tokens.TextSizeLargest {
		t.Errorf("a kept 40 gives the text size %d, want the largest, %d", got, tokens.TextSizeLargest)
	}
}

// Keep needs the application's name.
func TestKeepNeedsAnApplicationName(t *testing.T) {
	if err := textsize.New().Keep(""); err == nil {
		t.Error("Keep with an empty name gave no error")
	}
}

// A change from the menu, from SetTo's Message and from a key gives one
// new Value to the stream, which each window combines into its layer. A
// Message that changes nothing gives no Value. KeepIn at launch gives the
// kept text size to the stream before any window subscribes, so the first
// Value that a window gets is the kept one.
func TestEachChangeGivesOneValueToTheStream(t *testing.T) {
	s := textsize.New()
	kept := filepath.Join(t.TempDir(), "textsize.json")
	if err := os.WriteFile(kept, []byte(`{"textSize": -2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.KeepIn(kept)

	values := make(chan textsize.Value, 16)
	sub := s.Values().Subscribe(rx.GoroutineContext(), func(v textsize.Value, _ error, done bool) {
		if !done {
			values <- v
		}
	})
	defer sub.Unsubscribe()
	next := func(what string, want tokens.TextSize) {
		t.Helper()
		select {
		case v := <-values:
			if v.TextSize() != want {
				t.Fatalf("%s: the stream gave text size %d, want %d", what, v.TextSize(), want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the stream gave no Value within five seconds, want text size %d", what, want)
		}
	}
	next("the first Value", -2)

	choose(s, s.MenuItems()[textsize.MakeTextBigger])
	next("Make Text Bigger", -1)
	s.Update(textsize.SetTo(tokens.TextSizeLargest))
	next("SetTo's Message", tokens.TextSizeLargest)
	w := &window{s: s, r: new(gioinput.Router), ops: new(op.Ops)}
	w.frame()
	w.press("-", key.ModShortcut)
	next("Cmd-minus", tokens.TextSizeLargest-1)

	s.Update(textsize.SetTo(s.Held()))
	select {
	case v := <-values:
		t.Errorf("SetTo's Message that changes nothing gave a Value with text size %d, want none", v.TextSize())
	case <-time.After(100 * time.Millisecond):
	}
}
