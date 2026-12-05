package slider_test

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/slider"
	"github.com/vibrantgio/theme/tokens"
)

// width is the slider's width in the tests: the reference's 200 pt.
const width = 200

// rig drives one slider through frames of a router.
type rig struct {
	t     *testing.T
	r     *input.Router
	style slider.Style
	s     slider.State
	ops   op.Ops
}

func newRig(t *testing.T, style slider.Style, value float32) *rig {
	g := &rig{t: t, r: new(input.Router), style: style}
	g.s.Value = value
	g.frame()
	return g
}

func (g *rig) frame() {
	g.ops.Reset()
	gtx := layout.Context{
		Ops:         &g.ops,
		Constraints: layout.Exact(image.Pt(width, 16)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      g.r.Source(),
		Now:         time.Now(),
	}
	g.style.Layout(gtx, &g.s)
	g.r.Frame(&g.ops)
}

func (g *rig) pointer(kind pointer.Kind, x float32) {
	buttons := pointer.ButtonPrimary
	if kind == pointer.Release {
		buttons = 0
	}
	// The router takes a move with a button held and gives a drag.
	if kind == pointer.Drag {
		kind = pointer.Move
	}
	g.r.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: buttons, Position: f32.Pt(x, 8)})
	g.frame()
}

func (g *rig) key(name key.Name) {
	g.r.Queue(key.Event{Name: name, State: key.Press})
	g.frame()
}

func (g *rig) focused() bool {
	return g.r.Source().Focused(&g.s)
}

// centre is the x of the knob's centre at value v of a 0 to 1 range: the
// knob is 20 pt wide and travels the width less 20 pt.
func centre(v float32) float32 { return 10 + v*(width-20) }

func near(a, b float32) bool { return a-b < 1e-4 && b-a < 1e-4 }

func plain() slider.Style {
	return slider.Style{Min: 0, Max: 1, Platform: tokens.PlatformLight}
}

func stepped(n int) slider.Style {
	st := plain()
	st.Max = float32(n - 1)
	st.Steps = n
	return st
}

// TestDragKeepsTheGrab pins that a drag moves the knob by the pointer's
// travel: a press on the knob away from its centre does not move it.
func TestDragKeepsTheGrab(t *testing.T) {
	g := newRig(t, plain(), 0.5)
	at := centre(0.5) + 6
	g.pointer(pointer.Press, at)
	if !near(g.s.Value, 0.5) {
		t.Fatalf("a press on the knob moved it to %v, want 0.5", g.s.Value)
	}
	g.pointer(pointer.Drag, at+36)
	if want := float32(0.5 + 36.0/(width-20)); !near(g.s.Value, want) {
		t.Errorf("after a 36 px drag the value = %v, want %v", g.s.Value, want)
	}
	g.pointer(pointer.Drag, at+1000)
	if g.s.Value != 1 {
		t.Errorf("a drag past the end gives %v, want the end 1", g.s.Value)
	}
	g.pointer(pointer.Release, at+1000)
	g.pointer(pointer.Drag, at)
	if g.s.Value != 1 {
		t.Errorf("a drag after the release moved the knob to %v", g.s.Value)
	}
}

// TestClickOnTheTrackMovesTheKnobThere pins that a press on the track away
// from the knob puts the knob's centre at the press.
func TestClickOnTheTrackMovesTheKnobThere(t *testing.T) {
	g := newRig(t, plain(), 0)
	g.pointer(pointer.Press, centre(0.75))
	g.pointer(pointer.Release, centre(0.75))
	if !near(g.s.Value, 0.75) {
		t.Errorf("a click at the centre for 0.75 gives %v", g.s.Value)
	}
	if !g.focused() {
		t.Error("a click did not give the slider the keyboard focus")
	}
}

