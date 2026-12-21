package textsize_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/textsize"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// sliderWidth is the slider's width in the tests.
const sliderWidth = 300

// sliderRig lays out a text size slider through frames of a router. After
// each frame it gives the slider's Messages to the State s, as the
// application's update gives them.
type sliderRig struct {
	r     *gioinput.Router
	s     *textsize.State
	sl    *textsize.Slider
	style textsize.SliderStyle
	ops   op.Ops
}

func (g *sliderRig) frame() {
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
		Constraints: layout.Exact(image.Pt(sliderWidth, 16)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      g.r.Source(),
	}
	g.sl.Layout(gtx, g.style, g.s.Current())
	g.r.Frame(&g.ops)
}

func (g *sliderRig) click(x float32) {
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 8)})
	g.frame()
	g.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, 8)})
	g.frame()
}

// knobCentres returns the x of the knob's centre at each text size: the
// symbols' widths and an 8 px gap before each come off the slider's width,
// and the 20 px knob travels the rest.
func knobCentres(t *testing.T, style textsize.SliderStyle) [tokens.TextSizeSteps]float32 {
	t.Helper()
	st := style.Style()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(sliderWidth, 16))}
	low := st.Low(gtx, color.NRGBA{A: 0xff}).Size.X
	high := st.High(gtx, color.NRGBA{A: 0xff}).Size.X
	if low <= 0 || high <= low {
		t.Fatalf("the small A is %d px wide and the large A %d px", low, high)
	}
	trackX := float32(low + 8)
	travel := float32(sliderWidth-low-8-high-8) - 20
	var cs [tokens.TextSizeSteps]float32
	for i := range cs {
		cs[i] = trackX + 10 + float32(i)*travel/float32(tokens.TextSizeSteps-1)
	}
	return cs
}

// TestTheSliderHasOneStepForEachTextSize pins the slider's range, its steps
// and its symbols: a small A at the low end and a large A at the high end,
// each the Body role's capital at the text size its end chooses.
func TestTheSliderHasOneStepForEachTextSize(t *testing.T) {
	st := textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}.Style()
	if st.Min != 0 || st.Max != float32(tokens.TextSizeSteps-1) || st.Steps != tokens.TextSizeSteps {
		t.Errorf("range %v to %v with %d steps, want 0 to %d with %d", st.Min, st.Max, st.Steps, tokens.TextSizeSteps-1, tokens.TextSizeSteps)
	}
	if st.Low == nil || st.High == nil {
		t.Fatal("the slider has no symbol at an end")
	}
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(sliderWidth, 16))}
	for _, c := range []struct {
		name string
		got  int
		size tokens.TextSize
	}{
		{"small", st.Low(gtx, color.NRGBA{A: 0xff}).Size.Y, tokens.TextSizeSmallest},
		{"large", st.High(gtx, color.NRGBA{A: 0xff}).Size.Y, tokens.TextSizeLargest},
	} {
		want := gtx.Sp(unit.Sp(tokens.DefaultTypography.Body.AtTextSize(c.size).FaceMetrics().CapHeight))
		if c.got != want {
			t.Errorf("the %s A is %d px tall, want %d: the Body role's capitals at %g pt", c.name, c.got, want, c.size.Points())
		}
	}
}

