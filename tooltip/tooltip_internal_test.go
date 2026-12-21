package tooltip

import (
	"context"
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/button"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// The interaction tests are white-box: the tooltip has no dismissal callback
// to assert against, and its visibility is "this state holds arbitration top".
// So they inspect an Arbiter that the test owns.

const intFrameW, intFrameH = 320, 240

var intFrame = image.Pt(intFrameW, intFrameH)

func intTrigger() layout.Widget {
	c := color.NRGBA{R: 80, G: 160, B: 220, A: 255}
	return func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(gtx.Dp(unit.Dp(60)), gtx.Dp(unit.Dp(28)))
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
		return layout.Dimensions{Size: size}
	}
}

func intTok() resolvedTokens {
	return resolvedTokens{
		platform: tokens.PlatformLight,
		spacing:  tokens.Spacing,
		radius:   tokens.RadiusScale{},
		style:    tokens.DefaultTypography.SmallSystemFont,
	}
}

func driveFrameAt(w layout.Widget, ops *op.Ops, r *gioinput.Router, size image.Point, now time.Time) {
	ops.Reset()
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size),
		Now:         now,
		Ops:         ops,
		Source:      r.Source(),
	}
	w(gtx)
	r.Frame(ops)
}

func hoverRig(delay time.Duration) (*Arbiter, *tooltipState, layout.Widget) {
	return hoverRigAt(delay, Top)
}

func hoverRigAt(delay time.Duration, p Placement) (*Arbiter, *tooltipState, layout.Widget) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	arb := NewArbiter()
	props := Props{Text: "Save", Trigger: intTrigger(), Placement: p, Shaper: shaper, Arbiter: arb}
	st := newState(props)
	return arb, st, func(gtx layout.Context) layout.Dimensions {
		return drawTooltip(gtx, shaper, props, delay, intTok(), st, true)
	}
}

func TestHoverEntryAfterDelayShows(t *testing.T) {
	const delay = 50 * time.Millisecond
	arb, st, w := hoverRig(delay)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)

	driveFrameAt(w, ops, r, intFrame, t0)
	if arb.isTop(st) {
		t.Fatalf("tooltip visible before any hover event; want hidden")
	}

	// The router synthesizes pointer.Enter into the hover gesture on the next
	// frame.
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, intFrameH/2), Source: pointer.Mouse})

	driveFrameAt(w, ops, r, intFrame, t0)
	if st.entryAt.IsZero() {
		t.Fatalf("hover Enter did not start the dwell")
	}
	if arb.isTop(st) {
		t.Fatalf("tooltip visible before delay elapsed; want hidden")
	}

	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(time.Millisecond))
	if !arb.isTop(st) {
		t.Fatalf("tooltip did not take arbitration top after the delay elapsed")
	}
}

func TestHoverExitHides(t *testing.T) {
	const delay = 50 * time.Millisecond
	arb, st, w := hoverRig(delay)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	tShown := t0.Add(delay).Add(time.Millisecond)

	driveFrameAt(w, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, intFrameH/2), Source: pointer.Mouse})
	driveFrameAt(w, ops, r, intFrame, t0)
	driveFrameAt(w, ops, r, intFrame, tShown)
	if !arb.isTop(st) {
		t.Fatalf("precondition failed: tooltip not shown after entry+delay")
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(4, 4), Source: pointer.Mouse})
	driveFrameAt(w, ops, r, intFrame, tShown.Add(time.Millisecond))
	if arb.isTop(st) {
		t.Fatalf("tooltip still holds arbitration top after hover exit")
	}
	if st.claimed || !st.entryAt.IsZero() {
		t.Fatalf("exit left the dwell armed: claimed = %v, entryAt zero = %v; want false, true", st.claimed, st.entryAt.IsZero())
	}
}

