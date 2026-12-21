package control_test

import (
	"image/color"
	"testing"

	"github.com/vibrantgio/components/internal/control"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

func TestTheBoxTakesThePlatformsNames(t *testing.T) {
	for _, sc := range []struct {
		name string
		p    tokens.PlatformColors
	}{
		{"light", tokens.PlatformLight},
		{"dark", tokens.PlatformDark},
	} {
		p := sc.p
		if got, want := control.Border(p), p.FieldEdge; got != want {
			t.Errorf("%s: Border = %v, want the platform's field edge %v", sc.name, got, want)
		}
		if got, want := control.Fill(p), p.TextBackground; got != want {
			t.Errorf("%s: Fill = %v, want the platform's text background %v", sc.name, got, want)
		}
		if got, want := control.Recess(p), p.SidebarSearchFill; got != want {
			t.Errorf("%s: Recess = %v, want the platform's sidebar search fill %v", sc.name, got, want)
		}
		if got := control.Recess(p); got == control.FieldFill(p, color.NRGBA{}) {
			t.Errorf("%s: Recess = %v, the same as a form field's interior: a recess on chrome is a fill of its own", sc.name, got)
		}
		if got, want := control.Placeholder(p, control.Fill(p)), vgcolor.Flatten(p.PlaceholderText, control.Fill(p)); got != want {
			t.Errorf("%s: Placeholder = %v, want the platform's placeholder text over the fill %v", sc.name, got, want)
		}
	}
}

// The package resolves the placeholder's coverage against the fill because the
// platform composites it in encoded sRGB and Gio's rasterizer would not.
func TestThePlaceholderResolvesACoverageAgainstTheFill(t *testing.T) {
	for _, p := range []tokens.PlatformColors{tokens.PlatformLight, tokens.PlatformDark} {
		if a := p.PlaceholderText.A; a == 0 || a == 0xff {
			t.Errorf("placeholderTextColor alpha = %d, want the platform's partial coverage", a)
		}
		fill := control.Fill(p)
		got := control.Placeholder(p, fill)
		if got.A != 0xff {
			t.Errorf("Placeholder alpha = %d, want an opaque answer", got.A)
		}
		if got == fill || got == p.Text {
			t.Errorf("Placeholder = %v, want a prompt distinct from both the fill and a value", got)
		}
	}
}
