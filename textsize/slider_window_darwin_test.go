//go:build darwin

package textsize_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// sliderChildEnv routes this binary, re-executed, to a slider scenario.
// Its value names the scenario.
const (
	sliderChildEnv      = "VGIO_TEXTSIZE_SLIDER_CHILD"
	sliderChildMerged   = "merged"   // the application merges the State's Messages
	sliderChildUnmerged = "unmerged" // the application does not merge them
	sliderChildLag      = "lag"      // the application's update holds the slider's Messages
)

// What the slider child's exit statuses mean to the parent. A Go panic
// exits 2.
const (
	sliderChildRan      = 0 // the scenario's outcome holds
	sliderChildStuck    = 3 // the text size or a window did not do what the scenario wants
	sliderChildNoWindow = 4 // a window did not draw in time
	sliderChildChanged  = 5 // the frame that moved the knob returned a changed text size
	sliderChildHung     = 6 // the Settings window drew no frame for a move
	sliderChildBack     = 7 // a frame drew the knob away from where the user put it
)

// The slider's low end, a step near its middle and its high end in the
// Settings window, in dp: the row is 40 dp tall under a 20 dp margin, and
// the slider runs from x 128 to x 368.
const (
	sliderHighX = 346
	sliderMidX  = 246
	sliderLowX  = 146
	sliderRowY  = 40
)

// sliderInput is one input that a frame of the Settings window queues on
// the test's router: a pointer event at x, in dp, or a key press.
type sliderInput struct {
	kind pointer.Kind
	x    int32
	key  key.Name
}

func clickAt(x int32) []sliderInput {
	return []sliderInput{{kind: pointer.Press, x: x}, {kind: pointer.Release, x: x}}
}

// sliderFrame is what one frame of the Settings window saw: the text size
// of the Value that the frame drew, and the knob's place.
type sliderFrame struct {
	ts   tokens.TextSize
	knob float32
}