// TestASliderMoveAndAMenuItemChangeOneTextSize pins that the slider and the
// View menu's items change the one text size: a click on the slider moves
// the items' disabled states, and a menu item moves the knob.
func TestASliderMoveAndAMenuItemChangeOneTextSize(t *testing.T) {
	s, bar := bound(t)
	style := textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}
	g := &sliderRig{r: new(gioinput.Router), s: s, sl: textsize.NewSlider(), style: style}
	g.frame()
	cs := knobCentres(t, style)

	g.click(cs[tokens.TextSizeSteps-1])
	if got := s.Held(); got != tokens.TextSizeLargest {
		t.Fatalf("a click at the slider's high end gives text size %d, want %d", got, tokens.TextSizeLargest)
	}
	if got, want := states(bar), [3]bool{false, true, false}; got != want {
		t.Errorf("at the largest text size the items' disabled states are %v, want %v", got, want)
	}
	g.click(cs[0])
	if got, want := states(bar), [3]bool{false, false, true}; got != want {
		t.Errorf("at the smallest text size the items' disabled states are %v, want %v", got, want)
	}
	// Between two tick marks the knob stops at the nearer one.
	g.click(cs[1]*0.3 + cs[2]*0.7)
	if got := s.Held(); got != tokens.TextSizeAt(2) {
		t.Errorf("a click nearer the third tick mark gives text size %d, want %d", got, tokens.TextSizeAt(2))
	}

	// "Actual Size" puts the knob at the platform's text size, and "Make
	// Text Bigger" one step past it.
	plat := tokens.TextSize(0).Position()
	for _, c := range []struct {
		item int
		pos  int
	}{
		{1 + textsize.ActualSize, plat},
		{1 + textsize.MakeTextBigger, plat + 1},
	} {
		choose(s, bar.Item(c.item))
		g.frame()
		img := golden.Capture(t, image.Pt(sliderWidth, 16), func(gtx layout.Context) layout.Dimensions {
			return g.sl.Layout(gtx, style, s.Current())
		})
		// The filled part reaches the knob's centre: the accent shows just
		// before the knob and the track's rest just after it.
		p := tokens.PlatformLight
		x := int(cs[c.pos])
		if got := img.RGBAAt(x-14, 8); !same(got, p.AccentFill) {
			t.Errorf("%q: pixel (%d, 8) before the knob = %v, want the filled part %v", bar.Item(c.item).Title, x-14, got, p.AccentFill)
		}
		rest := vgcolor.Flatten(p.QuaternaryLabel, p.WindowBackground)
		if got := img.RGBAAt(x+14, 8); !same(got, rest) {
			t.Errorf("%q: pixel (%d, 8) after the knob = %v, want the track's rest %v", bar.Item(c.item).Title, x+14, got, rest)
		}
	}
}

// A move of the knob changes no text size by itself: the slider adds one
// Message that names the new text size, and only the update changes it.
func TestASliderMoveChangesNoTextSizeByItself(t *testing.T) {
	s := textsize.New()
	style := textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}
	sl := textsize.NewSlider()
	cs := knobCentres(t, style)
	r := new(gioinput.Router)
	var ops op.Ops
	msgs, restore := textsize.CollectSliderMessages()
	defer restore()
	frame := func() {
		ops.Reset()
		sl.Layout(layout.Context{
			Ops:         &ops,
			Constraints: layout.Exact(image.Pt(sliderWidth, 16)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Source:      r.Source(),
		}, style, s.Current())
		r.Frame(&ops)
	}
	frame()
	x := cs[tokens.TextSizeSteps-1]
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 8)})
	frame()
	if got := s.Held(); got != 0 {
		t.Errorf("after a press at the high end the text size is %d, want the platform's, 0", got)
	}
	if len(*msgs) != 1 {
		t.Fatalf("the press added %d Messages, want 1", len(*msgs))
	}
	if got, ok := textsize.SetsTo((*msgs)[0]); !ok || got != tokens.TextSizeLargest {
		t.Errorf("the press added a Message that sets %d (%v), want one that sets %d", got, ok, tokens.TextSizeLargest)
	}
}

// lagRig lays out a text size slider through frames of a router, and
// keeps the slider's Messages until take gives them to the State. So the
// update runs later than the frames, as a slow application update does.
type lagRig struct {
	r     *gioinput.Router
	s     *textsize.State
	sl    *textsize.Slider
	style textsize.SliderStyle
	ops   op.Ops
	held  []textsize.Message
}

func (g *lagRig) frame() {
	msgs, restore := textsize.CollectSliderMessages()
	defer restore()
	g.ops.Reset()
	g.sl.Layout(layout.Context{
		Ops:         &g.ops,
		Constraints: layout.Exact(image.Pt(sliderWidth, 16)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      g.r.Source(),
	}, g.style, g.s.Current())
	g.r.Frame(&g.ops)
	g.held = append(g.held, *msgs...)
}

// take gives the held Messages to the State, as the update does when it
// runs.
func (g *lagRig) take() {
	for _, m := range g.held {
		g.s.Update(m)
	}
	g.held = nil
}

func newLagRig(t *testing.T) (*lagRig, [tokens.TextSizeSteps]float32) {
	t.Helper()
	s := textsize.New()
	style := textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}
	g := &lagRig{r: new(gioinput.Router), s: s, sl: textsize.NewSlider(), style: style}
	g.frame()
	return g, knobCentres(t, style)
}