func TestSecondTooltipDismissesFirst(t *testing.T) {
	const delay = 50 * time.Millisecond
	arb, st, w := hoverRig(delay)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	tShown := t0.Add(delay).Add(time.Millisecond)

	driveFrameAt(w, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, intFrameH/2), Source: pointer.Mouse})
	driveFrameAt(w, ops, r, intFrame, t0)
	driveFrameAt(w, ops, r, intFrame, tShown)
	if !arb.isTop(st) {
		t.Fatalf("precondition failed: tooltip A not shown after entry+delay")
	}

	// Its dwell is simulated directly: only the claim matters to A, and A's
	// contract is provable without a second live trigger.
	var other tooltipState
	arb.claim(&other)
	if arb.isTop(st) {
		t.Fatalf("A still holds top after another tooltip claimed it")
	}

	now := tShown
	for i := 0; i < 3; i++ {
		now = now.Add(time.Millisecond)
		driveFrameAt(w, ops, r, intFrame, now)
		if arb.isTop(st) {
			t.Fatalf("A took arbitration top back on frame %d while still hovered; the dwell latch did not hold", i+1)
		}
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(4, 4), Source: pointer.Mouse})
	now = now.Add(time.Millisecond)
	driveFrameAt(w, ops, r, intFrame, now)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, intFrameH/2), Source: pointer.Mouse})
	now = now.Add(time.Millisecond)
	driveFrameAt(w, ops, r, intFrame, now)
	driveFrameAt(w, ops, r, intFrame, now.Add(delay).Add(time.Millisecond))
	if !arb.isTop(st) {
		t.Fatalf("a fresh hover entry did not rearm the dwell; A never showed again")
	}
}

func TestOvertakenTooltipDoesNotStealBackInTheSameFrame(t *testing.T) {
	const delay = 50 * time.Millisecond
	arb, st, w := hoverRig(delay)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	tShown := t0.Add(delay).Add(time.Millisecond)

	driveFrameAt(w, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, intFrameH/2), Source: pointer.Mouse})
	driveFrameAt(w, ops, r, intFrame, t0)
	driveFrameAt(w, ops, r, intFrame, tShown)
	if !arb.isTop(st) {
		t.Fatalf("precondition failed: tooltip A not shown after entry+delay")
	}

	// Each frame lays the claimant out first, then A.
	var other tooltipState
	now := tShown
	for i := 1; i <= 3; i++ {
		now = now.Add(time.Millisecond)
		frame := func(gtx layout.Context) layout.Dimensions {
			arb.claim(&other)
			return w(gtx)
		}
		driveFrameAt(frame, ops, r, intFrame, now)
		if arb.isTop(st) {
			t.Fatalf("frame %d: A took top back in the same frame the claimant took it; both would paint", i)
		}
	}
}

func pressCounter(tag *int, count *int, c color.NRGBA, size image.Point) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
		area := clip.Rect{Max: size}.Push(gtx.Ops)
		event.Op(gtx.Ops, tag)
		area.Pop()
		for {
			e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if pe, ok := e.(pointer.Event); ok && pe.Kind == pointer.Press {
				*count++
			}
		}
		return layout.Dimensions{Size: size}
	}
}

// Deferred operations are topmost for input as well as for paint, so a tooltip
// that claimed any pointer area would swallow the presses meant for whatever
// it floats over.
func TestPressUnderTheAnnotationReachesWhatItCovers(t *testing.T) {
	const (
		delay  = 50 * time.Millisecond
		stripH = 40 // the slot the tooltip is handed, across the top
	)
	arb, st, w := hoverRigAt(delay, Bottom)

	var sibTag, sibHits int
	sibling := pressCounter(&sibTag, &sibHits, color.NRGBA{R: 255, G: 0, B: 255, A: 255}, image.Pt(intFrameW, intFrameH-stripH))
	scene := func(gtx layout.Context) layout.Dimensions {
		strip := gtx
		strip.Constraints = layout.Exact(image.Pt(intFrameW, stripH))
		w(strip)
		off := op.Offset(image.Pt(0, stripH)).Push(gtx.Ops)
		sibling(gtx)
		off.Pop()
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	tShown := t0.Add(delay).Add(time.Millisecond)

	// The trigger is 60x28 centred in the 320x40 strip, so it spans
	// y [6,34]; the pointer sits on its middle.
	driveFrameAt(scene, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, stripH/2), Source: pointer.Mouse})
	driveFrameAt(scene, ops, r, intFrame, t0)
	driveFrameAt(scene, ops, r, intFrame, tShown)
	if !arb.isTop(st) {
		t.Fatalf("precondition failed: the annotation is not shown after entry + delay")
	}

	// A press two rows into the sibling's band, on the trigger's midline:
	// the annotation stands S1 = 4 px below the trigger's foot at y=34 and
	// is at least 16 px deep, so this point is inside it.
	onAnnotation := f32.Pt(intFrameW/2, stripH+2)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: onAnnotation, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: onAnnotation, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	driveFrameAt(scene, ops, r, intFrame, tShown.Add(time.Millisecond))

	if sibHits != 1 {
		t.Errorf("press at %v under the annotation reached the sibling %d times, want 1", onAnnotation, sibHits)
	}
}