// sliderChild opens a real main window and, through the application's
// update, the real Settings window. The main window's layer combines the
// State's stream of Values, and its content calls Frame once each frame.
// Neither window's layer follows the model, so only a new Value from
// State.Update gives a window a new frame.
//
// The child queues Gio pointer and key events on the Settings window's
// slider, in a frame of the real Settings window, through an input.Router
// of the test's own. The router reads the real frame's operations, so it
// finds the slider where the frame drew it, and the press gives the slider
// the router's focus.
//
// merged: the application merges State.Messages into its loop. One click
// at the slider's high end must reach the update, change the text size to
// the largest, and make both windows draw it.
//
// unmerged: the application does not merge the stream. Five clicks in five
// frames must each get a frame of the Settings window, and a frame after
// them must follow. Each click moves the knob, and only the last click is
// at the high end. A Settings window that waits for a reader blocks when
// its one-Message channel and the forward each hold a Message, so it draws
// no frame for the fourth or the fifth click. The text size stays the platform's, and the
// State's stream holds the last click's Message.
//
// lag: the application merges the stream, and its update holds each of
// the slider's Messages until the child lets it go. A drag from the low end
// to the high end, and later two left arrow keys, run while the update
// holds. No frame may draw the knob away from where the user put it, before
// or after the update lets go, and the text size ends at the knob's place.
func sliderChild(scenario string) {
	main := mvu.NewWindow(app.Title("text size slider test"), app.Size(unit.Dp(360), unit.Dp(200)))
	size := textsize.New()
	// held follows the State's stream on a goroutine of its own, for the
	// checks and the failure reports that do not run in a frame.
	var held atomic.Int32
	heldSub := size.Values().Subscribe(rx.GoroutineContext(), func(v textsize.Value, _ error, done bool) {
		if !done {
			held.Store(int32(v.TextSize()))
		}
	})
	defer heldSub.Unsubscribe()

	var openings, moves atomic.Int32
	var hold atomic.Bool
	update := func(n int, msg mvu.Message) (int, mvu.Command) {
		if m, ok := msg.(textsize.Message); ok {
			if msg == size.SettingsItem().Msg {
				openings.Add(1)
			} else {
				for hold.Load() {
					time.Sleep(5 * time.Millisecond)
				}
				moves.Add(1)
			}
			size.Update(m)
		}
		return n, mvu.DoNothing()
	}
	// menu stands for the menu bar's Messages: the Settings item's Message
	// goes through it to the update.
	menu := make(chan mvu.Message, 1)
	streams := []rx.Observable[mvu.Message]{main.Messages(), rx.Recv(menu)}
	if scenario != sliderChildUnmerged {
		streams = append(streams, size.Messages())
	}
	models, runner := mvu.Loop(rx.Merge(streams...),
		func() (int, mvu.Command) { return 0, mvu.DoNothing() }, update)
	defer runner.Unsubscribe()
	modelsSub := models.Go()
	defer modelsSub.Unsubscribe()

	// moved is set by the Settings window's first frame with input. A
	// window that draws the largest text size after it has drawn the
	// update's change.
	var moved atomic.Bool
	mainDrewNew := make(chan struct{})
	var mainOnce sync.Once
	mainLayer := rx.Map(size.Values(), func(v textsize.Value) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			textsize.Frame(gtx)
			if moved.Load() && v.TextSize() == tokens.TextSizeLargest {
				mainOnce.Do(func() { close(mainDrewNew) })
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}
	})

	// The router is used only on the Settings window's goroutine. inputs
	// gives the next frame the events that it queues.
	router := new(gioinput.Router)
	inputs := make(chan []sliderInput, 1)
	inputFrames := make(chan sliderFrame, 8)   // each frame with input
	otherFrames := make(chan sliderFrame, 256) // each frame with no input
	settingsFirst := make(chan struct{})
	settingsDrewNew := make(chan struct{})
	var firstOnce, settingsOnce sync.Once
	restore := textsize.RenderSettingsThrough(func(layer rx.Observable[layout.Widget]) rx.Observable[layout.Widget] {
		return rx.Map(layer, func(inner layout.Widget) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				var in []sliderInput
				select {
				case in = <-inputs:
				default:
				}
				for _, i := range in {
					if i.key != "" {
						router.Queue(key.Event{Name: i.key, State: key.Press})
						continue
					}
					e := pointer.Event{
						Kind:     i.kind,
						Source:   pointer.Mouse,
						Position: f32.Pt(float32(gtx.Dp(unit.Dp(i.x))), float32(gtx.Dp(sliderRowY))),
					}
					if i.kind != pointer.Release {
						e.Buttons = pointer.ButtonPrimary
					}
					router.Queue(e)
				}
				sgtx := gtx
				sgtx.Source = router.Source()
				d := inner(sgtx)
				router.Frame(gtx.Ops)
				f := sliderFrame{ts: size.SettingsTextSize(), knob: size.SettingsKnob()}
				if in != nil {
					moved.Store(true)
					inputFrames <- f
				} else {
					select {
					case otherFrames <- f:
					default:
					}
					if moved.Load() && f.ts == tokens.TextSizeLargest {
						settingsOnce.Do(func() { close(settingsDrewNew) })
					}
				}
				firstOnce.Do(func() { close(settingsFirst) })
				return d
			}
		})
	})
	defer restore()

	drawn := make(chan struct{})
	var once sync.Once
	main.OnConfigure(func() { once.Do(func() { close(drawn) }) })
	ended := make(chan error, 1)
	go func() { ended <- main.Render(mainLayer).Wait() }()
	select {
	case <-drawn:
	case err := <-ended:
		fmt.Printf("the run ended before the main window drew: %v\n", err)
		os.Exit(sliderChildNoWindow)
	case <-time.After(keyChildFirstFrame):
		fmt.Println("the main window drew no first frame")
		os.Exit(sliderChildNoWindow)
	}

	// The Settings item's Message opens the Settings window in the update.
	menu <- size.SettingsItem().Msg
	select {
	case <-settingsFirst:
	case <-time.After(keyChildFirstFrame):
		fmt.Printf("the Settings window drew no first frame; the update took %d openings\n", openings.Load())
		os.Exit(sliderChildNoWindow)
	}
	time.Sleep(keyChildSettle)
	settings := size.SettingsWindow()
	if settings == nil {
		fmt.Println("no Settings window is open")
		os.Exit(sliderChildNoWindow)
	}

	// act gives the input to a frame of its own, as an input that AppKit
	// delivers gives the window a frame, and returns what that frame saw.
	act := func(in ...sliderInput) sliderFrame {
		inputs <- in
		settings.Window().Invalidate()
		select {
		case f := <-inputFrames:
			return f
		case <-time.After(keyChildAction):
			fmt.Printf("the Settings window drew no frame for the input %v\n", in)
			os.Exit(sliderChildHung)
		}
		panic("unreachable")
	}
	// another asks for a frame with no input and returns what it saw.
	another := func(why string) sliderFrame {
		for len(otherFrames) > 0 {
			<-otherFrames
		}
		settings.Window().Invalidate()
		select {
		case f := <-otherFrames:
			return f
		case <-time.After(keyChildAction):
			fmt.Printf("the Settings window drew no frame %s\n", why)
			os.Exit(sliderChildHung)
		}
		panic("unreachable")
	}
	last := float32(tokens.TextSizeSteps - 1)

	switch scenario {
	case sliderChildMerged:
		if f := act(clickAt(sliderHighX)...); f.ts != 0 {
			fmt.Printf("the frame that moved the knob drew text size %d, want the platform's, 0\n", f.ts)
			os.Exit(sliderChildChanged)
		}
		for _, c := range []struct {
			name string
			drew chan struct{}
		}{{"the Settings window", settingsDrewNew}, {"the main window", mainDrewNew}} {
			select {
			case <-c.drew:
			case <-time.After(keyChildAction):
				fmt.Printf("%s did not draw the largest text size: the update took %d moves, the text size is %d\n",
					c.name, moves.Load(), held.Load())
				os.Exit(sliderChildStuck)
			}
		}
		if got := moves.Load(); got != 1 {
			fmt.Printf("the update took %d moves, want 1\n", got)
			os.Exit(sliderChildStuck)
		}
		fmt.Println("the update took the slider's Message and both windows drew the largest text size")
		os.Exit(sliderChildRan)

	case sliderChildUnmerged:
		for i, x := range []int32{sliderLowX, sliderMidX, sliderLowX, sliderMidX, sliderHighX} {
			f := act(clickAt(x)...)
			if f.ts != 0 {
				fmt.Printf("the frame of click %d drew text size %d, want the platform's, 0\n", i+1, f.ts)
				os.Exit(sliderChildChanged)
			}
		}
		// A frame after the five clicks shows that the Settings window still
		// draws.
		another("after the five clicks")
		if got := held.Load(); got != 0 {
			fmt.Printf("with the stream not merged the text size is %d, want the platform's, 0\n", got)
			os.Exit(sliderChildStuck)
		}
		if got := moves.Load(); got != 0 {
			fmt.Printf("with the stream not merged the update took %d moves, want 0\n", got)
			os.Exit(sliderChildStuck)
		}
		// The forward from the window to the stream runs on a goroutine of its
		// own, so the last Message can arrive after the frame. The check
		// looks at the queue without taking from it, and waits past an older
		// Message until the deadline. Each Message sets a text size, so the
		// queue holds one Message at each look.
		deadline := time.Now().Add(keyChildAction)
		for {
			q := size.Queued()
			if len(q) > 1 {
				fmt.Printf("the stream holds %d Messages %v, want one: an older Message that sets a text size stays\n", len(q), q)
				os.Exit(sliderChildStuck)
			}
			if len(q) == 1 {
				if got, sets := textsize.SetsTo(q[0]); sets && got == tokens.TextSizeLargest {
					break
				}
			}
			if time.Now().After(deadline) {
				fmt.Printf("by the deadline the stream holds %v, want the last click's Message, which sets %d\n",
					q, tokens.TextSizeLargest)
				os.Exit(sliderChildStuck)
			}
			time.Sleep(10 * time.Millisecond)
		}
		fmt.Println("the Settings window drew a frame for each click and after them, and the stream holds the last Message")
		os.Exit(sliderChildRan)

	case sliderChildLag:
		hold.Store(true)
		// A drag from the low end to the high end. The press gives the
		// slider the router's focus.
		steps := []struct {
			in   sliderInput
			want func(float32) bool
			name string
		}{
			{sliderInput{kind: pointer.Press, x: sliderLowX}, func(k float32) bool { return k == 0 }, "the press at the low end"},
			{sliderInput{kind: pointer.Move, x: sliderMidX}, func(k float32) bool { return k > 0 && k < last }, "the drag to the middle"},
			{sliderInput{kind: pointer.Move, x: sliderHighX}, func(k float32) bool { return k == last }, "the drag to the high end"},
			{sliderInput{kind: pointer.Release, x: sliderHighX}, func(k float32) bool { return k == last }, "the release at the high end"},
		}
		for _, s := range steps {
			if f := act(s.in); !s.want(f.knob) || f.ts != 0 {
				fmt.Printf("the frame of %s drew the knob at %v with text size %d, while the update holds\n", s.name, f.knob, f.ts)
				os.Exit(sliderChildBack)
			}
		}
		if f := another("after the drag"); f.knob != last {
			fmt.Printf("a frame after the drag drew the knob at %v, want %v, while the update holds\n", f.knob, last)
			os.Exit(sliderChildBack)
		}
		// The update lets go. Each frame until both windows draw the
		// largest text size keeps the knob at the high end.
		for len(otherFrames) > 0 {
			<-otherFrames
		}
		before := moves.Load()
		hold.Store(false)
		deadline := time.After(keyChildAction)
		for drew := 0; drew < 2; {
			select {
			case <-settingsDrewNew:
				settingsDrewNew = nil
				drew++
			case <-mainDrewNew:
				mainDrewNew = nil
				drew++
			case f := <-otherFrames:
				if f.knob != last {
					fmt.Printf("while the update took the drag's Messages a frame drew the knob at %v with text size %d, want %v\n", f.knob, f.ts, last)
					os.Exit(sliderChildBack)
				}
			case <-deadline:
				fmt.Printf("the windows did not both draw the largest text size: the update took %d moves, the text size is %d\n",
					moves.Load(), held.Load())
				os.Exit(sliderChildStuck)
			}
		}

		// The update held the press's Message. The stream dropped the drag's
		// Message for the middle for the one for the high end, so the update
		// takes two Messages, or one when the stream dropped the press's too.
		if got := moves.Load() - before; got < 1 || got > 2 {
			fmt.Printf("after the update let go it took %d of the drag's Messages, want 2: the press's and the last\n", got)
			os.Exit(sliderChildStuck)
		}

		// Two left arrow keys while the update holds give two steps.
		hold.Store(true)
		for i := range 2 {
			want := last - float32(i+1)
			if f := act(sliderInput{key: key.NameLeftArrow}); f.knob != want || f.ts != tokens.TextSizeLargest {
				fmt.Printf("the frame of left arrow %d drew the knob at %v with text size %d, want %v with %d\n",
					i+1, f.knob, f.ts, want, tokens.TextSizeLargest)
				os.Exit(sliderChildBack)
			}
		}
		for len(otherFrames) > 0 {
			<-otherFrames
		}
		hold.Store(false)
		target := tokens.TextSizeAt(int(last) - 2)
		until := time.Now().Add(keyChildAction)
		for tokens.TextSize(held.Load()) != target {
			if time.Now().After(until) {
				fmt.Printf("after two left arrows the text size is %d, want %d\n", held.Load(), target)
				os.Exit(sliderChildStuck)
			}
			time.Sleep(10 * time.Millisecond)
		}
		for len(otherFrames) > 0 {
			if f := <-otherFrames; f.knob != last-2 {
				fmt.Printf("while the update took the arrows' Messages a frame drew the knob at %v, want %v\n", f.knob, last-2)
				os.Exit(sliderChildBack)
			}
		}
		// The Settings window's layer gets the last Value on a goroutine of
		// its own, so a frame can draw the Value before it after held has
		// changed. The check waits for a frame that draws the target.
		for {
			f := another("after the arrows")
			if f.knob != last-2 {
				fmt.Printf("a frame after the arrows drew the knob at %v with text size %d, want %v\n", f.knob, f.ts, last-2)
				os.Exit(sliderChildBack)
			}
			if f.ts == target {
				break
			}
			if time.Now().After(until) {
				fmt.Printf("by the deadline no frame after the arrows drew text size %d, the last drew %d\n", target, f.ts)
				os.Exit(sliderChildStuck)
			}
		}
		fmt.Println("the knob stayed where the drag and the arrows put it while the update held, and the text size followed it")
		os.Exit(sliderChildRan)
	}
	fmt.Printf("no slider scenario %q\n", scenario)
	os.Exit(sliderChildStuck)
}

