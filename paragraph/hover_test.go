package paragraph_test

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"

	"github.com/vibrantgio/components/paragraph"
	"github.com/vibrantgio/theme/tokens"
)

// Two links with prose between them and after them give the pointer
// somewhere to be on a link, on another link, and on no link at all.
func hoverSpans() []paragraph.SpanStyle {
	return []paragraph.SpanStyle{
		{Content: "first", URL: "https://a.example/one"},
		{Content: " and "},
		{Content: "second", URL: "https://b.example/two"},
		{Content: " after."},
	}
}

// The x ranges come from the shape the frame declares, so a test points
// where the faces actually put the links rather than at widths it guessed.
func linkRuns(shaper *text.Shaper, style paragraph.Style, spans []paragraph.SpanStyle, size image.Point) [][2]int {
	style.OnLink = nil
	state := paragraph.NewState()
	w := func(gtx layout.Context) layout.Dimensions {
		return paragraph.Layout(gtx, state, shaper, style, spans)
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	var runs [][2]int
	on := false
	for x := 0; x < size.X; x++ {
		r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), 8), Source: pointer.Mouse})
		driveFrame(w, ops, r, size)
		switch hand := r.Cursor() == pointer.CursorPointer; {
		case hand && !on:
			runs = append(runs, [2]int{x, x})
		case hand:
			runs[len(runs)-1][1] = x
		}
		on = r.Cursor() == pointer.CursorPointer
	}
	return runs
}

func TestLinkHoverReportsEveryChangeAndNothingElse(t *testing.T) {
	shaper := defaultShaper(t)
	spans := hoverSpans()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	size := image.Pt(400, 100)

	runs := linkRuns(shaper, style, spans, size)
	if len(runs) != 2 {
		t.Fatalf("the line declares %d link runs, want 2: %v", len(runs), runs)
	}
	mid := func(run [2]int) int { return (run[0] + run[1]) / 2 }

	var got []string
	style.OnLink = func(gtx layout.Context, u string) {
		if gtx.Ops == nil {
			t.Error("OnLink received a layout.Context without Ops; callbacks must carry the live gtx")
		}
		got = append(got, u)
	}
	state := paragraph.NewState()
	w := func(gtx layout.Context) layout.Dimensions {
		return paragraph.Layout(gtx, state, shaper, style, spans)
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	idle := func() { driveFrame(w, ops, r, size) }
	move := func(x int) {
		r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), 8), Source: pointer.Mouse})
		driveFrame(w, ops, r, size)
	}

	idle()
	idle()
	if len(got) != 0 {
		t.Fatalf("a paragraph the pointer has not reached reported %v", got)
	}

	move(mid(runs[0]))
	if want := []string{"https://a.example/one"}; !equalStrings(got, want) {
		t.Fatalf("entering the first link reported %v, want %v", got, want)
	}

	move(runs[0][1])
	idle()
	idle()
	if len(got) != 1 {
		t.Fatalf("staying on one link reported %v, want one call", got)
	}

	move(mid(runs[1]))
	if want := []string{"https://a.example/one", "https://b.example/two"}; !equalStrings(got, want) {
		t.Fatalf("crossing to the second link reported %v, want %v", got, want)
	}

	move(runs[1][1] + 2)
	idle()
	want := []string{"https://a.example/one", "https://b.example/two", ""}
	if !equalStrings(got, want) {
		t.Fatalf("leaving the link reported %v, want %v", got, want)
	}
}

