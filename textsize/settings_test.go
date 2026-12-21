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
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// rowSize is the size of the text size's row in the Settings window, in dp:
// the window's 400 less two 20 dp margins and the group's two 16 dp
// paddings wide, and 40 dp tall.
var rowSize = image.Pt(328, 40)

// The slider runs from x 88 to the row's end. Its ends hold the symbols.
const (
	rowHighX = 306
	rowLowX  = 106
	rowY     = 20
)

// The content gives a new value for each Value of the stream, so the
// window gets a new frame at each change of the text size. A Message that
// changes nothing gives no new value.
func TestTheSettingsContentFollowsTheStream(t *testing.T) {
	s := textsize.New()
	contents := make(chan layout.Widget, 8)
	sub := s.SettingsContent(rx.Of(theme.Default())).Subscribe(rx.GoroutineContext(), func(w layout.Widget, _ error, done bool) {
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
			t.Fatalf("%s: the content gave no value within five seconds", what)
		}
	}
	next("the first frame")
	s.Update(textsize.SetTo(tokens.TextSizeLargest))
	next("a change of the text size")
	s.Update(textsize.SetTo(tokens.TextSizeLargest))
	select {
	case <-contents:
		t.Error("a Message that changes nothing gave the content a new value")
	case <-time.After(100 * time.Millisecond):
	}
}

// The content reports the row's height and does not fill the height of its
// constraints, as a content of a Settings group must.
func TestTheSettingsContentReportsTheRowsHeight(t *testing.T) {
	s := textsize.New()
	w, err := s.SettingsContent(rx.Of(theme.Default())).First()
	if err != nil {
		t.Fatalf("the content gave no value: %v", err)
	}
	var ops op.Ops
	dims := w(layout.Context{
		Ops:         &ops,
		Constraints: layout.Constraints{Min: image.Pt(rowSize.X, 0), Max: image.Pt(rowSize.X, 4000)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      new(gioinput.Router).Source(),
	})
	if dims.Size != rowSize {
		t.Errorf("the content reports %v, want the row's %v", dims.Size, rowSize)
	}
}

// settingsRig lays out the text size's row through frames of a
// router. After each frame it gives the slider's Messages to the State, as
// the application's update gives them.
type settingsRig struct {
	r   *gioinput.Router
	s   *textsize.State
	sl  *textsize.Slider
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
		Constraints: layout.Exact(rowSize),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      g.r.Source(),
	}
	g.s.LayoutRow(gtx, g.sl, tokens.DefaultTypography.DeterministicShaper(), tokens.PlatformLight)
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
	g := &settingsRig{r: new(gioinput.Router), s: s, sl: textsize.NewSlider()}
	g.frame()

	g.click(rowHighX, rowY)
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
	g.click(rowLowX, rowY)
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
	g := &settingsRig{r: new(gioinput.Router), s: first, sl: textsize.NewSlider()}
	g.frame()
	g.click(rowHighX, rowY)
	if got := first.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("a click at the slider's high end gives text size %d, want %d", got, tokens.TextSizeLargest)
	}

	next := textsize.New()
	next.KeepIn(path)
	if got := next.Held(); got != tokens.TextSizeLargest {
		t.Errorf("the next launch starts at text size %d, want %d", got, tokens.TextSizeLargest)
	}
}

// drawRow draws the row as the Settings window's group holds it: on the
// window's fill, with no fill in the frame.
func drawRow(s *textsize.State, p tokens.PlatformColors) func(gtx layout.Context) layout.Dimensions {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, p.WindowBackground, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return s.LayoutRow(gtx, textsize.NewSlider(), tokens.DefaultTypography.DeterministicShaper(), p)
	}
}

// Goldens of the text size's row in light and in dark, at the platform's
// text size.
func TestSettingsRowGolden(t *testing.T) {
	for _, c := range []struct {
		name string
		p    tokens.PlatformColors
	}{
		{"settings-row-light", tokens.PlatformLight},
		{"settings-row-dark", tokens.PlatformDark},
	} {
		golden.Render(t, c.name, rowSize, drawRow(textsize.New(), c.p))
	}
}

// Nothing in the row follows the text size: at the largest text size the
// row draws the same text and the same symbols, and only the knob moves.
func TestNothingInSettingsFollowsTheTextSize(t *testing.T) {
	draw := func(size tokens.TextSize) *image.RGBA {
		s := textsize.New()
		s.Update(textsize.SetTo(size))
		return golden.Capture(t, rowSize, drawRow(s, tokens.PlatformLight))
	}
	a, b := draw(0), draw(tokens.TextSizeLargest)
	// The label stands left of the slider's start at x 88.
	label := image.Rect(0, 0, 88, rowSize.Y)
	for y := label.Min.Y; y < label.Max.Y; y++ {
		for x := label.Min.X; x < label.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				t.Fatalf("pixel (%d, %d) left of the slider differs at the largest text size", x, y)
			}
		}
	}
}