// While the update has not taken the slider's Messages, the knob stays
// where the user put it: a drag never draws it a step back, and the frame
// of the release draws it where the drag ended.
func TestTheKnobDoesNotGoBackWhileTheUpdateRuns(t *testing.T) {
	g, cs := newLagRig(t)
	plat := tokens.TextSize(0).Position()
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[plat], 8)})
	g.frame()
	for pos := plat + 1; pos < tokens.TextSizeSteps; pos++ {
		g.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[pos], 8)})
		g.frame()
		if got := g.sl.Knob(); got != float32(pos) {
			t.Fatalf("the frame of the drag to step %d draws the knob at %v", pos, got)
		}
		g.frame()
		if got := g.sl.Knob(); got != float32(pos) {
			t.Fatalf("the frame after the drag to step %d draws the knob at %v, want it to stay", pos, got)
		}
	}
	last := float32(tokens.TextSizeSteps - 1)
	g.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)})
	g.frame()
	if got := g.sl.Knob(); got != last {
		t.Fatalf("the frame of the release draws the knob at %v, want %v", got, last)
	}
	if got := g.s.Held(); got != 0 {
		t.Fatalf("before the update the text size is %d, want the platform's, 0", got)
	}
	// The update takes the first Message only. The knob stays at the place
	// of the last Message, which the State has not taken.
	if len(g.held) < 2 {
		t.Fatalf("the drag added %d Messages, want one for each step", len(g.held))
	}
	g.s.Update(g.held[0])
	g.held = g.held[1:]
	g.frame()
	if got := g.sl.Knob(); got != last {
		t.Fatalf("after the update took the first Message only, the knob is at %v, want %v", got, last)
	}
	g.take()
	g.frame()
	if got := g.s.Held(); got != tokens.TextSizeLargest {
		t.Errorf("after the update the text size is %d, want %d", got, tokens.TextSizeLargest)
	}
	if got := g.sl.Knob(); got != last {
		t.Errorf("after the update the knob is at %v, want %v", got, last)
	}
}

// Two arrow keys before the update runs give two steps: the second key
// steps from the place of the first key's Message, not from the State.
func TestTwoArrowKeysBeforeTheUpdateGiveTwoSteps(t *testing.T) {
	g, cs := newLagRig(t)
	plat := tokens.TextSize(0).Position()
	// A click on the knob focuses the slider and makes no Message.
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[plat], 8)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[plat], 8)})
	g.frame()
	g.take()
	for i, name := range []key.Name{key.NameRightArrow, key.NameRightArrow} {
		g.r.Queue(key.Event{Name: name, State: key.Press})
		g.frame()
		if got, want := g.sl.Knob(), float32(plat+1+i); got != want {
			t.Fatalf("the frame of arrow key %d draws the knob at %v, want %v", i+1, got, want)
		}
	}
	if len(g.held) != 2 {
		t.Fatalf("the two arrow keys added %d Messages, want 2", len(g.held))
	}
	g.take()
	g.frame()
	if got, want := g.s.Held(), tokens.TextSizeAt(plat+2); got != want {
		t.Errorf("after the update the text size is %d, want two steps up, %d", got, want)
	}
}

// After the update takes the slider's last Message, the knob follows the
// State again: a menu item that changes the text size right after the
// slider's Message moves the knob, though no frame saw the slider's text
// size in the State.
func TestTheKnobFollowsTheStateAfterTheUpdateTakesTheMessage(t *testing.T) {
	g, cs := newLagRig(t)
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)})
	g.frame()
	g.take()
	g.s.Update(g.s.MenuItems()[textsize.ActualSize].Msg.(textsize.Message))
	g.frame()
	if got, want := g.sl.Knob(), float32(tokens.TextSize(0).Position()); got != want {
		t.Errorf("after Actual Size the knob is at %v, want the platform's step %v", got, want)
	}
	// SetTo's Message moves the knob as a menu item does.
	g.s.Update(textsize.SetTo(tokens.TextSizeSmallest))
	g.frame()
	if got := g.sl.Knob(); got != 0 {
		t.Errorf("after SetTo the smallest the knob is at %v, want 0", got)
	}
}

