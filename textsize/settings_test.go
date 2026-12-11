package textsize_test

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/mvu/desktop"
	"github.com/vibrantgio/theme/tokens"
)

// The Settings item is the application menu's "Settings…" with Cmd-comma.
func TestTheSettingsItemIsTheApplicationMenusSettings(t *testing.T) {
	it := textsize.New().SettingsItem()
	if _, ok := it.Msg.(textsize.Message); it.Menu != desktop.ApplicationMenu || it.Title != desktop.SettingsTitle || it.Key != "," || !ok {
		t.Errorf("the item is %q > %q with key %q, want %q > %q with key \",\" and a textsize.Message",
			it.Menu, it.Title, it.Key, desktop.ApplicationMenu, desktop.SettingsTitle)
	}
	if textsize.SettingsTitle != "Settings" {
		t.Errorf("the window's title is %q, want \"Settings\"", textsize.SettingsTitle)
	}
}

// awaitWindow returns the next window whose run starts.
func awaitWindow(t *testing.T, opened chan *mvu.Window) *mvu.Window {
	t.Helper()
	select {
	case w := <-opened:
		return w
	case <-time.After(5 * time.Second):
		t.Fatal("no Settings window opened")
		return nil
	}
}

// The item opens one Settings window. A second Cmd-comma, from the same
// item or from another, opens no second window: it brings the open one to
// the front. After the user closes it, the item opens a new window.
func TestTheSettingsItemOpensOneWindow(t *testing.T) {
	opened, closeWindow, restore := textsize.FakeSettings()
	defer restore()
	s := textsize.New()
	choose(s, s.SettingsItem())
	w := awaitWindow(t, opened)
	if got := s.SettingsWindow(); got != w {
		t.Fatalf("the open window is %p, want the one that opened, %p", got, w)
	}
	choose(s, s.SettingsItem())
	choose(s, s.SettingsItem())
	select {
	case second := <-opened:
		t.Fatalf("a second Cmd-comma opened a second window %p", second)
	case <-time.After(100 * time.Millisecond):
	}
	if got := s.SettingsWindow(); got != w {
		t.Errorf("after a second Cmd-comma the open window is %p, want %p", got, w)
	}

	closeWindow(w)
	deadline := time.Now().Add(5 * time.Second)
	for s.SettingsWindow() != nil {
		if time.Now().After(deadline) {
			t.Fatal("the closed window is still the open one")
		}
		time.Sleep(time.Millisecond)
	}
	choose(s, s.SettingsItem())
	if next := awaitWindow(t, opened); next == w {
		t.Error("after the close the item opened the closed window again")
	} else {
		closeWindow(next)
	}
}

// The Settings window's layer gives a new content for each Value of the
// stream, so the window gets a new frame at each change of the text size.
// A Message that changes nothing gives no new content.
func TestTheSettingsLayerFollowsTheStream(t *testing.T) {
	defer textsize.StaticSettingsTheme()()
	s := textsize.New()
	contents := make(chan layout.Widget, 8)
	sub := s.SettingsLayer().Subscribe(rx.GoroutineContext(), func(w layout.Widget, _ error, done bool) {
		if !done {
			contents <- w
		}
	})
	defer sub.Unsubscribe()
	next := func(what string) {
		t.Helper()
		select {
		case <-contents:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the layer gave no content within five seconds", what)
		}
	}
	next("the first frame")
	s.Update(textsize.SetTo(tokens.TextSizeLargest))
	next("a change of the text size")
	s.Update(textsize.SetTo(tokens.TextSizeLargest))
	select {
	case <-contents:
		t.Error("a Message that changes nothing gave the layer a new content")
	case <-time.After(100 * time.Millisecond):
	}
}

// settingsRig lays out the Settings window's content through frames of a
// router. After each frame it gives the slider's Messages to the State, as
// the application's update gives them.
type settingsRig struct {
	r   *gioinput.Router
	s   *textsize.State
	ops op.Ops
}

