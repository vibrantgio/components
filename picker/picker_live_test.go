package picker_test

import (
	"context"
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/components/picker"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// A static theme emits once synchronously, so the subscription is finished
// by the time Wait returns.
func materialize(t *testing.T, obs rx.Observable[layout.Widget]) layout.Widget {
	t.Helper()
	var w layout.Widget
	if err := obs.Subscribe(context.Background(), func(next layout.Widget, _ error, done bool) {
		if !done && next != nil {
			w = next
		}
	}).Wait(); err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if w == nil {
		t.Fatal("component emitted no layout.Widget")
	}
	return w
}

// Clicked has to run inside the frame that processes the events, so every
// assertion drives a frame rather than querying it.
func driver(w layout.Widget, r *gioinput.Router, size image.Point) func() layout.Dimensions {
	ops := new(op.Ops)
	return func() layout.Dimensions {
		ops.Reset()
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
			Ops:         ops,
			Source:      r.Source(),
		}
		dims := w(gtx)
		r.Frame(ops)
		return dims
	}
}

func click(r *gioinput.Router, drive func() layout.Dimensions, pos f32.Point) layout.Dimensions {
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	return drive()
}

// An open field reports the box a closed one does, so the probe presses on
// the band the option at index would occupy. Picking closes the menu, so a
// caller that must carry on opens it again.
func standing(r *gioinput.Router, drive func() layout.Dimensions, trig, row, index int, picked *[]int) bool {
	before := len(*picked)
	click(r, drive, f32.Pt(100, float32(trig+index*row)+float32(row)/2))
	return len(*picked) > before
}

// A pinned shaper, so a live component measures the same on every machine.
func liveTheme() theme.Theme {
	th := theme.Default()
	th.Radius = rx.Of(tokens.RadiusScale{})
	return th
}

func TestFieldOpensItsMenuAndSelectsFromIt(t *testing.T) {
	var picked []int
	w := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Description: "choose",
		Options:     options,
		Shaper:      defaultShaper(t),
		OnSelect:    func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 400))
	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)

	if dims := drive(); dims.Size.Y != trig {
		t.Fatalf("closed field measured %d px tall, want the trigger's %d px", dims.Size.Y, trig)
	}

	dims := click(r, drive, f32.Pt(100, float32(trig)/2))
	if dims.Size.Y != trig {
		t.Fatalf("with its menu open the field measured %d px tall, want the trigger's %d px: the menu floats and takes no room", dims.Size.Y, trig)
	}

	// The menu stands over the trigger with the held row, index 0, centred on
	// it, so row index i occupies
	// [ (trig-row)/2 + i*row, (trig-row)/2 + (1+i)*row ).
	top := (trig - row) / 2
	dims = click(r, drive, f32.Pt(100, float32(top+row)+float32(row)/2))
	if len(picked) != 1 || picked[0] != 1 {
		t.Fatalf("OnSelect fired with %v, want exactly one call carrying index 1", picked)
	}
	if dims.Size.Y != trig {
		t.Errorf("after picking, the field measured %d px tall, want the closed %d px: choosing closes the menu", dims.Size.Y, trig)
	}
}

// The field is laid out a menu's height down the window, because a field
// placed at the top would have its pushed-up rows off the window's edge.
func TestFieldWithNoRoomBelowIsPushedUpAndStillSelects(t *testing.T) {
	var picked []int
	w := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Description: "choose",
		Options:     options,
		Drop:        picker.DropUp,
		// 400 above the trigger and nothing below its foot.
		AvailableRoom: func(gtx layout.Context) image.Rectangle {
			return image.Rect(0, -400, gtx.Constraints.Max.X, gtx.Dp(unit.Dp(tokens.Comfortable.ControlHeight)))
		},
		Shaper:   defaultShaper(t),
		OnSelect: func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)
	top := row * len(options)
	scene := func(gtx layout.Context) layout.Dimensions {
		off := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
		defer off.Pop()
		return w(gtx)
	}

	r := new(gioinput.Router)
	drive := driver(scene, r, image.Pt(200, 400))

	if dims := drive(); dims.Size.Y != trig {
		t.Fatalf("closed field measured %d px tall, want the trigger's %d px", dims.Size.Y, trig)
	}

	dims := click(r, drive, f32.Pt(100, float32(top)+float32(trig)/2))
	if dims.Size.Y != trig {
		t.Fatalf("with its menu open the field measured %d px tall, want the trigger's %d px: the menu floats and takes no room", dims.Size.Y, trig)
	}

	// With nothing below, the plane's foot is the trigger's foot, so index i
	// occupies [ top+trig-(len-i)*row, top+trig-(len-i-1)*row ).
	foot := top + trig
	dims = click(r, drive, f32.Pt(100, float32(foot-2*row)+float32(row)/2))
	if len(picked) != 1 || picked[0] != 1 {
		t.Fatalf("OnSelect fired with %v, want exactly one call carrying index 1", picked)
	}
	if dims.Size.Y != trig {
		t.Errorf("after picking, the field measured %d px tall, want the trigger's %d px", dims.Size.Y, trig)
	}
}

