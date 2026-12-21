//go:build darwin

package textsize_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/app"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/reactivego/rx"

	"github.com/vibrantgio/components/textsize"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/tokens"
)

// A window needs app.Main on the process's main goroutine, and app.Main never
// returns. So the key scenario runs in a re-executed child process, as a plain
// goroutine, and reports through its exit status.
const keyChildEnv = "VGIO_TEXTSIZE_KEY_CHILD"

// A Go panic exits 2.
const (
	keyChildRan      = 0 // the update took the key's Message and the window drew the new text size
	keyChildStuck    = 3 // the key changed nothing, or the window did not draw again
	keyChildNoWindow = 4 // no window drew in time
	keyChildChanged  = 5 // the frame that read the key returned a changed text size
)

// The first frame and the settle are those of mvu/desktop's window scenarios.
// A new frame takes far less than a second, so a window that has not drawn
// again within five seconds has not drawn again at all.
const (
	keyChildFirstFrame = 20 * time.Second
	keyChildSettle     = 1 * time.Second
	keyChildAction     = 5 * time.Second
)

func TestMain(m *testing.M) {
	if os.Getenv(keyChildEnv) == "" {
		os.Exit(m.Run())
	}
	go keyChild()
	app.Main()
}

// The window's one layer does not follow the model, so only a new Value from
// State.Update gives the window a new frame.
//
// The child delivers Cmd-= as a Gio key event in a frame of the real window,
// through an input.Router of the test's own. A key that AppKit delivers goes
// through the window's own router, which no code outside Gio can reach.
func keyChild() {
	w := mvu.NewWindow(app.Title("text size key test"), app.Size(unit.Dp(360), unit.Dp(200)))
	size := textsize.New()
	var drew atomic.Int32

	var updated atomic.Int32
	update := func(n int, msg mvu.Message) (int, mvu.Command) {
		if m, ok := msg.(textsize.Message); ok {
			updated.Add(1)
			size.Update(m)
		}
		return n, mvu.DoNothing()
	}
	models, runner := mvu.Loop(w.Messages(),
		func() (int, mvu.Command) { return 0, mvu.DoNothing() }, update)
	defer runner.Unsubscribe()
	// The update runs once both the commands and the models are subscribed.
	modelsSub := models.Go()
	defer modelsSub.Unsubscribe()

	// The router and press are used only on the window's goroutine, in the
	// layer.
	keys := new(gioinput.Router)
	keyOps := new(op.Ops)
	var pressNext atomic.Bool
	var pressed atomic.Bool
	var readKey atomic.Int32 // the text size that the frame which read the key drew
	drewNew := make(chan struct{})
	var drewOnce sync.Once
	layer := rx.Map(size.Values(), func(v textsize.Value) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			press := pressNext.CompareAndSwap(true, false)
			if press {
				keys.Queue(key.Event{Name: "=", Modifiers: key.ModShortcut, State: key.Press})
			}
			kgtx := gtx
			kgtx.Source = keys.Source()
			textsize.Frame(kgtx)
			ts := v.TextSize()
			drew.Store(int32(ts))
			keyOps.Reset()
			keys.Frame(keyOps)
			if press {
				readKey.Store(int32(ts))
				pressed.Store(true)
			} else if pressed.Load() && ts == 1 {
				drewOnce.Do(func() { close(drewNew) })
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}
	})

	drawn := make(chan struct{})
	var once sync.Once
	w.OnConfigure(func() { once.Do(func() { close(drawn) }) })

	ended := make(chan error, 1)
	go func() { ended <- w.Render(layer).Wait() }()

	select {
	case <-drawn:
	case err := <-ended:
		fmt.Printf("the run ended before the window drew: %v\n", err)
		os.Exit(keyChildNoWindow)
	case <-time.After(keyChildFirstFrame):
		fmt.Println("no first frame")
		os.Exit(keyChildNoWindow)
	}
	time.Sleep(keyChildSettle)

	// The key arrives in a frame of its own, as a key that AppKit delivers
	// gives the window a frame.
	pressNext.Store(true)
	w.Window().Invalidate()

	select {
	case <-drewNew:
	case <-time.After(keyChildAction):
		fmt.Printf("the window did not draw text size 1: the update took %d Messages, the last frame drew text size %d, pressed=%v\n",
			updated.Load(), drew.Load(), pressed.Load())
		os.Exit(keyChildStuck)
	}
	if got := tokens.TextSize(readKey.Load()); got != 0 {
		fmt.Printf("the frame that read the key drew text size %d, want 0\n", got)
		os.Exit(keyChildChanged)
	}
	if got := updated.Load(); got != 1 {
		fmt.Printf("the update took %d Messages, want 1\n", got)
		os.Exit(keyChildStuck)
	}
	fmt.Println("the update took the key's Message and the window drew text size 1")
	os.Exit(keyChildRan)
}

// The test does not cover AppKit's delivery of a native key to Gio's router:
// it queues the Gio key event on a router of its own, in a frame of the real
// window.
func TestAKeyChangesTheTextSizeThroughTheUpdate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(),
		keyChildFirstFrame+keyChildSettle+keyChildAction+15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), keyChildEnv+"=1")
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
	t.Fatalf("the child exited %d, want %d", exit.ExitCode(), keyChildRan)
}

// While the display sleeps, Gio fails to create its display link, releases the
// new view in (*window).init, and the release panics on the view's empty
// handle. The test skips on this output only.
func displayAsleep(out []byte) bool {
	s := string(out)
	return strings.Contains(s, "panic: runtime/cgo: misuse of an invalid Handle") &&
		strings.Contains(s, "gioui.org/app.(*window).init(")
}