// runSliderChild runs the slider scenario named scenario in a child
// process and fails t unless the child exits with sliderChildRan.
func runSliderChild(t *testing.T, scenario string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(),
		2*keyChildFirstFrame+keyChildSettle+12*keyChildAction+15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), sliderChildEnv+"="+scenario)
	out, err := cmd.CombinedOutput()
	t.Logf("child: %s", out)
	if err == nil {
		return
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("running the child failed: %v", err)
	}
	if displayAsleep(out) {
		t.Skip("the display sleeps, so Gio opens no window: nothing here can be verified")
	}
	t.Fatalf("the child exited %d, want %d", exit.ExitCode(), sliderChildRan)
}

// A move of the Settings window's slider changes the text size through the
// application's update, and both windows draw the new text size. The
// slider adds its Message to the Settings window's frame. Render gives it
// to the window's Messages, the State gives it to its own stream, and the
// application's merge gives it to the update. The update gives it to
// State.Update, which gives a new Value to the stream. Each window's layer
// gets the Value, and Render gives each window a new frame. Nothing
// replaces the redraw.
//
// The test does not cover AppKit's delivery of a native pointer event to
// Gio's router: it queues the Gio pointer events on a router of its own,
// in a frame of the real Settings window.
func TestTheSettingsSliderChangesTheTextSizeThroughTheUpdate(t *testing.T) {
	runSliderChild(t, sliderChildMerged)
}

// When the application does not merge the State's Messages, the Settings
// window never waits for a reader. Five clicks get five frames and a frame
// follows them, the text size does not change, and the State's stream
// holds the last click's Message.
func TestTheSettingsWindowDrawsWhenNothingReadsItsMessages(t *testing.T) {
	runSliderChild(t, sliderChildUnmerged)
}

// While the application's update holds the slider's Messages, a drag and
// two arrow keys move the knob, and no frame draws it back. After the
// update lets go, the text size follows the knob, and both windows draw it.
//
// The test does not cover AppKit's delivery of native pointer and key
// events, AppKit's key window, or the focus that a native click gives: the
// events and the focus go through the test's own router. A stand-in channel
// gives the Settings item's Message in place of the menu bar. The test does
// not close and open the Settings window again, and it runs on macOS only.
func TestTheSettingsSliderKeepsItsPlaceWhileTheUpdateRuns(t *testing.T) {
	runSliderChild(t, sliderChildLag)
}
