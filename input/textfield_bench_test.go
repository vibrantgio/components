package input_test

import (
	"context"
	"image"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/bench"
	"github.com/vibrantgio/components/input"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

func BenchmarkTextFieldRender(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	w := input.Render(
		shaper, "Placeholder",
		tokens.PlatformLight, tokens.Spacing, tokens.Radius, tokens.DefaultTypography.SystemFont, tokens.Comfortable,
		input.RenderState{},
	)
	bench.BenchFrame(b, w)
}

// It includes the input.Router frame cost, so it is not apples-to-apples with
// the static render above. gtx.Now is the zero time on every iteration, so
// this is one frozen focused frame repeated; the exact caret blink phase
// within it is not asserted, only that the focused path runs.
//
// The OnChange guard fails the benchmark outright if focus or input silently
// did not take; otherwise it would measure the unfocused placeholder frame
// under a "caret-blink" label.
func BenchmarkTextFieldCaretBlink(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	var changed string
	props := input.TextFieldProps{
		Placeholder: "Placeholder",
		Shaper:      shaper,
		OnChange:    func(_ layout.Context, s string) { changed = s },
	}

	var w layout.Widget
	if err := input.TextField(rx.Of(theme.Default()), props).Subscribe(context.Background(), func(next layout.Widget, _ error, done bool) {
		if !done && next != nil {
			w = next
		}
	}).Wait(); err != nil {
		b.Fatalf("TextField subscribe: %v", err)
	}
	if w == nil {
		b.Fatal("TextField did not emit a layout.Widget")
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	size := image.Pt(300, 60)

	dims := driveTextFieldFrame(w, ops, r, size)
	centre := f32.Pt(float32(dims.Size.X)/2, float32(dims.Size.Y)/2)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: centre, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: centre, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	// Frame 2 lets the editor process the press and request focus.
	driveTextFieldFrame(w, ops, r, size)

	// Type into the now-focused editor so the caret sits inside real content.
	r.Queue(key.EditEvent{Range: key.Range{Start: 0, End: 0}, Text: "caret"})
	driveTextFieldFrame(w, ops, r, size)

	if changed != "caret" {
		b.Fatalf("editor did not focus/ingest input (OnChange=%q): caret path is dead, benchmark would measure the wrong frame", changed)
	}

	bench.BenchFrame(b, w, bench.WithRouter(r), bench.WithSize(size))
}
