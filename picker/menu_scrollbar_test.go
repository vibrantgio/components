// An internal test: it builds two reference renderings that stackRows
// offers no switch for, so it needs the unexported drawOptionRow.
package picker

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

// Long enough to overflow any cap the tests below reach for.
func scrollTestOptions() []string {
	opts := make([]string, 40)
	for i := range opts {
		opts[i] = "Option " + string(rune('A'+i%26))
	}
	return opts
}

// The theme's own bar with nothing spent on it: the fading overlay bar,
// which is what the WhenScrolling and Automatic settings come to.
func scrollTestTokens() resolvedTokens {
	return resolvedTokens{
		platform: tokens.PlatformLight,
		body:     tokens.DefaultTypography.SystemFont,
		spacing:  tokens.Spacing,
		density:  tokens.Comfortable,
		bar:      menuBar(tokens.PlatformLight, nil),
	}
}

// picker_test.go has the same derivation (rowHeight) in its external test
// package; this file is internal and cannot use it.
func scrollTestRowHeight() int {
	d := tokens.Comfortable
	h := int(tokens.DefaultTypography.SystemFont.LineHeight)
	if floor := int(d.ControlHeight); h < floor {
		h = floor
	}
	return h
}

// It stands in for the same menu with the bar suppressed, which production
// code has no switch for.
func suppressedCappedMenu(shaper *text.Shaper, tok resolvedTokens, s MenuState) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		n := len(s.Options)
		fieldW := gtx.Constraints.Max.X
		capPx := gtx.Dp(s.MaxHeight)
		if capPx < 1 {
			capPx = 1
		}
		viewGtx := gtx
		viewGtx.Constraints = layout.Constraints{
			Min: image.Pt(fieldW, 0),
			Max: image.Pt(fieldW, capPx),
		}
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		return list.LayoutSelectable(viewGtx, list.NewState(), idx, func(gtx layout.Context, i int, _ bool) layout.Dimensions {
			return drawOptionRow(gtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
		})
	}
}

func suppressedCappedMenuAt(shaper *text.Shaper, tok resolvedTokens, s MenuState, first int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		n := len(s.Options)
		fieldW := gtx.Constraints.Max.X
		capPx := gtx.Dp(s.MaxHeight)
		if capPx < 1 {
			capPx = 1
		}
		viewGtx := gtx
		viewGtx.Constraints = layout.Constraints{
			Min: image.Pt(fieldW, 0),
			Max: image.Pt(fieldW, capPx),
		}
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		return list.LayoutSelectable(viewGtx, list.NewStateAt(first), idx, func(gtx layout.Context, i int, _ bool) layout.Dimensions {
			return drawOptionRow(gtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
		})
	}
}

// It stands in for stackRows' uncapped branch: no components/list and no
// bar.
func stackedRows(shaper *text.Shaper, tok resolvedTokens, s MenuState) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		fieldW := gtx.Constraints.Max.X
		totalH := 0
		for i := range s.Options {
			off := op.Offset(image.Pt(0, totalH)).Push(gtx.Ops)
			rowGtx := gtx
			rowGtx.Constraints = layout.Constraints{
				Min: image.Pt(0, 0),
				Max: image.Pt(fieldW, gtx.Constraints.Max.Y),
			}
			dims := drawOptionRow(rowGtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
			off.Pop()
			totalH += dims.Size.Y
		}
		return layout.Dimensions{Size: image.Pt(fieldW, totalH)}
	}
}

// The overlay bar shows only while the rows move, so a test that wants to
// see it carries the rows state from one frame to the next.
func cappedMenuRows(shaper *text.Shaper, tok resolvedTokens, s MenuState, rows *list.State) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		capPx := gtx.Dp(s.MaxHeight)
		if capPx < 1 {
			capPx = 1
		}
		return stackRows(gtx, rows, len(s.Options), capPx, tok, func(gtx layout.Context, i int) layout.Dimensions {
			return drawOptionRow(gtx, shaper, tok, i == s.Selected, i == highlightedRow(s), s.Options[i])
		})
	}
}

// The bar is caught on a scrolling frame, because that is the only frame an
// overlay bar is drawn on.
func TestCappedOverflowingMenuDrawsTheBarOnlyInTheGutter(t *testing.T) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	tok := scrollTestTokens()
	opts := scrollTestOptions()
	row := scrollTestRowHeight()
	cap := unit.Dp(row * 5)
	state := MenuState{Options: opts, Selected: 2, MaxHeight: cap}
	size := image.Pt(200, row*5)

	rows := list.NewState()
	golden.Capture(t, size, cappedMenuRows(shaper, tok, state, rows))
	rows.ScrollTo(8)
	withBar := golden.Capture(t, size, cappedMenuRows(shaper, tok, state, rows))
	suppressed := golden.Capture(t, size, suppressedCappedMenuAt(shaper, tok, state, 8))

	if n := golden.PixelDiff(withBar, suppressed); n == 0 {
		t.Fatal("a capped, overflowing menu drew identically to the same menu with the bar suppressed; the bar never rendered")
	}

	barPx := unit.Metric{PxPerDp: 1, PxPerSp: 1}.Dp(scrollbar.FromTokens(tok.platform, tok.platform.WindowBackground).Width())
	gutter := size.X - barPx
	bounds := withBar.Bounds()
	// The rasterizer draws one glyph up to two levels apart between two
	// captures of the same row. A bar drawn over a row moves a pixel by far
	// more than that.
	off := func(a, b uint8) bool { return int(a) > int(b)+2 || int(b) > int(a)+2 }
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < gutter; x++ {
			c, d := withBar.RGBAAt(x, y), suppressed.RGBAAt(x, y)
			if off(c.R, d.R) || off(c.G, d.G) || off(c.B, d.B) || off(c.A, d.A) {
				t.Fatalf("pixel (%d,%d) differs outside the %d px trailing gutter; the bar reached into a row's own pixels", x, y, barPx)
			}
		}
	}
}

func TestCappedMenuThatFitsStaysBareWithTheBarWired(t *testing.T) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	tok := scrollTestTokens()
	row := scrollTestRowHeight()
	cap := unit.Dp(row * 5)
	state := MenuState{Options: []string{"Alpha", "Beta", "Gamma"}, Selected: 1, MaxHeight: cap}
	size := image.Pt(200, row*5)

	withBar := golden.Capture(t, size, RenderMenu(shaper, tok.platform, tok.spacing,
		tok.body, tok.density, state))
	suppressed := golden.Capture(t, size, suppressedCappedMenu(shaper, tok, state))

	if n := golden.PixelDiff(withBar, suppressed); n != 0 {
		t.Errorf("a capped menu whose rows all fit differs from the bar-suppressed rendering in %d pixel(s); want none", n)
	}
}

func TestUncappedMenuStaysBareWithTheScrollbarCoupling(t *testing.T) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	tok := scrollTestTokens()
	opts := scrollTestOptions()
	state := MenuState{Options: opts, Selected: 3, Hovered: 6}
	row := scrollTestRowHeight()
	size := image.Pt(200, row*len(opts))

	uncapped := golden.Capture(t, size, RenderMenu(shaper, tok.platform, tok.spacing,
		tok.body, tok.density, state))
	reference := golden.Capture(t, size, stackedRows(shaper, tok, state))

	if n := golden.PixelDiff(uncapped, reference); n != 0 {
		t.Errorf("an uncapped menu differs from plain stacked rows in %d pixel(s); the scrollbar coupling reached a path it must not touch", n)
	}
}