func TestFieldTriggerTargetIsItsBar(t *testing.T) {
	var picked []int
	w := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Options:  options,
		Shaper:   defaultShaper(t),
		OnSelect: func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 400))
	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)
	drive() // register the input area

	// A press inside the drawn bar, a pixel clear of its foot.
	dims := click(r, drive, f32.Pt(100, float32(trig)-1.5))
	if dims.Size.Y != trig {
		t.Errorf("a click inside the trigger left the field %d px tall, want the trigger's %d px", dims.Size.Y, trig)
	}
	if !standing(r, drive, trig, row, 1, &picked) {
		t.Error("a click inside the trigger opened no menu")
	}
}

func TestMenuSelectsWithoutATriggerOfItsOwn(t *testing.T) {
	var picked []int
	w := materialize(t, picker.Menu(rx.Of(liveTheme()), picker.MenuProps{
		Options:  options,
		Shaper:   defaultShaper(t),
		OnSelect: func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 400))
	row := rowHeight(tokens.Comfortable)

	if dims := drive(); dims.Size.Y != row*len(options) {
		t.Fatalf("menu measured %d px tall, want %d rows of %d px", dims.Size.Y, len(options), row)
	}
	click(r, drive, f32.Pt(100, float32(2*row)+float32(row)/2))
	if len(picked) != 1 || picked[0] != 2 {
		t.Fatalf("OnSelect fired with %v, want exactly one call carrying index 2", picked)
	}
}

func TestToolbarActivatesOverTheControlItDrew(t *testing.T) {
	var clicks int
	w := materialize(t, picker.Toolbar(rx.Of(liveTheme()), picker.ToolbarProps{
		Title:   "Anthropic · Opus 5",
		Shaper:  defaultShaper(t),
		OnClick: func(_ layout.Context) { clicks++ },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(400, 120))
	dims := drive()
	if want := int(tokens.Comfortable.ToolbarControlHeight); dims.Size.Y != want {
		t.Fatalf("toolbar measured %d px tall, want the density's toolbar control height %d px", dims.Size.Y, want)
	}
	if dims.Size.X >= 400 {
		t.Fatalf("toolbar measured %d px wide at a 400 px constraint: it is sized to its title", dims.Size.X)
	}

	click(r, drive, f32.Pt(float32(dims.Size.X)/2, float32(dims.Size.Y-1)))
	if clicks != 1 {
		t.Errorf("click inside the toolbar: OnClick fired %d times, want 1", clicks)
	}
	click(r, drive, f32.Pt(float32(dims.Size.X)/2, float32(dims.Size.Y+4)))
	if clicks != 1 {
		t.Errorf("click below the toolbar: OnClick fired %d times in total, want 1 — the target is the control", clicks)
	}
}

func TestToolbarPinTrailingReportsTheBoxItWasOffered(t *testing.T) {
	box := image.Pt(400, 120)
	free := materialize(t, picker.Toolbar(rx.Of(liveTheme()), picker.ToolbarProps{
		Title:  "Anthropic · Opus 5",
		Shaper: defaultShaper(t),
	}))
	pinned := materialize(t, picker.Toolbar(rx.Of(liveTheme()), picker.ToolbarProps{
		Title:  "Anthropic · Opus 5",
		Pin:    picker.PinTrailing,
		Shaper: defaultShaper(t),
	}))

	freeDims := driver(free, new(gioinput.Router), box)()
	pinnedDims := driver(pinned, new(gioinput.Router), box)()
	if freeDims.Size.X >= box.X {
		t.Fatalf("unpinned toolbar measured %d px wide, want less than the %d px box", freeDims.Size.X, box.X)
	}
	if pinnedDims.Size.X != box.X {
		t.Errorf("pinned toolbar measured %d px wide, want the whole %d px box", pinnedDims.Size.X, box.X)
	}
	if pinnedDims.Size.Y != freeDims.Size.Y {
		t.Errorf("pinning changed the toolbar's height, %d px against %d px: a pin is a placement, not a stretch", pinnedDims.Size.Y, freeDims.Size.Y)
	}
}

func TestOpenFieldClosesOnAPressLandingElsewhere(t *testing.T) {
	var picked []int
	w := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Options:  options,
		Shaper:   defaultShaper(t),
		OnSelect: func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 400))
	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)

	drive()
	click(r, drive, f32.Pt(100, float32(trig)/2))
	// The absorber registers its event filters with the open menu, one frame
	// behind.
	drive()

	click(r, drive, f32.Pt(100, 300))
	if len(picked) != 0 {
		t.Errorf("a press that dismissed the menu also selected %v; dismissal is not a choice", picked)
	}
	if standing(r, drive, trig, row, 1, &picked) {
		t.Error("a press below the menu left it standing; while a menu is up the next press anywhere is spent on putting it away")
	}
}

