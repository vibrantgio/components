package button_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/button"
	golden "github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/theme/tokens"
)

// The specimen is ASCII only, so the pinned Roboto and Roboto Mono faces both
// carry every rune and no symbol face is involved. "Il1" and "Wm" separate a
// proportional face from a monospaced one at a glance, and the "g" descender
// shows where the line box sits.
const specimen = "Il1 Wm gj 018"

// button.Render is the subject because it is the canonical consumer of a whole
// tokens.TextStyle.
//
// gioui.org/text's calculateYOffsets baselines the first line at that line's
// own ascent and spends the line height only on the gap to the next one, and
// widget.Label reports the drawn glyph extent as its size. So a MaxLines:1
// title rendered through widget.Label is identical at any LineHeight.
var typographyCases = []struct {
	name  string
	style tokens.TextStyle
}{
	{"type-system-font", tokens.DefaultTypography.SystemFont},
	// This case exposes a hazard in measuring a role's natural line by shaping
	// the empty string: an empty string has no run in the face it names, so the
	// probe falls back to the shaper's default face and reads that face's line,
	// not Roboto Mono's.
	{"type-typeface-mono", withTypeface(tokens.DefaultTypography.SystemFont, tokens.DefaultTypography.Code.Typeface)},
	{"type-weight-bold", withWeight(tokens.DefaultTypography.SystemFont, tokens.WeightBold)},
	// The case takes SmallSystemFont's size on SystemFont's face and weight, so
	// nothing but the scale differs.
	{"type-size-small", withSize(tokens.DefaultTypography.SystemFont, 11)},
	// The glyphs are identical to the baseline's, so everything that moves
	// moves because the line box grew.
	{"type-line-height-loose", withLineHeight(tokens.DefaultTypography.SystemFont, 32)},
}

func withTypeface(s tokens.TextStyle, face string) tokens.TextStyle {
	s.Typeface = face
	return s
}

func withWeight(s tokens.TextStyle, w int) tokens.TextStyle {
	s.Weight = w
	return s
}

func withSize(s tokens.TextStyle, size float32) tokens.TextStyle {
	s.Size = size
	return s
}

func withLineHeight(s tokens.TextStyle, lh float32) tokens.TextStyle {
	s.LineHeight = lh
	return s
}

// Every typography golden uses the same window, so the stored images are
// directly comparable.
var typographySize = image.Pt(300, 60)

// The corners are sharp, so nothing but the text moves between cases.
func typographyWidget(t *testing.T, style tokens.TextStyle) layout.Widget {
	t.Helper()
	return button.Render(
		defaultShaper(t), specimen,
		tokens.PlatformLight, tokens.Spacing, tokens.RadiusScale{}, style, tokens.Comfortable,
		button.RenderState{},
	)
}

func TestTypographyGolden(t *testing.T) {
	for _, tc := range typographyCases {
		t.Run(tc.name, func(t *testing.T) {
			golden.Render(t, tc.name, typographySize, typographyWidget(t, tc.style))
		})
	}
}

// The golden shows the same fact in pixels; this test says which number is
// wrong when it moves.
func TestLineHeightSizesTheTitleBox(t *testing.T) {
	shaper := defaultShaper(t)
	d := tokens.Comfortable

	var heights []int
	for _, lh := range []float32{20, 32, 64} {
		var ops op.Ops
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(300, 200)),
			Ops:         &ops,
		}
		style := withLineHeight(tokens.DefaultTypography.SystemFont, lh)
		dims := button.Render(
			shaper, specimen,
			tokens.PlatformLight, tokens.Spacing, tokens.Radius, style, d,
			button.RenderState{},
		)(gtx)

		want := int(lh)
		if f := int(d.ControlHeight); want < f {
			want = f
		}
		if dims.Size.Y != want {
			t.Errorf("line height %v: button %d px tall, want %d (line box, floored at ControlHeight)",
				lh, dims.Size.Y, want)
		}
		heights = append(heights, dims.Size.Y)
	}

	for i, h := range heights[1:] {
		if h == heights[i] {
			t.Fatalf("button heights %v: two line heights render the same box, so the role's line height reaches the shaper and changes nothing", heights)
		}
	}
}

// If a property were dropped on the way from tokens.TextStyle into the shaping
// call, its variant would render identically to the baseline, and this test,
// not a stale golden, says which one.
func TestTypographyPropertiesAreDetectable(t *testing.T) {
	base := golden.Capture(t, typographySize, typographyWidget(t, tokens.DefaultTypography.SystemFont))
	if base == nil {
		return // headless unavailable; Capture called t.Skip
	}
	for _, tc := range typographyCases[1:] {
		t.Run(tc.name, func(t *testing.T) {
			img := golden.Capture(t, typographySize, typographyWidget(t, tc.style))
			if img == nil {
				return
			}
			if n := golden.PixelDiff(base, img); n == 0 {
				t.Errorf("%s renders identically to the baseline role; that property never reaches the shaper", tc.name)
			}
		})
	}
}