func TestLinkHoverIsNilSafe(t *testing.T) {
	shaper := defaultShaper(t)
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	state := paragraph.NewState()
	spans := hoverSpans()
	w := func(gtx layout.Context) layout.Dimensions {
		return paragraph.Layout(gtx, state, shaper, style, spans)
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	size := image.Pt(400, 100)
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(6, 8), Source: pointer.Mouse})
	driveFrame(w, ops, r, size)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(390, 8), Source: pointer.Mouse})
	driveFrame(w, ops, r, size)
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHoveredLinkBoxIsTheLinkUnderThePointer(t *testing.T) {
	shaper := defaultShaper(t)
	spans := hoverSpans()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	size := image.Pt(400, 100)

	runs := linkRuns(shaper, style, spans, size)
	if len(runs) != 2 {
		t.Fatalf("the line declares %d link runs, want 2: %v", len(runs), runs)
	}

	state := paragraph.NewState()
	w := func(gtx layout.Context) layout.Dimensions {
		return paragraph.Layout(gtx, state, shaper, style, spans)
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	move := func(x int) {
		r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), 8), Source: pointer.Mouse})
		driveFrame(w, ops, r, size)
	}

	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	if _, ok := state.HoveredLinkBox(); ok {
		t.Fatal("a paragraph the pointer has not reached reports a box")
	}

	for i, run := range runs {
		move((run[0] + run[1]) / 2)
		box, ok := state.HoveredLinkBox()
		if !ok {
			t.Fatalf("link %d is hovered and reports no box", i)
		}
		if box.Empty() {
			t.Fatalf("link %d reports the empty box", i)
		}
		// The declared run is the pointer's own reading of where the link
		// is, so the box has to hold it rather than merely overlap it.
		if box.Min.X > run[0] || box.Max.X < run[1] {
			t.Errorf("link %d reports x range [%d,%d), which does not hold the declared run [%d,%d]",
				i, box.Min.X, box.Max.X, run[0], run[1])
		}
		if box.Min.Y < 0 || box.Max.Y > size.Y {
			t.Errorf("link %d reports y range [%d,%d) outside the paragraph", i, box.Min.Y, box.Max.Y)
		}
	}

	move((runs[0][0] + runs[0][1]) / 2)
	first, _ := state.HoveredLinkBox()
	move((runs[1][0] + runs[1][1]) / 2)
	second, _ := state.HoveredLinkBox()
	if first == second {
		t.Errorf("both links report the same box %v", first)
	}
	move(runs[1][1] + 2)
	if box, ok := state.HoveredLinkBox(); ok {
		t.Errorf("the pointer is on the prose and the box %v is still reported", box)
	}
}

func TestHoveredLinkBoxIsTheRunUnderThePointer(t *testing.T) {
	shaper := defaultShaper(t)
	spans := []paragraph.SpanStyle{
		{Content: "one two three four five six seven", URL: "https://a.example/long"},
	}
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	// Narrow enough that the one link has to be carried onto a second line.
	size := image.Pt(120, 120)

	state := paragraph.NewState()
	var height int
	w := func(gtx layout.Context) layout.Dimensions {
		dims := paragraph.Layout(gtx, state, shaper, style, spans)
		height = dims.Size.Y
		return dims
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	move := func(y int) {
		r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(4, float32(y)), Source: pointer.Mouse})
		driveFrame(w, ops, r, size)
	}
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)

	move(4)
	first, ok := state.HoveredLinkBox()
	if !ok {
		t.Fatal("the wrapped link is hovered on its first line and reports no box")
	}
	if first.Dy() >= height {
		t.Fatalf("the first line's box is %d tall against a paragraph %d tall; it is not one run", first.Dy(), height)
	}

	move(height - 4)
	second, ok := state.HoveredLinkBox()
	if !ok {
		t.Fatal("the wrapped link is hovered on its second line and reports no box")
	}
	if second == first {
		t.Fatalf("both lines of the link report the same box %v; the box is not the run under the pointer", first)
	}
	if second.Min.Y < first.Max.Y {
		t.Errorf("the second line's box %v begins above the first line's foot at %d", second, first.Max.Y)
	}
}