func (g *settingsRig) frame() {
	msgs, restore := textsize.CollectSliderMessages()
	defer restore()
	defer func() {
		for _, m := range *msgs {
			g.s.Update(m)
		}
	}()
	g.ops.Reset()
	gtx := layout.Context{
		Ops:         &g.ops,
		Constraints: layout.Exact(textsize.SettingsSize),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      g.r.Source(),
	}
	g.s.LayoutSettings(gtx, tokens.DefaultTypography.DeterministicShaper(), tokens.PlatformLight)
	g.r.Frame(&g.ops)
}

func (g *settingsRig) click(x, y float32) {
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)})
	g.frame()
	g.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, y)})
	g.frame()
}

// The slider in the Settings window and the View menu's items change the
// same text size: a click on the slider moves the items' disabled states,
// and an item moves the knob.
func TestTheSettingsSliderAndTheMenuItemsChangeOneTextSize(t *testing.T) {
	s, bar := bound(t)
	g := &settingsRig{r: new(gioinput.Router), s: s}
	g.frame()

	// The row is 40 px tall below a 20 px margin, and the slider ends 12 px
	// before the box's end, at 368. Its ends hold the symbols.
	const y = 40
	g.click(346, y)
	if got := s.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("a click at the slider's high end gives text size %d, want %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("at the largest text size the items' disabled states are %v, want %v", got, want)
	}
	choose(s, bar.Item(1+textsize.ActualSize))
	if got := s.Held(); !got.IsPlatform() {
		t.Errorf("\"Actual Size\" gives text size %d, want the platform's", got)
	}
	choose(s, bar.Item(1+textsize.MakeTextSmaller))
	g.frame()
	before := s.Held()
	g.click(146, y)
	if got := s.Held(); got != tokens.TextSizeSmallest {
		t.Errorf("after \"Make Text Smaller\" gave %d, a click at the slider's low end gives %d, want %d", before, got, tokens.TextSizeSmallest)
	}
}

// The choice in the Settings window is the same after a new launch: a new
// State that keeps the same file starts at the text size the slider chose.
func TestTheSettingsChoiceIsKeptForTheNextLaunch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "textsize.json")
	first := textsize.New()
	first.KeepIn(path)
	g := &settingsRig{r: new(gioinput.Router), s: first}
	g.frame()
	g.click(346, 40)
	if got := first.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("a click at the slider's high end gives text size %d, want %d", got, tokens.TextSizeLargest)
	}

	next := textsize.New()
	next.KeepIn(path)
	if got := next.Held(); got != tokens.TextSizeLargest {
		t.Errorf("the next launch starts at text size %d, want %d", got, tokens.TextSizeLargest)
	}
}

// Goldens of the Settings window's content in light and in dark, at the
// platform's text size.
func TestSettingsWindowGolden(t *testing.T) {
	for _, c := range []struct {
		name string
		p    tokens.PlatformColors
	}{
		{"settings-light", tokens.PlatformLight},
		{"settings-dark", tokens.PlatformDark},
	} {
		s := textsize.New()
		golden.Render(t, c.name, textsize.SettingsSize, func(gtx layout.Context) layout.Dimensions {
			return s.LayoutSettings(gtx, tokens.DefaultTypography.DeterministicShaper(), c.p)
		})
	}
}

// Nothing in the Settings window follows the text size: at the largest
// text size the window draws the same label and the same symbols, and only
// the knob moves.
func TestNothingInSettingsFollowsTheTextSize(t *testing.T) {
	draw := func(size tokens.TextSize) *image.RGBA {
		s := textsize.New()
		s.Update(textsize.SetTo(size))
		return golden.Capture(t, textsize.SettingsSize, func(gtx layout.Context) layout.Dimensions {
			return s.LayoutSettings(gtx, tokens.DefaultTypography.DeterministicShaper(), tokens.PlatformLight)
		})
	}
	a, b := draw(0), draw(tokens.TextSizeLargest)
	// The label stands left of the slider's start at x 128.
	label := image.Rect(0, 0, 128, textsize.SettingsSize.Y)
	for y := label.Min.Y; y < label.Max.Y; y++ {
		for x := label.Min.X; x < label.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				t.Fatalf("pixel (%d, %d) left of the slider differs at the largest text size", x, y)
			}
		}
	}
}
