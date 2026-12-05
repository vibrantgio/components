package slider_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/slider"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// at2x draws a 200 pt slider of 7 steps at 2x where the offscreen program
// puts it: 8 pt in from the left and its 16 pt box 12 pt down, in a 216 ×
// 40 pt holder of the window's fill. The pixel numbers below are the
// program's own, in "What the platform's slider draws offscreen".
func at2x(t *testing.T, p tokens.PlatformColors, steps int, value float32, disabled bool) *image.RGBA {
	t.Helper()
	st := slider.Style{Min: 0, Max: 6, Steps: steps, Disabled: disabled, Platform: p}
	s := slider.State{Value: value}
	return golden.Capture(t, image.Pt(432, 80), func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, p.WindowBackground)
		gtx.Metric = unit.Metric{PxPerDp: 2, PxPerSp: 2}
		defer op.Offset(image.Pt(16, 24)).Push(gtx.Ops).Pop()
		gtx.Constraints = layout.Exact(image.Pt(400, 32))
		return st.Layout(gtx, &s)
	})
}

func grey(v uint8) color.NRGBA { return color.NRGBA{R: v, G: v, B: v, A: 0xff} }

func at(img *image.RGBA, x, y int) color.NRGBA {
	c := img.RGBAAt(x, y)
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func within(a, b color.NRGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

// TestTheSliderLandsTheOffscreenReadings pins the slider's parts to the
// offscreen program's bytes at 2x: the track's rows and its rest, the
// knob's columns and fill, the tick marks, the tick mark the knob covers,
// and the disabled filled part. The filled part is AccentFill, which the
// window captures read for the checked box.
func TestTheSliderLandsTheOffscreenReadings(t *testing.T) {
	for _, c := range []struct {
		name                     string
		p                        tokens.PlatformColors
		rest, tick, onKnob       color.NRGBA
		filledOff, knob, tickOff color.NRGBA
	}{
		{"light", tokens.PlatformLight, grey(0xe6), grey(0xbd), grey(0xff), grey(0xe1), grey(0xff), grey(0xe6)},
		{"dark", tokens.PlatformDark, grey(0x34), grey(0x56), grey(0xe6), grey(0x39), grey(0xdd), grey(0x34)},
	} {
		img := at2x(t, c.p, 7, 3, false)
		for _, y := range []int{34, 45} {
			if got := at(img, 300, y); got != c.rest {
				t.Errorf("%s: the track's rest at (300, %d) = %v, want %v", c.name, y, got, c.rest)
			}
		}
		for _, y := range []int{33, 46} {
			if got := at(img, 300, y); got != c.p.WindowBackground {
				t.Errorf("%s: (300, %d) = %v, want the window's fill outside the track's rows 34-45", c.name, y, got)
			}
		}
		if got := at(img, 116, 40); got != c.p.AccentFill {
			t.Errorf("%s: the filled part = %v, want AccentFill %v", c.name, got, c.p.AccentFill)
		}
		for _, x := range []int{198, 216, 233} {
			if got := at(img, x, 40); got != c.knob {
				t.Errorf("%s: the knob at (%d, 40) = %v, want %v over columns 197-234", c.name, x, got, c.knob)
			}
		}
		for _, x := range []int{35, 36, 95, 396} {
			if got := at(img, x, 54); got != c.tick {
				t.Errorf("%s: a tick mark at (%d, 54) = %v, want %v", c.name, x, got, c.tick)
			}
		}
		if got := at(img, 36, 50); got != c.p.WindowBackground {
			t.Errorf("%s: (36, 50) = %v, want the window's fill between the track and the tick mark", c.name, got)
		}
		for _, x := range []int{215, 216} {
			if got := at(img, x, 54); got != c.onKnob {
				t.Errorf("%s: the tick mark under the knob at (%d, 54) = %v, want %v", c.name, x, got, c.onKnob)
			}
		}

		off := at2x(t, c.p, 7, 3, true)
		if got := at(off, 116, 40); got != c.filledOff {
			t.Errorf("%s: the disabled filled part = %v, want %v", c.name, got, c.filledOff)
		}
		if got := at(off, 36, 54); got != c.tickOff {
			t.Errorf("%s: a disabled tick mark = %v, want %v", c.name, got, c.tickOff)
		}
		want := vgcolor.Flatten(vgcolor.Fade(c.knob, tokens.DisabledCoverage), c.p.WindowBackground)
		if got := at(off, 216, 40); got != want {
			t.Errorf("%s: the disabled knob = %v, want the knob at DisabledCoverage %v", c.name, got, want)
		}

		// Without steps the slider draws no tick marks and no dot on the
		// knob.
		bare := at2x(t, c.p, 0, 0.5, false)
		if got := at(bare, 36, 54); got != c.p.WindowBackground {
			t.Errorf("%s: a slider without steps draws %v at a tick mark's place", c.name, got)
		}
	}
}

// TestTheKnobsShadowFollowsTheReading pins the knob's shadow to the
// offscreen program's column through the knob's centre: within 3 of 255,
// the fitted ramp's worst miss over its 208 samples. The fit leaves out
// the row next to the knob, so the test allows 6 of 255 there: the worst
// miss over 224 pixels, that row and column included, is 6.0.
func TestTheKnobsShadowFollowsTheReading(t *testing.T) {
	for _, c := range []struct {
		name         string
		p            tokens.PlatformColors
		above, below []uint8
	}{
		// Column 216, the rows from the knob's top edge up and from its
		// bottom edge down.
		{"light", tokens.PlatformLight,
			[]uint8{0xee, 0xf1, 0xf4, 0xf6, 0xf9, 0xfb, 0xfc, 0xfd, 0xfe, 0xff},
			[]uint8{0xf9, 0xfb, 0xfc, 0xfd, 0xfe, 0xff}},
		{"dark", tokens.PlatformDark,
			[]uint8{0x1e, 0x1e, 0x1e},
			[]uint8{0x1b, 0x1b, 0x1c, 0x1c, 0x1d, 0x1d, 0x1d, 0x1d, 0x1d, 0x1e}},
	} {
		img := at2x(t, c.p, 0, 3, false)
		for i, v := range c.above {
			if got := at(img, 216, 23-i); !within(got, grey(v), tolerance(i)) {
				t.Errorf("%s: %d px above the knob = %v, the reading %v", c.name, i+1, got, grey(v))
			}
		}
		for i, v := range c.below {
			if got := at(img, 216, 56+i); !within(got, grey(v), tolerance(i)) {
				t.Errorf("%s: %d px below the knob = %v, the reading %v", c.name, i+1, got, grey(v))
			}
		}
	}
}

// TestTheSliderIsSixteenPointsTall pins the slider's height with and
// without steps, and its width at the constraints'.
func TestTheSliderIsSixteenPointsTall(t *testing.T) {
	for _, steps := range []int{0, 7} {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(200, 50))}
		s := slider.State{}
		dims := slider.Style{Min: 0, Max: 6, Steps: steps, Platform: tokens.PlatformLight}.Layout(gtx, &s)
		if dims.Size != image.Pt(200, 16) {
			t.Errorf("%d steps: the slider is %v, want 200 × 16", steps, dims.Size)
		}
	}
}

// tolerance is the miss allowed i px past the knob's edge.
func tolerance(i int) int {
	if i == 0 {
		return 6
	}
	return 3
}
