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
)

// What the slider child's exit statuses mean to the parent. A Go panic
// exits 2.
const (
	sliderChildRan      = 0 // the scenario's outcome holds
	sliderChildStuck    = 3 // the text size or a window did not do what the scenario wants
	sliderChildNoWindow = 4 // a window did not draw in time
	sliderChildChanged  = 5 // the frame that moved the knob returned a changed text size
	sliderChildHung     = 6 // the Settings window drew no frame for a move
)

// The slider's high end and low end in the Settings window, in dp: the row
// is 40 dp tall under a 20 dp margin, and the slider runs from x 128 to
// x 368.
const (
	sliderHighX = 346
	sliderLowX  = 146
	sliderRowY  = 40
)

// sliderChild opens a real main window and, through the application's
// update, the real Settings window. The main window's content calls
// State.Frame once each frame. Neither window's layer follows the model, so
// only State.Update asks a window to draw again.
//
// The child presses and releases the pointer on the Settings window's
// slider as Gio pointer events, in a frame of the real Settings window,
// through an input.Router of the test's own. The router reads the real
// frame's operations, so it finds the slider where the frame drew it.
//
// With merged, the application merges State.Messages into its loop. One
// press at the slider's high end must reach the update, change the text
// size to the largest, and make both windows draw it.
//
// Without merged, five presses in five frames must each get a frame of
// the Settings window, and a frame after them must follow. Three unread
// Messages fill the places where a Message can wait: the window's channel,
// the forward and the State's stream. So a Settings window that waits for a
// reader draws no frame for the fifth press. The text size stays the
// platform's, and the State's stream holds the last press's Message only:
// the last press is the only one at the high end.
func sliderChild(merged bool) {
	main := mvu.NewWindow(app.Title("text size slider test"), app.Size(unit.Dp(360), unit.Dp(200)))
	size := textsize.New(main)

	var openings, moves atomic.Int32
	update := func(n int, msg mvu.Message) (int, mvu.Command) {
		if m, ok := msg.(textsize.Message); ok {
			if msg == size.SettingsItem().Msg {
				openings.Add(1)
			} else {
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
	if merged {
		streams = append(streams, size.Messages())
	}
	models, runner := mvu.Loop(rx.Merge(streams...),
		func() (int, mvu.Command) { return 0, mvu.DoNothing() }, update)
	defer runner.Unsubscribe()
	modelsSub := models.Go()
	defer modelsSub.Unsubscribe()

	// moved is set by the Settings window's frame that takes the first
	// press. A window that draws the largest text size after it has drawn
	// the update's change.
	var moved atomic.Bool
	mainDrewNew := make(chan struct{})
	var mainOnce sync.Once
	mainLayer := rx.Of[layout.Widget](func(gtx layout.Context) layout.Dimensions {
		if ts := size.Frame(gtx); moved.Load() && ts == tokens.TextSizeLargest {
			mainOnce.Do(func() { close(mainDrewNew) })
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})

	// The router and the press are used only on the Settings window's
	// goroutine. pressX asks the next frame to press at that x, in dp.
	router := new(gioinput.Router)
	var pressX atomic.Int32
	pressFrames := make(chan tokens.TextSize, 8) // the text size each press frame returned
	otherFrames := make(chan struct{}, 64)       // a signal for each frame with no press
	settingsFirst := make(chan struct{})
	settingsDrewNew := make(chan struct{})
	var firstOnce, settingsOnce sync.Once
	restore := textsize.RenderSettingsThrough(func(layer rx.Observable[layout.Widget]) rx.Observable[layout.Widget] {
		return rx.Map(layer, func(inner layout.Widget) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				x := pressX.Swap(0)
				if x != 0 {
					pos := f32.Pt(float32(gtx.Dp(unit.Dp(x))), float32(gtx.Dp(sliderRowY)))
					router.Queue(
						pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos},
						pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos},
					)
				}
				sgtx := gtx
				sgtx.Source = router.Source()
				d := inner(sgtx)
				router.Frame(gtx.Ops)
				ts := size.TextSize()
				if x != 0 {
					moved.Store(true)
					pressFrames <- ts
				} else {
					select {
					case otherFrames <- struct{}{}:
					default:
					}
					if moved.Load() && ts == tokens.TextSizeLargest {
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

	// press moves the knob in a frame of its own, as a press that AppKit
	// delivers gives the window a frame, and waits for that frame.
	press := func(x int32) {
		pressX.Store(x)
		settings.Window().Invalidate()
		select {
		case ts := <-pressFrames:
			if ts != 0 {
				fmt.Printf("the frame that moved the knob returned text size %d, want the platform's, 0\n", ts)
				os.Exit(sliderChildChanged)
			}
		case <-time.After(keyChildAction):
			fmt.Printf("the Settings window drew no frame for the press at x %d\n", x)
			os.Exit(sliderChildHung)
		}
	}

	if merged {
		press(sliderHighX)
		for _, c := range []struct {
			name string
			drew chan struct{}
		}{{"the Settings window", settingsDrewNew}, {"the main window", mainDrewNew}} {
			select {
			case <-c.drew:
			case <-time.After(keyChildAction):
				fmt.Printf("%s did not draw the largest text size: the update took %d moves, the text size is %d\n",
					c.name, moves.Load(), size.TextSize())
				os.Exit(sliderChildStuck)
			}
		}
		if got := moves.Load(); got != 1 {
			fmt.Printf("the update took %d moves, want 1\n", got)
			os.Exit(sliderChildStuck)
		}
		fmt.Println("the update took the slider's Message and both windows drew the largest text size")
		os.Exit(sliderChildRan)
	}

	for _, x := range []int32{sliderLowX, sliderLowX, sliderLowX, sliderLowX, sliderHighX} {
		press(x)
	}
	// A frame after the five presses shows that the Settings window still
	// draws.
	for len(otherFrames) > 0 {
		<-otherFrames
	}
	settings.Window().Invalidate()
	select {
	case <-otherFrames:
	case <-time.After(keyChildAction):
		fmt.Println("the Settings window drew no frame after the five presses")
		os.Exit(sliderChildHung)
	}
	if got := size.TextSize(); got != 0 {
		fmt.Printf("with the stream not merged the text size is %d, want the platform's, 0\n", got)
		os.Exit(sliderChildStuck)
	}
	if got := moves.Load(); got != 0 {
		fmt.Printf("with the stream not merged the update took %d moves, want 0\n", got)
		os.Exit(sliderChildStuck)
	}
	// The forward from the window to the stream runs on a goroutine of its
	// own, so the last Message can arrive after the frame.
	want := textsize.SetMessage(tokens.TextSizeLargest)
	deadline := time.Now().Add(keyChildAction)
	for {
		m, ok := size.Pending()
		if ok && m == want {
			break
		}
		if ok || time.Now().After(deadline) {
			fmt.Printf("the stream holds %v (%v), want the last press's Message %v\n", m, ok, want)
			os.Exit(sliderChildStuck)
		}
		time.Sleep(10 * time.Millisecond)
	}
	fmt.Println("the Settings window drew a frame for each press and after them, and the stream holds the last Message")
	os.Exit(sliderChildRan)
}

// runSliderChild runs the slider scenario named scenario in a child
// process and fails t unless the child exits with sliderChildRan.
func runSliderChild(t *testing.T, scenario string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(),
		2*keyChildFirstFrame+keyChildSettle+5*keyChildAction+15*time.Second)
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
// State.Update, which asks both windows to draw again. Nothing replaces
// the redraw.
//
// The test does not cover AppKit's delivery of a native pointer event to
// Gio's router: it queues the Gio pointer events on a router of its own,
// in a frame of the real Settings window. It also does not cover a drag:
// one press and its release move the knob.
func TestTheSettingsSliderChangesTheTextSizeThroughTheUpdate(t *testing.T) {
	runSliderChild(t, sliderChildMerged)
}

// When the application does not merge the State's Messages, the Settings
// window never waits for a reader. Five moves of the knob get five frames
// and a frame follows them, the text size does not change, and the
// State's stream holds the last Message only.
func TestTheSettingsWindowDrawsWhenNothingReadsItsMessages(t *testing.T) {
	runSliderChild(t, sliderChildUnmerged)
}
