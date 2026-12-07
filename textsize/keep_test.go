package textsize_test

import (
	"os"
	"path/filepath"
	"testing"

	"gioui.org/app"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/op"

	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// A new State that keeps the same file has the choice of the last launch,
// and the bound items follow it.
func TestTheChoiceIsTheSameAfterANewLaunch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "textsize.json")

	first := textsize.New(nil)
	first.KeepIn(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Keep with no file wrote the file (stat: %v), want no write before a change", err)
	}
	items := first.MenuItems()
	choose(first, items[textsize.MakeTextBigger])
	choose(first, items[textsize.MakeTextBigger])
	if got := first.TextSize(); got != 2 {
		t.Fatalf("after two steps bigger the text size is %d, want 2", got)
	}

	second := textsize.New(nil)
	second.KeepIn(path)
	if got := second.TextSize(); got != 2 {
		t.Fatalf("the new launch has the text size %d, want the kept 2", got)
	}
	if off := second.MenuItems(); off[textsize.ActualSize].Disabled {
		t.Error("after the new launch Actual Size is disabled, want it enabled away from the platform's text size")
	}

	// The slider, the keys and the menu write the same file, and the
	// file ends with the last change.
	second.Update(textsize.SetMessage(tokens.TextSizeSmallest))
	w := &window{s: second, r: new(gioinput.Router), ops: new(op.Ops)}
	w.frame()
	w.press("=", key.ModShortcut)
	third := textsize.New(nil)
	third.KeepIn(path)
	if got, want := third.TextSize(), tokens.TextSizeSmallest+1; got != want {
		t.Errorf("after the slider's smallest and one key step bigger the next launch has %d, want %d", got, want)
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
	s := textsize.New(nil)
	s.KeepIn(damaged)
	if got := s.TextSize(); got != 0 {
		t.Errorf("a damaged file gives the text size %d, want the platform's, 0", got)
	}

	far := filepath.Join(dir, "far.json")
	if err := os.WriteFile(far, []byte(`{"textSize": 40}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s = textsize.New(nil)
	s.KeepIn(far)
	if got := s.TextSize(); got != tokens.TextSizeLargest {
		t.Errorf("a kept 40 gives the text size %d, want the largest, %d", got, tokens.TextSizeLargest)
	}
}

// Keep needs the application's name.
func TestKeepNeedsAnApplicationName(t *testing.T) {
	if err := textsize.New(nil).Keep(""); err == nil {
		t.Error("Keep with an empty name gave no error")
	}
}

// A change from the menu, from the slider's Message and from a key gives a
// new frame to the window given to New and to each added window. A removed
// window gets no more frames. KeepIn at launch asks no window to draw
// again: the first frame draws the kept text size.
func TestAChangeRedrawsEveryWindowThatShowsTheTextSize(t *testing.T) {
	frames, restore := textsize.CountFrames()
	defer restore()

	main := mvu.NewWindow(app.Title("text size test: main"))
	settings := mvu.NewWindow(app.Title("text size test: settings"))
	s := textsize.New(main)
	remove := s.AddWindow(settings)

	kept := filepath.Join(t.TempDir(), "textsize.json")
	if err := os.WriteFile(kept, []byte(`{"textSize": -2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.KeepIn(kept)
	if got := s.TextSize(); got != -2 {
		t.Fatalf("KeepIn gives the text size %d, want the kept -2", got)
	}
	if frames[main] != 0 || frames[settings] != 0 {
		t.Fatalf("KeepIn gave frames: main %d, Settings %d, want none", frames[main], frames[settings])
	}

	choose(s, s.MenuItems()[textsize.MakeTextBigger])
	s.Update(textsize.SetMessage(tokens.TextSizeLargest))
	w := &window{s: s, r: new(gioinput.Router), ops: new(op.Ops)}
	w.frame()
	w.press("-", key.ModShortcut)
	if frames[main] != 3 || frames[settings] != 3 {
		t.Fatalf("after a menu item, the slider's Message and a key: main got %d frames and Settings %d, want 3 each", frames[main], frames[settings])
	}

	s.Update(textsize.SetMessage(s.TextSize()))
	if frames[main] != 3 || frames[settings] != 3 {
		t.Errorf("a slider's Message that changes nothing gave frames: main %d, Settings %d, want 3 each", frames[main], frames[settings])
	}

	remove()
	remove()
	choose(s, s.MenuItems()[textsize.ActualSize])
	if frames[main] != 4 || frames[settings] != 3 {
		t.Errorf("after the removal: main got %d frames and Settings %d, want 4 and 3", frames[main], frames[settings])
	}
}