func TestFocusedLinkBoxSpansEveryLineOfAWrappedLink(t *testing.T) {
	shaper := defaultShaper(t)
	spans := []paragraph.SpanStyle{
		{Content: "one two three four five six seven", URL: "https://a.example/long"},
	}
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	size := image.Pt(120, 120)

	state := paragraph.NewState()
	var (
		height int
		box    image.Rectangle
		boxed  bool
	)
	w := func(gtx layout.Context) layout.Dimensions {
		dims := paragraph.Layout(gtx, state, shaper, style, spans)
		height = dims.Size.Y
		box, boxed = state.FocusedLinkBox(gtx)
		return dims
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	if boxed {
		t.Fatal("a paragraph the keyboard has not reached reports a focused box")
	}

	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	if !boxed {
		t.Fatal("the link holds the keyboard and reports no box")
	}
	if box.Dy() > height {
		t.Fatalf("the focused link's box is %d tall against a paragraph %d tall; it is taller than the paragraph", box.Dy(), height)
	}
	if box.Dy() <= height/3 {
		t.Errorf("the focused link's box is %d tall in a paragraph %d tall, so it holds one line and not every line of the link", box.Dy(), height)
	}
}

func TestTheKeyboardReportsTheLinkItReaches(t *testing.T) {
	shaper := defaultShaper(t)
	spans := hoverSpans()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	size := image.Pt(400, 100)

	var got []string
	style.OnLink = func(_ layout.Context, u string) { got = append(got, u) }
	state := paragraph.NewState()
	// A focusable beside the paragraph, so the keyboard has somewhere to go
	// after the last link instead of wrapping back onto the first.
	var beyond int
	w := func(gtx layout.Context) layout.Dimensions {
		dims := paragraph.Layout(gtx, state, shaper, style, spans)
		for {
			if _, ok := gtx.Event(key.FocusFilter{Target: &beyond}); !ok {
				break
			}
		}
		event.Op(gtx.Ops, &beyond)
		return dims
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	if len(got) != 0 {
		t.Fatalf("a paragraph nothing has reached reported %v", got)
	}

	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	if want := []string{"https://a.example/one"}; !equalStrings(got, want) {
		t.Fatalf("the keyboard reaching the first link reported %v, want %v", got, want)
	}
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)
	if len(got) != 1 {
		t.Fatalf("a link holding the keyboard reported %v, want one call", got)
	}

	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	if want := []string{"https://a.example/one", "https://b.example/two"}; !equalStrings(got, want) {
		t.Fatalf("the keyboard reaching the second link reported %v, want %v", got, want)
	}

	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	want := []string{"https://a.example/one", "https://b.example/two", ""}
	if !equalStrings(got, want) {
		t.Fatalf("the keyboard leaving the links reported %v, want %v", got, want)
	}
}

func TestThePointerWinsOverTheKeyboard(t *testing.T) {
	shaper := defaultShaper(t)
	spans := hoverSpans()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	size := image.Pt(400, 100)

	runs := linkRuns(shaper, style, spans, size)
	if len(runs) != 2 {
		t.Fatalf("the line declares %d link runs, want 2: %v", len(runs), runs)
	}

	var got []string
	style.OnLink = func(_ layout.Context, u string) { got = append(got, u) }
	state := paragraph.NewState()
	w := func(gtx layout.Context) layout.Dimensions {
		return paragraph.Layout(gtx, state, shaper, style, spans)
	}
	r := new(gioinput.Router)
	ops := new(op.Ops)
	move := func(x int) {
		r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), 8), Source: pointer.Mouse})
		driveFrame(w, ops, r, size)
	}
	driveFrame(w, ops, r, size)
	driveFrame(w, ops, r, size)

	move((runs[0][0] + runs[0][1]) / 2)
	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	r.MoveFocus(key.FocusForward)
	driveFrame(w, ops, r, size)
	if want := []string{"https://a.example/one"}; !equalStrings(got, want) {
		t.Fatalf("with the pointer resting on the first link the keyboard reported %v, want %v", got, want)
	}
	if box, ok := state.HoveredLinkBox(); !ok || box.Min.X > runs[0][0] || box.Max.X < runs[0][1] {
		t.Errorf("the box %v (reported %v) is not the first link's run [%d,%d]", box, ok, runs[0][0], runs[0][1])
	}

	move(runs[1][1] + 2)
	want := []string{"https://a.example/one", "https://b.example/two"}
	if !equalStrings(got, want) {
		t.Fatalf("the pointer leaving reported %v, want %v", got, want)
	}
}