// Deferring drops the clip, so the deferral would draw the annotation outside
// the viewport if the hover did not end with the clip.
func TestTriggerScrolledOutOfViewDismisses(t *testing.T) {
	const (
		delay = 50 * time.Millisecond
		viewH = 80 // the scroller's viewport, at the top of the frame
	)
	arb, st, w := hoverRigAt(delay, Bottom)

	scrollY := 0
	scene := func(gtx layout.Context) layout.Dimensions {
		area := clip.Rect{Max: image.Pt(intFrameW, viewH)}.Push(gtx.Ops)
		off := op.Offset(image.Pt(0, -scrollY)).Push(gtx.Ops)
		inner := gtx
		inner.Constraints = layout.Exact(image.Pt(intFrameW, viewH))
		w(inner)
		off.Pop()
		area.Pop()
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	tShown := t0.Add(delay).Add(time.Millisecond)

	driveFrameAt(scene, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(intFrameW/2, viewH/2), Source: pointer.Mouse})
	driveFrameAt(scene, ops, r, intFrame, t0)
	driveFrameAt(scene, ops, r, intFrame, tShown)
	if !arb.isTop(st) {
		t.Fatalf("precondition failed: the annotation is not shown after entry + delay")
	}

	// The pointer does not move. The router re-runs its hit test at frame end
	// and posts the Leave; the tooltip reads it on the frame after, which is
	// where it lets go.
	scrollY = viewH * 2
	driveFrameAt(scene, ops, r, intFrame, tShown.Add(time.Millisecond))
	driveFrameAt(scene, ops, r, intFrame, tShown.Add(2*time.Millisecond))
	if arb.isTop(st) {
		t.Fatalf("the annotation still stands after its trigger scrolled out of the viewport")
	}
	if st.claimed || !st.entryAt.IsZero() {
		t.Fatalf("the dwell was left armed: claimed = %v, entryAt zero = %v; want false, true", st.claimed, st.entryAt.IsZero())
	}
}

func anchorRig(delay time.Duration, box *image.Rectangle) (*Arbiter, *tooltipState, layout.Widget) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	arb := NewArbiter()
	props := Props{
		Text:      "https://example.test/page",
		Placement: Bottom,
		Shaper:    shaper,
		Arbiter:   arb,
		Anchor:    func(layout.Context) image.Rectangle { return *box },
	}
	st := newState(props)
	return arb, st, func(gtx layout.Context) layout.Dimensions {
		return drawTooltip(gtx, shaper, props, delay, intTok(), st, true)
	}
}

func TestAnAnchoredTooltipTakesNoFocusOfItsOwn(t *testing.T) {
	box := image.Rect(40, 40, 140, 56)
	_, _, w := anchorRig(50*time.Millisecond, &box)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	driveFrameAt(w, ops, r, intFrame, t0)
	r.MoveFocus(key.FocusForward)
	driveFrameAt(w, ops, r, intFrame, t0)
	// Focused(nil) holds while no tag holds the focus.
	if !r.Source().Focused(nil) {
		t.Error("the keyboard stopped on a tag in a frame holding only an anchored tooltip")
	}
}

func TestAnAnchoredTooltipStandsWhileItsAnchorDoes(t *testing.T) {
	const delay = 50 * time.Millisecond
	box := image.Rect(40, 40, 140, 56)
	arb, st, w := anchorRig(delay, &box)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)

	driveFrameAt(w, ops, r, intFrame, t0)
	if st.entryAt.IsZero() {
		t.Fatal("the anchor stands and the dwell did not start")
	}
	if arb.isTop(st) {
		t.Fatal("the annotation stands before the delay has run out")
	}
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(time.Millisecond))
	if !arb.isTop(st) {
		t.Fatal("the delay ran out at a standing anchor and the annotation did not take top")
	}

	box = image.Rectangle{}
	driveFrameAt(w, ops, r, intFrame, t0.Add(time.Second))
	if arb.isTop(st) {
		t.Error("the anchor is gone and the annotation still holds top")
	}
	if st.claimed || !st.entryAt.IsZero() {
		t.Errorf("the anchor going left the dwell armed: claimed = %v, entryAt zero = %v; want false, true", st.claimed, st.entryAt.IsZero())
	}
}

