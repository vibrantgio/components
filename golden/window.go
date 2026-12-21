package golden

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/layout"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
	"github.com/vibrantgio/theme/window"
)

type ThemeOption func(*theme.Theme)

func WithDensity(d tokens.Density) ThemeOption {
	return func(th *theme.Theme) { th.Density = rx.Of(d) }
}

func WithTypography(typo tokens.Typography) ThemeOption {
	return func(th *theme.Theme) { th.Typography = rx.Of(typo) }
}

// A stored render pins it to the zero scale: anti-aliased rounded corners
// vary between GPU contexts by enough to fail a pixel-exact diff.
func WithRadius(r tokens.RadiusScale) ThemeOption {
	return func(th *theme.Theme) { th.Radius = rx.Of(r) }
}

// It is the shape theme/window feeds an application's layers, minus the live
// platform poll. Every field but the colours is the package default.
func StaticTheme(c tokens.PlatformColors, opts ...ThemeOption) theme.Theme {
	th := theme.Default()
	th.Platform = rx.Of(c)
	for _, opt := range opts {
		opt(&th)
	}
	return th
}

// How long one subscription is given to emit, and how many are tried before
// the layer is called dead.
const (
	resolveAttempts = 3
	resolveWindow   = 2 * time.Second
)

// A layer that folds live streams onto its output never completes, so
// waiting for completion would block forever: the first non-nil emission is
// taken off a goroutine subscription that is then unsubscribed.
//
// The completion case drains the value first. A cold chain delivers its value
// and its completion back to back on the subscription goroutine, so both
// channels are ready by the time this one selects, and Go picks a ready case
// at random: measured, a bare rx.Of mapped to a layout.Widget took the
// completion with the value already buffered in 95 of 200 runs. The retries
// cover only the other case, a subscription that delivers nothing inside the
// window.
func Resolve(obs rx.Observable[layout.Widget]) (layout.Widget, error) {
	for i := 0; ; i++ {
		gotChan := make(chan layout.Widget, 1)
		errChan := make(chan error, 1)
		sub := obs.Subscribe(rx.GoroutineContext(), func(v layout.Widget, err error, done bool) {
			if done {
				select {
				case errChan <- err:
				default:
				}
				return
			}
			if v != nil {
				select {
				case gotChan <- v:
				default:
				}
			}
		})
		select {
		case w := <-gotChan:
			sub.Unsubscribe()
			return w, nil
		case err := <-errChan:
			select {
			case w := <-gotChan:
				sub.Unsubscribe()
				return w, nil
			default:
			}
			sub.Unsubscribe()
			if err != nil {
				return nil, err
			}
			// Completed with no value at all: nothing a retry can recover,
			// since the chain is cold and has already run to completion.
			return nil, fmt.Errorf("golden: layer completed without emitting a layout.Widget")
		case <-time.After(resolveWindow):
			sub.Unsubscribe()
			if i+1 >= resolveAttempts {
				return nil, fmt.Errorf("golden: layer emitted nothing within %v", resolveWindow)
			}
		}
	}
}

// It reports the frontmost layer's dimensions. It is the composition an mvu
// window performs on the layer stack it is rendering, with the frame's event
// loop left out.
func Stack(layers ...layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var dims layout.Dimensions
		for _, w := range layers {
			dims = w(gtx)
		}
		return dims
	}
}

// It tells the layers no fill. [ThemeLayers] tells them the theme's window
// background.
func Layers(t *testing.T, layers ...rx.Observable[layout.Widget]) layout.Widget {
	t.Helper()
	resolved := make([]layout.Widget, len(layers))
	for i, layer := range layers {
		w, err := Resolve(layer)
		if err != nil {
			t.Fatalf("golden: layer %d: %v", i, err)
		}
		resolved[i] = w
	}
	return Stack(resolved...)
}

// The capture has no display and no event loop. Pass one scheme's theme to
// the stack builder and call it again with the other to get the pair.
func Window(t *testing.T, size image.Point, layers ...rx.Observable[layout.Widget]) *image.RGBA {
	t.Helper()
	return Capture(t, size, Layers(t, layers...))
}

// It has the update, missing-file and mismatch behaviour of [Render].
func WindowGolden(t *testing.T, name string, size image.Point, layers ...rx.Observable[layout.Widget]) {
	t.Helper()
	Compare(t, name, Window(t, size, layers...))
}

// The text w draws is told that it stands on fill. On paints nothing, so a
// capture keeps the clear plane that [CoverageRow] reads. A render whose
// text stands on the window passes the window background of the scheme it
// draws, [OnWindow].
func On(fill color.NRGBA, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return w(typeset.WithFill(gtx, fill))
	}
}

func OnWindow(p tokens.PlatformColors, w layout.Widget) layout.Widget {
	return On(p.WindowBackground, w)
}

// Each layer lays out on the window background of th, as theme/window
// renders it. Pass a theme from [StaticTheme].
func ThemeLayers(t *testing.T, th theme.Theme, build func(rx.Observable[theme.Theme]) []rx.Observable[layout.Widget]) layout.Widget {
	t.Helper()
	obs := rx.Of(th)
	return Layers(t, window.OnWindowBackground(obs, build(obs)...)...)
}

func ThemeWindow(t *testing.T, size image.Point, th theme.Theme, build func(rx.Observable[theme.Theme]) []rx.Observable[layout.Widget]) *image.RGBA {
	t.Helper()
	return Capture(t, size, ThemeLayers(t, th, build))
}