// A Message of the slider that no update takes keeps the knob where the
// user put it only until something else changes the text size. Then the
// knob shows the State's text size again.
func TestAChangeFromElsewhereEndsTheKeptPlace(t *testing.T) {
	g, cs := newLagRig(t)
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)})
	g.frame()
	g.frame()
	if got, want := g.sl.Knob(), float32(tokens.TextSizeSteps-1); got != want {
		t.Fatalf("before any update the knob is at %v, want %v", got, want)
	}
	// The slider's Message is lost: no update takes it.
	g.held = nil
	g.s.Update(g.s.MenuItems()[textsize.MakeTextSmaller].Msg.(textsize.Message))
	g.frame()
	if got, want := g.sl.Knob(), float32(tokens.TextSize(0).Position()-1); got != want {
		t.Errorf("after Make Text Smaller the knob is at %v, want the State's step %v", got, want)
	}
}

func same(a color.RGBA, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) <= 3 && int(y)-int(x) <= 3 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

// A slider that has made no Message stands at the text size of the Value
// it draws, also at a Value that no change made, such as the kept text
// size's at launch.
func TestANewSliderStandsAtTheValueItDraws(t *testing.T) {
	for _, size := range []tokens.TextSize{tokens.TextSizeSmallest, tokens.TextSizeLargest} {
		sl := textsize.NewSlider()
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Constraints: layout.Exact(image.Pt(sliderWidth, 16)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Source:      new(gioinput.Router).Source(),
		}
		sl.Layout(gtx, textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}, textsize.ValueOf(size))
		if got, want := sl.Knob(), float32(size.Position()); got != want {
			t.Errorf("a new slider at the Value of text size %d stands at step %v, want %v", size, got, want)
		}
	}
}

// A menu item's Message and the slider's Message meet in the application's
// merge, and the update takes them in the order that the merge gives. When
// the menu's comes first, the frame between the two updates draws the knob
// at the menu's text size: the State holds that text size then. The frame
// after the slider's Message draws the knob where the user put it again.
// The last Message that the update takes sets the text size.
func TestAMenuItemAndTheSliderCloseTogether(t *testing.T) {
	last := float32(tokens.TextSizeSteps - 1)
	bigger := float32(tokens.TextSize(0).Bigger().Position())

	t.Run("the menu's Message first", func(t *testing.T) {
		g, cs := newLagRig(t)
		g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)})
		g.frame()
		g.s.Update(g.s.MenuItems()[textsize.MakeTextBigger].Msg.(textsize.Message))
		g.frame()
		if got := g.sl.Knob(); got != bigger {
			t.Errorf("between the two updates the knob is at %v, want the menu's step %v", got, bigger)
		}
		g.take()
		g.frame()
		if got := g.sl.Knob(); got != last {
			t.Errorf("after the slider's Message the knob is at %v, want %v", got, last)
		}
		if got := g.s.Held(); got != tokens.TextSizeLargest {
			t.Errorf("the text size is %d, want the slider's, %d", got, tokens.TextSizeLargest)
		}
	})

	t.Run("the slider's Message first", func(t *testing.T) {
		g, cs := newLagRig(t)
		g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(cs[tokens.TextSizeSteps-1], 8)})
		g.frame()
		g.take()
		g.frame()
		if got := g.sl.Knob(); got != last {
			t.Errorf("between the two updates the knob is at %v, want %v", got, last)
		}
		g.s.Update(g.s.MenuItems()[textsize.MakeTextSmaller].Msg.(textsize.Message))
		g.frame()
		if got, want := g.sl.Knob(), last-1; got != want {
			t.Errorf("after the menu's Message the knob is at %v, want the menu's step %v", got, want)
		}
	})
}
