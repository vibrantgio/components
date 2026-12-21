package alert_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/alert"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/theme/tokens"
)

const (
	frameW, frameH = 320, 96
)

var (
	frameSize = image.Pt(frameW, frameH)
	// Anti-aliased rounded corners vary slightly between GPU contexts,
	// which breaks determinism.
	sharpRadius = tokens.RadiusScale{}
)

// System fonts are off, so the stored images are the same on every
// machine.
func defaultShaper(t *testing.T) *text.Shaper {
	t.Helper()
	return tokens.DefaultTypography.DeterministicShaper()
}

// Latin text in Roboto rasterises the same on every machine; keep the
// titles ASCII only so no symbol reaches a stored image.
func statusTitle(status alert.Status) string {
	switch status {
	case alert.Success:
		return "Changes saved"
	case alert.Warning:
		return "Unsaved changes"
	case alert.Error:
		return "Could not save"
	default:
		return "Draft autosaved"
	}
}

// A flat block stands in for the caller's Body, so the title alone
// carries the text.
func fillRect(c color.NRGBA, heightDp float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(unit.Dp(heightDp))
		size := image.Pt(gtx.Constraints.Max.X, h)
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
		return layout.Dimensions{Size: size}
	}
}

func scene(w layout.Widget, bgColor color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, bgColor, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return w(gtx)
	}
}

// The full 4×2 matrix is recorded so that a regression in one status
// shows at once.
func TestAlertGolden(t *testing.T) {
	shaper := defaultShaper(t)
	body := fillRect(color.NRGBA{R: 200, G: 200, B: 200, A: 255}, 32)

	lightBG := color.NRGBA{R: 240, G: 240, B: 240, A: 255}
	darkBG := color.NRGBA{R: 20, G: 20, B: 20, A: 255}

	cases := []struct {
		name   string
		status alert.Status
		colors tokens.PlatformColors
		bg     color.NRGBA
	}{
		{"info-light", alert.Info, tokens.PlatformLight, lightBG},
		{"info-dark", alert.Info, tokens.PlatformDark, darkBG},
		{"success-light", alert.Success, tokens.PlatformLight, lightBG},
		{"success-dark", alert.Success, tokens.PlatformDark, darkBG},
		{"warning-light", alert.Warning, tokens.PlatformLight, lightBG},
		{"warning-dark", alert.Warning, tokens.PlatformDark, darkBG},
		{"error-light", alert.Error, tokens.PlatformLight, lightBG},
		{"error-dark", alert.Error, tokens.PlatformDark, darkBG},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			props := alert.Props{
				Status: tc.status,
				Title:  statusTitle(tc.status),
				Body:   body,
				Shaper: shaper,
			}
			w := alert.Render(shaper, props, tc.colors, tokens.Spacing, sharpRadius, tokens.DefaultTypography.Headline)
			golden.Render(t, tc.name, frameSize, scene(w, tc.bg))
		})
	}
}

// The status is in the symbol alone: four alerts whose only coloured
// part is a 20 dp chevron still have to be four.
func TestAlertStatusesDiffer(t *testing.T) {
	shaper := defaultShaper(t)
	body := fillRect(color.NRGBA{R: 200, G: 200, B: 200, A: 255}, 32)
	bg := color.NRGBA{R: 240, G: 240, B: 240, A: 255}

	render := func(status alert.Status) *image.RGBA {
		props := alert.Props{Status: status, Title: statusTitle(status), Body: body, Shaper: shaper}
		w := alert.Render(shaper, props, tokens.PlatformLight, tokens.Spacing, sharpRadius, tokens.DefaultTypography.Headline)
		return golden.Capture(t, frameSize, scene(w, bg))
	}

	statuses := []struct {
		name   string
		status alert.Status
	}{
		{"info", alert.Info},
		{"success", alert.Success},
		{"warning", alert.Warning},
		{"error", alert.Error},
	}
	imgs := make([]*image.RGBA, len(statuses))
	for i, st := range statuses {
		imgs[i] = render(st.status)
	}
	for i := range statuses {
		for j := i + 1; j < len(statuses); j++ {
			if n := golden.PixelDiff(imgs[i], imgs[j]); n == 0 {
				t.Errorf("%s and %s render identically; each status owes its own system colour on the mark", statuses[i].name, statuses[j].name)
			}
		}
	}
}

func TestAlertLightDarkDiffer(t *testing.T) {
	shaper := defaultShaper(t)
	body := fillRect(color.NRGBA{R: 200, G: 200, B: 200, A: 255}, 32)
	bg := color.NRGBA{R: 128, G: 128, B: 128, A: 255}

	for _, status := range []alert.Status{alert.Info, alert.Success, alert.Warning, alert.Error} {
		propsL := alert.Props{Status: status, Title: statusTitle(status), Body: body, Shaper: shaper}
		propsD := alert.Props{Status: status, Title: statusTitle(status), Body: body, Shaper: shaper}
		light := alert.Render(shaper, propsL, tokens.PlatformLight, tokens.Spacing, sharpRadius, tokens.DefaultTypography.Headline)
		dark := alert.Render(shaper, propsD, tokens.PlatformDark, tokens.Spacing, sharpRadius, tokens.DefaultTypography.Headline)

		imgLight := golden.Capture(t, frameSize, scene(light, bg))
		imgDark := golden.Capture(t, frameSize, scene(dark, bg))
		if n := golden.PixelDiff(imgLight, imgDark); n == 0 {
			t.Errorf("status %v: light and dark render identically; expected colour differences", status)
		}
	}
}

// A banner that always reported its slot's full height could only be
// used at a depth the caller had guessed in advance.
func TestAlertTakesItsContentsDepth(t *testing.T) {
	shaper := defaultShaper(t)
	props := func(bodyH float32) alert.Props {
		return alert.Props{
			Status: alert.Error,
			Title:  statusTitle(alert.Error),
			Body:   fillRect(color.NRGBA{R: 200, G: 200, B: 200, A: 255}, bodyH),
			Shaper: shaper,
		}
	}
	measure := func(p alert.Props, cs layout.Constraints) layout.Dimensions {
		var ops op.Ops
		gtx := layout.Context{
			Constraints: cs,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Ops:         &ops,
		}
		return alert.Render(shaper, p, tokens.PlatformLight, tokens.Spacing, sharpRadius, tokens.DefaultTypography.Headline)(gtx)
	}

	free := layout.Constraints{Max: image.Pt(frameW, 1000)}
	short := measure(props(16), free)
	tall := measure(props(64), free)
	if short.Size.Y >= tall.Size.Y {
		t.Errorf("a 16 dp body gives a %d dp banner and a 64 dp body a %d dp one; the banner must follow its content", short.Size.Y, tall.Size.Y)
	}
	if short.Size.Y >= 1000 {
		t.Errorf("the banner reports %d dp of the 1000 dp it was offered; it may not take a column it does not need", short.Size.Y)
	}
	if short.Size.X != frameW {
		t.Errorf("banner width = %d, want the %d it was given — the width is the slot's", short.Size.X, frameW)
	}

	exact := measure(props(16), layout.Exact(image.Pt(frameW, 200)))
	if exact.Size.Y != 200 {
		t.Errorf("banner in an exact 200 dp box = %d dp, want 200 — an exact box is still filled", exact.Size.Y)
	}
}