// The stand-in dialog asks the way patterns/dialog asks — a key.Filter for
// Escape, drained after its content has been laid out — so the test
// measures the ordering the real one has.
func TestEscapeClosesTheMenuAndGoesNoFurther(t *testing.T) {
	field := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Options: options,
		Shaper:  defaultShaper(t),
	}))
	var reachedTheDialog int
	w := func(gtx layout.Context) layout.Dimensions {
		dims := field(gtx)
		for {
			e, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if ke, ok := e.(key.Event); ok && ke.State == key.Press {
				reachedTheDialog++
			}
		}
		return dims
	}

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 400))
	row := rowHeight(tokens.Comfortable)

	drive()
	drive()
	r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	drive()
	if reachedTheDialog != 1 {
		t.Fatalf("with the menu closed Escape reached the dialog %d times, want 1", reachedTheDialog)
	}

	click(r, drive, f32.Pt(100, float32(row)/2))
	drive()
	r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	drive()
	if reachedTheDialog != 1 {
		t.Errorf("Escape reached the dialog %d times, want the 1 it arrived with: an open menu consumes the key", reachedTheDialog)
	}

	r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	drive()
	if reachedTheDialog != 2 {
		t.Errorf("after Escape closed the menu the next one reached the dialog %d times in all, want 2: the field kept asking for a key it no longer needs", reachedTheDialog)
	}
}

func TestCappedMenuOpensOnTheSelectedRow(t *testing.T) {
	long := make([]string, 40)
	for i := range long {
		long[i] = "Option " + string(rune('A'+i%26))
	}
	var picked []int
	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)
	w := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Options:   long,
		Selected:  30,
		MaxHeight: unit.Dp(row * 5),
		Shaper:    defaultShaper(t),
		OnSelect:  func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	r := new(gioinput.Router)
	drive := driver(w, r, image.Pt(200, 600))

	drive()
	dims := click(r, drive, f32.Pt(100, float32(trig)/2))
	if dims.Size.Y != trig {
		t.Fatalf("the open capped field measured %d px tall, want the trigger's %d px: the capped plane floats and takes no room", dims.Size.Y, trig)
	}

	// The second row of the viewport is inside the selected row's band once the
	// viewport has been scrolled to it. A capped plane told no room begins at
	// the trigger's top edge.
	click(r, drive, f32.Pt(100, float32(row)+float32(row)/2))
	if len(picked) != 1 {
		t.Fatalf("clicking the first visible row selected %v, want exactly one option", picked)
	}
	if picked[0] < 26 {
		t.Errorf("clicking the first visible row of a menu holding option 30 selected option %d; the viewport opened at the top instead of on the selection", picked[0])
	}
}

func pressCounter(tag *int, count *int, size image.Point) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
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

// A pointer hit walks the area it landed in and that area's ancestors, never
// its siblings, so nesting puts this stand-in in the same chain as the
// field's own absorber.
func scroller(tag *int, sum *float32, size image.Point, child layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		for {
			e, ok := gtx.Event(pointer.Filter{
				Target:  tag,
				Kinds:   pointer.Scroll,
				ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6},
			})
			if !ok {
				break
			}
			if pe, ok := e.(pointer.Event); ok && pe.Kind == pointer.Scroll {
				*sum += pe.Scroll.Y
			}
		}
		area := clip.Rect{Max: size}.Push(gtx.Ops)
		event.Op(gtx.Ops, tag)
		dims := child(gtx)
		area.Pop()
		return dims
	}
}

