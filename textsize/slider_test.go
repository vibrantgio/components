package textsize_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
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
	g.sl.Layout(gtx, g.style)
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
	st := textsize.SliderStyle{Platform: tokens.PlatformLight}.Style()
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
	g := &sliderRig{r: new(gioinput.Router), s: s, sl: textsize.NewSlider(s), style: style}
	g.frame()
	cs := knobCentres(t, style)

	g.click(cs[tokens.TextSizeSteps-1])
	if got := s.TextSize(); got != tokens.TextSizeLargest {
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
	if got := s.TextSize(); got != tokens.TextSizeAt(2) {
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
			return g.sl.Layout(gtx, style)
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
	s := textsize.New(nil)
	style := textsize.SliderStyle{Platform: tokens.PlatformLight, Shaper: tokens.DefaultTypography.DeterministicShaper()}
	sl := textsize.NewSlider(s)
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
		}, style)
		r.Frame(&ops)
	}
	frame()
	x := cs[tokens.TextSizeSteps-1]
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 8)})
	frame()
	if got := s.TextSize(); got != 0 {
		t.Errorf("after a press at the high end the text size is %d, want the platform's, 0", got)
	}
	if want := []textsize.Message{textsize.SetMessage(tokens.TextSizeLargest)}; len(*msgs) != 1 || (*msgs)[0] != want[0] {
		t.Errorf("the press added %v, want %v", *msgs, want)
	}
}

func same(a color.RGBA, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) <= 3 && int(y)-int(x) <= 3 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}
