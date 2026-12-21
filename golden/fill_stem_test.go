package golden_test

import (
	"image"
	stdcolor "image/color"
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

func TestTextOnTheWindowMeetsThePlatformStem(t *testing.T) {
	for _, sc := range []struct {
		name string
		set  tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		t.Run(sc.name, func(t *testing.T) {
			th := golden.StaticTheme(sc.set)
			typ, err := th.Typography.First()
			if err != nil {
				t.Fatalf("typography: %v", err)
			}
			sh := typ.DeterministicShaper()
			role := typ.SystemFont
			fill := sc.set.WindowBackground
			fg := color.Flatten(sc.set.Label, fill)
			var stems []float64
			for _, off := range stemOffsets {
				var dims layout.Dimensions
				line := golden.ThemeWindow(t, image.Pt(stemW, stemLineH), th, func(rx.Observable[theme.Theme]) []rx.Observable[layout.Widget] {
					return []rx.Observable[layout.Widget]{rx.Of[layout.Widget](func(gtx layout.Context) layout.Dimensions {
						paint.FillShape(gtx.Ops, fill, clip.Rect{Max: image.Pt(stemW, stemLineH)}.Op())
						tr := op.Affine(f32.Affine2D{}.Offset(f32.Pt(stemLeft+off, 0))).Push(gtx.Ops)
						defer tr.Pop()
						dims = typeset.Text(gtx, sh, stemWord, role, fg, 1)
						return dims
					})}
				})
				base := dims.Size.Y - dims.Baseline
				f := typeset.FontOn(typeset.WithFill(gtxNone, fill), role, font.Normal, fg)
				stems = append(stems, readStem13(line, sh, f, role, base, float64(stemLeft+off), fill.R, plateau(line, fill.R)))
			}
			mean := (stems[0] + stems[1] + stems[2] + stems[3]) / 4
			want := platformStem13[sc.set.Dark()]
			t.Logf("stems %.2f %.2f %.2f %.2f, mean %.3f", stems[0], stems[1], stems[2], stems[3], mean)
			if d := min(math.Abs(mean-want[0]), math.Abs(mean-want[1])); d > 0.06+1e-9 {
				t.Errorf("the mean stem is %.3f px, %.3f px from the platform's %.2f", mean, d, want[0])
			}
		})
	}
}

// The blend widens white on the accent less than the dark label on its fill,
// so the title's stem weight is above the dark label's.
func TestTheDefaultButtonTitleDrawsAtItsOwnStemWeight(t *testing.T) {
	for _, sc := range []struct {
		name string
		set  tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		t.Run(sc.name, func(t *testing.T) {
			typ, err := golden.StaticTheme(sc.set).Typography.First()
			if err != nil {
				t.Fatalf("typography: %v", err)
			}
			role := typ.SystemFont
			fill := sc.set.DefaultButtonFill
			title := sc.set.AlternateSelectedControlText
			if title != (stdcolor.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
				t.Fatalf("the default button's title is %v, want white", title)
			}
			got := typeset.FontOn(typeset.WithFill(layout.Context{}, fill), role, font.Normal, title)
			if want := tokens.StemFont(typeset.Font(role, font.Normal), role.Size, title, fill); got != want {
				t.Errorf("the title draws in %v, want %v", got, want)
			}
			d := tokens.PlatformDark
			if w, l := tokens.TextStemWeight(role.Size, title, fill), tokens.TextStemWeight(role.Size, d.Label, d.WindowBackground); w <= l {
				t.Errorf("the title's stem weight is %v, not above the dark label's %v", w, l)
			}
		})
	}
}

// The platform's stem does not move with the contrast, so the System font row
// at 13 pt holds for both colours.
func TestTheSecondaryLabelMeetsThePlatformStem(t *testing.T) {
	for _, sc := range []struct {
		name string
		set  tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		t.Run(sc.name, func(t *testing.T) {
			th := golden.StaticTheme(sc.set)
			typ, err := th.Typography.First()
			if err != nil {
				t.Fatalf("typography: %v", err)
			}
			sh := typ.DeterministicShaper()
			role := typ.SystemFont
			fill := sc.set.WindowBackground
			fg := color.Flatten(sc.set.SecondaryLabel, fill)
			var stems []float64
			for _, off := range stemOffsets {
				var dims layout.Dimensions
				line := golden.ThemeWindow(t, image.Pt(stemW, stemLineH), th, func(rx.Observable[theme.Theme]) []rx.Observable[layout.Widget] {
					return []rx.Observable[layout.Widget]{rx.Of[layout.Widget](func(gtx layout.Context) layout.Dimensions {
						paint.FillShape(gtx.Ops, fill, clip.Rect{Max: image.Pt(stemW, stemLineH)}.Op())
						tr := op.Affine(f32.Affine2D{}.Offset(f32.Pt(stemLeft+off, 0))).Push(gtx.Ops)
						defer tr.Pop()
						dims = typeset.Text(gtx, sh, stemWord, role, fg, 1)
						return dims
					})}
				})
				base := dims.Size.Y - dims.Baseline
				f := typeset.FontOn(typeset.WithFill(gtxNone, fill), role, font.Normal, fg)
				stems = append(stems, readStem13(line, sh, f, role, base, float64(stemLeft+off), fill.R, plateau(line, fill.R)))
			}
			mean := (stems[0] + stems[1] + stems[2] + stems[3]) / 4
			want := platformStem13[sc.set.Dark()]
			t.Logf("stems %.2f %.2f %.2f %.2f, mean %.3f", stems[0], stems[1], stems[2], stems[3], mean)
			if d := min(math.Abs(mean-want[0]), math.Abs(mean-want[1])); d > 0.06+1e-9 {
				t.Errorf("the mean stem is %.3f px, %.3f px from the platform's %.2f", mean, d, want[0])
			}
		})
	}
}