// A theme stream that stays open stands in for a window's own. The stream is
// driven on a goroutine scheduler, which is what a window's layer streams run
// on; the layout.Widget comes over a channel so the frames the test then
// drives are the only reader of it.
func liveTooltip(t *testing.T, th rx.Observable[theme.Theme], props Props) (layout.Widget, rx.Subscription) {
	t.Helper()
	widgets := make(chan layout.Widget, 8)
	sub := Tooltip(th, props).Subscribe(rx.GoroutineContext(context.Background()),
		func(next layout.Widget, _ error, done bool) {
			if !done && next != nil {
				widgets <- next
			}
		})
	select {
	case w := <-widgets:
		return w, sub
	case <-time.After(5 * time.Second):
		t.Fatal("the tooltip emitted no layout.Widget")
		return nil, sub
	}
}

func TestATooltipDroppedWhileUpReleasesWhatItHeld(t *testing.T) {
	const delay = 50 * time.Millisecond
	shaper := tokens.DefaultTypography.DeterministicShaper()
	arb := NewArbiter()
	box := image.Rect(40, 40, 140, 56)
	emit, th := rx.Subject[theme.Theme](time.Minute, 1)
	emit(theme.Default(), nil, false)
	props := func(text string) Props {
		return Props{
			Text:      text,
			Placement: Bottom,
			Delay:     delay,
			Shaper:    shaper,
			Arbiter:   arb,
			Anchor:    func(layout.Context) image.Rectangle { return box },
		}
	}

	first, sub := liveTooltip(t, th, props("https://example.test/one"))
	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	driveFrameAt(first, ops, r, intFrame, t0)
	driveFrameAt(first, ops, r, intFrame, t0.Add(delay).Add(time.Millisecond))
	if arb.top == nil {
		t.Fatal("the annotation did not take top after its delay")
	}

	sub.Unsubscribe()
	sub.Wait()

	second, sub2 := liveTooltip(t, th, props("https://example.test/two"))
	defer func() { sub2.Unsubscribe(); sub2.Wait() }()
	driveFrameAt(second, ops, r, intFrame, t0.Add(time.Second))
	if arb.top != nil {
		t.Error("the set still holds the dropped tooltip; nothing can hide it")
	}
}

// The trigger is a widget.Clickable, which registers a pointer area of its own
// and passes no event on.
func TestATriggerWithAClickAreaOfItsOwnShowsTheTooltip(t *testing.T) {
	const delay = 50 * time.Millisecond
	shaper := tokens.DefaultTypography.DeterministicShaper()
	arb := NewArbiter()
	var click widget.Clickable
	clicks := 0
	trigger := func(gtx layout.Context) layout.Dimensions {
		for click.Clicked(gtx) {
			clicks++
		}
		return click.Layout(gtx, intTrigger())
	}
	props := Props{Text: "Save", Trigger: trigger, Placement: Bottom, Shaper: shaper, Arbiter: arb}
	st := newState(props)
	w := func(gtx layout.Context) layout.Dimensions {
		return drawTooltip(gtx, shaper, props, delay, intTok(), st, true)
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	mid := f32.Pt(intFrameW/2, intFrameH/2)

	driveFrameAt(w, ops, r, intFrame, t0)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: mid, Source: pointer.Mouse})
	driveFrameAt(w, ops, r, intFrame, t0)
	if st.entryAt.IsZero() {
		t.Fatal("the pointer resting on the control was not delivered to the tooltip's hover area")
	}
	if arb.isTop(st) {
		t.Fatal("the tooltip shows before its delay")
	}
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(time.Millisecond))
	if !arb.isTop(st) {
		t.Fatal("the tooltip on a control with a click area of its own did not show after the delay")
	}

	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: mid, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: mid, Source: pointer.Mouse},
	)
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(2*time.Millisecond))
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(3*time.Millisecond))
	if clicks != 1 {
		t.Errorf("a press and release on the control under the tooltip clicked it %d times, want 1", clicks)
	}
}

