package slider_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/slider"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// box is a symbol that fills a w × h box in its foreground.
func box(w, h int) slider.Symbol {
	return func(gtx layout.Context, col color.NRGBA) layout.Dimensions {
		paint.FillShape(gtx.Ops, col, clip.Rect{Max: image.Pt(w, h)}.Op())
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// The symbols' widths and an 8 px gap before each come off the track's
// width: a 12 px low symbol and a 20 px high symbol leave a 152 px track of
// the 200 px slider, from x 20 to x 172.
const (
	lowW, highW = 12, 20
	trackX      = lowW + 8
	trackW      = width - lowW - 8 - highW - 8
)

// symbolCentre is the x of the knob's centre at value v of a 0 to 1 range
// on the slider with the two symbols.
func symbolCentre(v float32) float32 { return trackX + 10 + v*(trackW-20) }

func withSymbols(st slider.Style) slider.Style {
	st.Low, st.High = box(lowW, 10), box(highW, 10)
	return st
}

// TestThePointerActsOnTheTrackBesideTheSymbols pins the knob's travel on a
// slider with symbols: a press at either end of the narrower track gives
// that end, a press in the middle gives the middle step, and a press on a
// symbol moves nothing.
func TestThePointerActsOnTheTrackBesideTheSymbols(t *testing.T) {
	g := newRig(t, withSymbols(stepped(7)), 3)
	for _, c := range []struct {
		x    float32
		want float32
	}{
		{symbolCentre(0), 0},
		{symbolCentre(1), 6},
		{symbolCentre(0.5), 3},
		{symbolCentre(2.0 / 6), 2},
		{trackX, 0},
		{trackX + trackW - 1, 6},
	} {
		g.pointer(pointer.Press, c.x)
		g.pointer(pointer.Release, c.x)
		if g.s.Value != c.want {
			t.Errorf("a click at x %v gives %v, want %v", c.x, g.s.Value, c.want)
		}
	}
	g.s.Value = 3
	for _, x := range []float32{lowW / 2, width - highW/2} {
		g.pointer(pointer.Press, x)
		g.pointer(pointer.Release, x)
		if g.s.Value != 3 {
			t.Errorf("a click on a symbol at x %v moved the knob to %v", x, g.s.Value)
		}
	}
}

// TestTheSymbolsStandBesideTheTrack pins the place and the colour of the
// symbols, and the tick marks on the narrower track: the low symbol at the
// slider's start, the high symbol at its end, each centred on the track's
// centre line, and a tick mark at each of the knob's centre positions.
func TestTheSymbolsStandBesideTheTrack(t *testing.T) {
	for _, c := range []struct {
		name     string
		p        tokens.PlatformColors
		disabled bool
		fg       color.NRGBA
	}{
		{"light", tokens.PlatformLight, false, vgcolor.Flatten(tokens.PlatformLight.Label, tokens.PlatformLight.WindowBackground)},
		{"dark", tokens.PlatformDark, false, vgcolor.Flatten(tokens.PlatformDark.Label, tokens.PlatformDark.WindowBackground)},
		{"light disabled", tokens.PlatformLight, true, vgcolor.Flatten(tokens.PlatformLight.DisabledControlText, tokens.PlatformLight.WindowBackground)},
		{"dark disabled", tokens.PlatformDark, true, vgcolor.Flatten(tokens.PlatformDark.DisabledControlText, tokens.PlatformDark.WindowBackground)},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := withSymbols(slider.Style{Min: 0, Max: 6, Steps: 7, Disabled: c.disabled, Platform: c.p})
			s := slider.State{Value: 3}
			var dims layout.Dimensions
			img := golden.Capture(t, image.Pt(width, 16), func(gtx layout.Context) layout.Dimensions {
				paint.Fill(gtx.Ops, c.p.WindowBackground)
				dims = st.Layout(gtx, &s)
				return dims
			})
			if dims.Size != image.Pt(width, 16) {
				t.Errorf("the slider is %v, want %d × 16", dims.Size, width)
			}
			// The track's centre line is y 8, so each 10 px box covers
			// y 3 to 12.
			for _, pt := range []image.Point{{0, 3}, {lowW - 1, 12}, {width - highW, 3}, {width - 1, 12}} {
				if got := at(img, pt.X, pt.Y); !within(got, c.fg, 0) {
					t.Errorf("symbol pixel %v = %v, want %v", pt, got, c.fg)
				}
			}
			for _, pt := range []image.Point{{0, 2}, {lowW, 8}, {lowW + 7, 8}, {width - highW - 1, 8}, {width - 1, 13}} {
				if got := at(img, pt.X, pt.Y); within(got, c.fg, 8) {
					t.Errorf("pixel %v outside the symbols = %v, the symbols' foreground", pt, got)
				}
			}
			// The track starts 8 px after the low symbol and ends 8 px
			// before the high symbol: its middle rows hold no window fill
			// at its ends.
			bg := c.p.WindowBackground
			for _, x := range []int{trackX + 1, trackX + trackW - 2} {
				if got := at(img, x, 8); within(got, bg, 2) {
					t.Errorf("track pixel (%d, 8) = %v, the window's fill", x, got)
				}
			}
			// A tick mark under each knob centre the knob does not cover.
			for _, i := range []int{0, 1, 2, 4, 5, 6} {
				x := int(symbolCentre(float32(i) / 6))
				if got := at(img, x, 15); within(got, bg, 2) {
					t.Errorf("no tick mark at x %d for step %d: %v", x, i, got)
				}
			}
		})
	}
}

// TestATallSymbolMakesTheSliderTaller pins that the slider grows to hold a
// symbol taller than itself, and centres the symbol on the track's centre
// line: a 30 px symbol puts the track 7 px down.
func TestATallSymbolMakesTheSliderTaller(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(width, 50))}
	st := plain()
	st.High = box(10, 30)
	s := slider.State{}
	if dims := st.Layout(gtx, &s); dims.Size != image.Pt(width, 30) {
		t.Errorf("the slider with a 30 px symbol is %v, want %d × 30", dims.Size, width)
	}
}

// TestTheTextSymbolIsItsCapitalsBand pins the box of a text symbol: the
// height of the role's capitals, from the baseline to the cap height.
func TestTheTextSymbolIsItsCapitalsBand(t *testing.T) {
	sh := tokens.DefaultTypography.DeterministicShaper()
	for _, size := range []float32{10, 16} {
		style := tokens.DefaultTypography.Body
		style.Size = size
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Constraints: layout.Exact(image.Pt(400, 100))}
		d := slider.TextSymbol(sh, "A", style)(gtx, tokens.PlatformLight.Label)
		want := gtx.Sp(unit.Sp(style.FaceMetrics().CapHeight))
		if d.Size.Y != want || d.Size.X <= 0 {
			t.Errorf("%v pt: the A's box is %v, want %d px tall and some width", size, d.Size, want)
		}
	}
}