func TestPressOnADeferredMenuRowReachesTheRow(t *testing.T) {
	var picked []int
	fieldW := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Description: "choose",
		Options:     options,
		Shaper:      defaultShaper(t),
		OnSelect:    func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)
	size := image.Pt(200, row*(1+len(options))+40)
	var sibTag, sibHits int
	scene := func(gtx layout.Context) layout.Dimensions {
		dims := fieldW(gtx)
		off := op.Offset(image.Pt(0, row)).Push(gtx.Ops)
		pressCounter(&sibTag, &sibHits, image.Pt(size.X, size.Y-row))(gtx)
		off.Pop()
		return dims
	}

	r := new(gioinput.Router)
	drive := driver(scene, r, size)
	drive()
	click(r, drive, f32.Pt(100, float32(row)/2))

	// The sibling covers the second option's row whole. The menu stands over
	// the trigger on the held row, index 0, so the plane begins (trig-row)/2
	// above the trigger's top.
	onRow := f32.Pt(100, float32((trig-row)/2+row)+float32(row)/2)
	click(r, drive, onRow)
	if len(picked) != 1 || picked[0] != 1 {
		t.Fatalf("press at %v on the menu's second row selected %v, want exactly one call carrying index 1", onRow, picked)
	}
	if sibHits != 0 {
		t.Errorf("press at %v also reached the sibling under the menu %d times", onRow, sibHits)
	}
}

func TestScrollingTheFieldAwayClosesItsMenu(t *testing.T) {
	var picked []int
	fieldW := materialize(t, picker.Field(rx.Of(liveTheme()), picker.FieldProps{
		Description: "choose",
		Options:     options,
		Shaper:      defaultShaper(t),
		OnSelect:    func(_ layout.Context, i int) { picked = append(picked, i) },
	}))

	row, trig := rowHeight(tokens.Comfortable), triggerHeight(tokens.Comfortable)
	size := image.Pt(200, 400)
	var scrollTag int
	var scrolled float32
	scene := scroller(&scrollTag, &scrolled, size, fieldW)

	r := new(gioinput.Router)
	drive := driver(scene, r, size)
	drive()
	click(r, drive, f32.Pt(100, float32(trig)/2))
	// The absorber registers its event filters with the open menu, one frame
	// behind.
	drive()

	// A wheel turn well clear of the menu, where the scroller under the
	// field would take it.
	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Position: f32.Pt(100, 350),
		Scroll:   f32.Pt(0, 40),
		Source:   pointer.Mouse,
	})
	drive()
	if standing(r, drive, trig, row, 1, &picked) {
		t.Error("after a scroll the menu was still standing: it did not go with its trigger")
	}
	if scrolled != 40 {
		t.Errorf("the scroller under the field received %v of the 40 px wheel turn; the field's absorber is taking scroll distance it must only watch", scrolled)
	}
}

func TestTheMenuDrawsNoRingWhileItHoldsTheKeyboard(t *testing.T) {
	size := image.Pt(200, 400)
	frame := func(takeKeyboard bool) *image.RGBA {
		w := materialize(t, picker.Menu(rx.Of(liveTheme()), picker.MenuProps{
			Options: options,
			Shaper:  defaultShaper(t),
		}))
		r := new(gioinput.Router)
		drive := driver(w, r, size)
		drive()
		if takeKeyboard {
			// A forward focus move lands the keyboard on the first row's
			// own tag, which is how Tab reaches a menu that registers a
			// tag per row.
			r.MoveFocus(key.FocusForward)
			drive()
		}
		return golden.Capture(t, size, func(gtx layout.Context) layout.Dimensions {
			gtx.Source = r.Source()
			return w(gtx)
		})
	}
	held, bare := frame(true), frame(false)
	if held == nil || bare == nil {
		return // headless unavailable; Capture called t.Skip
	}
	for y := held.Bounds().Min.Y; y < held.Bounds().Max.Y; y++ {
		for x := held.Bounds().Min.X; x < held.Bounds().Max.X; x++ {
			if held.RGBAAt(x, y) != bare.RGBAAt(x, y) {
				t.Fatalf("the menu drew %v at (%d, %d) while it held the keyboard and %v while it did not: it draws a ring",
					held.RGBAAt(x, y), x, y, bare.RGBAAt(x, y))
			}
		}
	}
}