// TestStepsStopTheKnobAtTheTickMarks pins that a slider with steps takes
// only the values at its tick marks, from a click and from a drag.
func TestStepsStopTheKnobAtTheTickMarks(t *testing.T) {
	g := newRig(t, stepped(7), 0)
	// 2.4 of 6 is nearer the tick mark at 2.
	g.pointer(pointer.Press, centre(2.4/6))
	if g.s.Value != 2 {
		t.Errorf("a click between the tick marks for 2 and 3 gives %v, want 2", g.s.Value)
	}
	g.pointer(pointer.Drag, centre(4.6/6))
	if g.s.Value != 5 {
		t.Errorf("a drag to between 4 and 5 gives %v, want 5", g.s.Value)
	}
	g.pointer(pointer.Release, centre(4.6/6))

	// A value the owner sets between two steps moves to the nearer step
	// at the next key press.
	g.s.Value = 3.4
	g.key(key.NameRightArrow)
	if g.s.Value != 4 {
		t.Errorf("Right from 3.4 gives %v, want 4", g.s.Value)
	}
}

// TestEachArrowKeyMovesOneStep pins the four arrow keys: Right and Up move
// toward the end, Left and Down toward the start, one step each, and the
// knob stops at the ends.
func TestEachArrowKeyMovesOneStep(t *testing.T) {
	g := newRig(t, stepped(7), 3)
	g.pointer(pointer.Press, centre(0.5))
	g.pointer(pointer.Release, centre(0.5))
	for _, c := range []struct {
		name key.Name
		want float32
	}{
		{key.NameRightArrow, 4},
		{key.NameUpArrow, 5},
		{key.NameLeftArrow, 4},
		{key.NameDownArrow, 3},
	} {
		g.key(c.name)
		if g.s.Value != c.want {
			t.Errorf("%s gives %v, want %v", c.name, g.s.Value, c.want)
		}
	}
	for range 10 {
		g.key(key.NameRightArrow)
	}
	if g.s.Value != 6 {
		t.Errorf("Right past the end gives %v, want 6", g.s.Value)
	}

	// Without steps, one key press moves a twentieth of the range.
	g = newRig(t, plain(), 0.5)
	g.pointer(pointer.Press, centre(0.5))
	g.pointer(pointer.Release, centre(0.5))
	g.key(key.NameRightArrow)
	if !near(g.s.Value, 0.55) {
		t.Errorf("Right on a slider without steps gives %v, want 0.55", g.s.Value)
	}
	g.key(key.NameDownArrow)
	g.key(key.NameDownArrow)
	if !near(g.s.Value, 0.45) {
		t.Errorf("Down twice gives %v, want 0.45", g.s.Value)
	}
}

// TestDisabledTakesNoInput pins that a disabled slider moves for no press,
// no drag and no key, and does not take the keyboard focus.
func TestDisabledTakesNoInput(t *testing.T) {
	st := stepped(7)
	st.Disabled = true
	g := newRig(t, st, 3)
	g.pointer(pointer.Press, centre(1))
	g.pointer(pointer.Drag, centre(0))
	g.pointer(pointer.Release, centre(0))
	if g.s.Value != 3 {
		t.Errorf("a disabled slider moved to %v", g.s.Value)
	}
	if g.focused() {
		t.Error("a disabled slider took the keyboard focus")
	}
	g.key(key.NameRightArrow)
	if g.s.Value != 3 {
		t.Errorf("a disabled slider moved to %v for Right", g.s.Value)
	}

	// A focused slider that becomes disabled gives the focus back.
	g.style.Disabled = false
	g.frame()
	g.pointer(pointer.Press, centre(0.5))
	g.pointer(pointer.Release, centre(0.5))
	if !g.focused() {
		t.Fatal("the enabled slider did not take the focus")
	}
	g.style.Disabled = true
	g.frame()
	g.frame()
	if g.focused() {
		t.Error("the slider kept the focus after it became disabled")
	}
}

// TestUpdateReportsAChange pins that Update answers true for the frame in
// which the user moves the value, and false otherwise.
func TestUpdateReportsAChange(t *testing.T) {
	g := newRig(t, stepped(7), 3)
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(centre(1), 8)})
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Constraints: layout.Exact(image.Pt(width, 16)),
		Source:      g.r.Source(),
	}
	if !g.style.Update(gtx, &g.s) {
		t.Error("Update answered false for a press that moved the knob")
	}
	if g.style.Update(gtx, &g.s) {
		t.Error("Update answered true with no new event")
	}
}