func firstWidget(t *testing.T, obs rx.Observable[layout.Widget]) (layout.Widget, rx.Subscription) {
	t.Helper()
	widgets := make(chan layout.Widget, 8)
	sub := obs.Subscribe(rx.GoroutineContext(context.Background()),
		func(next layout.Widget, _ error, done bool) {
			if !done && next != nil {
				widgets <- next
			}
		})
	select {
	case w := <-widgets:
		return w, sub
	case <-time.After(5 * time.Second):
		t.Fatal("the stream emitted no layout.Widget")
		return nil, sub
	}
}

// The plain clickable in the lower half gives a Tab that leaves the top half a
// tag the test can name.
func tabFrame(top layout.Widget, after *widget.Clickable) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		half := image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y/2)
		upper := gtx
		upper.Constraints = layout.Exact(half)
		top(upper)
		off := op.Offset(image.Pt(0, half.Y)).Push(gtx.Ops)
		lower := gtx
		lower.Constraints = layout.Exact(image.Pt(half.X, 28))
		after.Layout(lower, intTrigger())
		off.Pop()
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
}

func TestTabThroughATooltippedButtonStopsOnce(t *testing.T) {
	const delay = 50 * time.Millisecond
	shaper := tokens.DefaultTypography.DeterministicShaper()
	arb := NewArbiter()
	emit, th := rx.Subject[theme.Theme](time.Minute, 1)
	emit(theme.Default(), nil, false)

	var save, next widget.Clickable
	btn, bsub := firstWidget(t, button.Button(th, button.Props{Title: "Save", Clickable: &save}))
	defer func() { bsub.Unsubscribe(); bsub.Wait() }()
	tip, tsub := firstWidget(t, Tooltip(th, Props{
		Text: "Save the note", Trigger: btn, Placement: Bottom,
		Delay: delay, Shaper: shaper, Arbiter: arb, TriggerTag: &save,
	}))
	defer func() { tsub.Unsubscribe(); tsub.Wait() }()
	w := tabFrame(tip, &next)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	driveFrameAt(w, ops, r, intFrame, t0)

	r.MoveFocus(key.FocusForward)
	driveFrameAt(w, ops, r, intFrame, t0)
	if !r.Source().Focused(&save) {
		t.Fatal("the first Tab did not stop on the tooltipped button")
	}
	if arb.top != nil {
		t.Fatal("the tooltip shows before its delay")
	}
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(time.Millisecond))
	if arb.top == nil {
		t.Fatal("the tooltip did not show while its button held the focus")
	}

	r.MoveFocus(key.FocusForward)
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(2*time.Millisecond))
	if !r.Source().Focused(&next) {
		t.Fatal("the second Tab did not stop on the control after the button; the tooltip added a stop of its own")
	}
	if arb.top != nil {
		t.Error("the tooltip still shows after the focus moved off its button")
	}

	r.MoveFocus(key.FocusForward)
	driveFrameAt(w, ops, r, intFrame, t0.Add(delay).Add(3*time.Millisecond))
	if !r.Source().Focused(&save) {
		t.Error("the third Tab did not wrap round to the button")
	}
}

func TestATooltipOnATriggerThatIsNoControlIsNoTabStop(t *testing.T) {
	const delay = 50 * time.Millisecond
	_, _, tip := hoverRig(delay)
	var next widget.Clickable
	w := tabFrame(tip, &next)

	r := new(gioinput.Router)
	ops := new(op.Ops)
	t0 := time.Unix(1700000000, 0)
	driveFrameAt(w, ops, r, intFrame, t0)
	for i := 1; i <= 2; i++ {
		r.MoveFocus(key.FocusForward)
		driveFrameAt(w, ops, r, intFrame, t0)
		if !r.Source().Focused(&next) {
			t.Fatalf("Tab %d did not stop on the control after the tooltip; the tooltip is a Tab stop", i)
		}
	}
}

func TestTheTextIsSetInTheSmallSystemFontRole(t *testing.T) {
	typ := tokens.DefaultTypography
	got := textStyle(typ)
	if got != typ.SmallSystemFont {
		t.Errorf("tooltip text style = %+v, want SmallSystemFont %+v", got, typ.SmallSystemFont)
	}
	if got == typ.Caption1 {
		t.Error("tooltip text style equals Caption1: the tooltip is set in the Small system font role")
	}
}
