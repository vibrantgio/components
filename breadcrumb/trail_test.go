package breadcrumb_test

import (
	"context"
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/breadcrumb"
	"github.com/vibrantgio/components/golden"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

const (
	homeKey   = "/"
	designKey = "/design"
	tokensKey = "/design/tokens"
	assetsKey = "/assets"
)

func newTrail(t *testing.T) breadcrumb.TrailLayout {
	t.Helper()
	return breadcrumb.NewTrail(defaultShaper(t), breadcrumb.TrailProps{}, tokens.PlatformLight, tokens.Spacing, tokens.DefaultTypography.SystemFont)
}

func segments(fired map[string]int, pairs ...[2]string) []breadcrumb.Segment {
	segs := make([]breadcrumb.Segment, len(pairs))
	for i, p := range pairs {
		segs[i] = breadcrumb.Segment{Key: p[0], Title: p[1]}
		if i < len(pairs)-1 {
			key := p[0]
			segs[i].OnClick = func(_ layout.Context) { fired[key]++ }
		}
	}
	return segs
}

func driveTrail(w breadcrumb.TrailLayout, ops *op.Ops, r *gioinput.Router, size image.Point, segs []breadcrumb.Segment) layout.Dimensions {
	ops.Reset()
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size),
		Ops:         ops,
		Source:      r.Source(),
	}
	dims := w(gtx, segs)
	r.Frame(ops)
	return dims
}

// A press and a release are what a pointer click is to a
// widget.Clickable.
func clickAt(r *gioinput.Router, x int) {
	hit := f32.Pt(float32(x), float32(frameH)/2)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: hit, Source: pointer.Touch},
		pointer.Event{Kind: pointer.Release, Position: hit, Source: pointer.Touch},
	)
}

// Loose constraints are what make the answer the row's own width rather
// than the frame's.
func rowWidth(t *testing.T, shaper *text.Shaper, titles ...string) int {
	t.Helper()
	items := make([]breadcrumb.Item, len(titles))
	for i, l := range titles {
		items[i] = breadcrumb.Item{Title: l}
	}
	w := breadcrumb.Render(shaper, breadcrumb.Props{Items: items, Shaper: shaper},
		tokens.PlatformLight, tokens.Spacing, tokens.DefaultTypography.SystemFont)
	gtx := layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(1<<14, 1<<14)},
		Ops:         new(op.Ops),
	}
	return w(gtx).Size.X
}

// Derived from measured widths rather than from restated spacing
// constants: the separator's width is whatever two adjacent titles cost
// beyond the two titles alone.
func centreOf(t *testing.T, shaper *text.Shaper, i int, titles ...string) int {
	t.Helper()
	sep := rowWidth(t, shaper, titles[0], titles[0]) - 2*rowWidth(t, shaper, titles[0])
	x := 0
	for j := 0; j < i; j++ {
		x += rowWidth(t, shaper, titles[j]) + sep
	}
	return x + rowWidth(t, shaper, titles[i])/2
}

func TestTrailClickRoutesToItsSegment(t *testing.T) {
	shaper := defaultShaper(t)
	titles := []string{"Home", "Design", "Tokens"}

	for _, tc := range []struct {
		name string
		idx  int
		want map[string]int
	}{
		{"ancestor", 0, map[string]int{homeKey: 1}},
		{"parent", 1, map[string]int{designKey: 1}},
		{"current location", 2, map[string]int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fired := map[string]int{}
			segs := segments(fired,
				[2]string{homeKey, titles[0]},
				[2]string{designKey, titles[1]},
				[2]string{tokensKey, titles[2]},
			)
			w := breadcrumb.NewTrail(shaper, breadcrumb.TrailProps{}, tokens.PlatformLight, tokens.Spacing, tokens.DefaultTypography.SystemFont)

			r := new(gioinput.Router)
			ops := new(op.Ops)
			driveTrail(w, ops, r, frameSize, segs)

			clickAt(r, centreOf(t, shaper, tc.idx, titles...))
			driveTrail(w, ops, r, frameSize, segs)

			if len(fired) != len(tc.want) {
				t.Fatalf("fired=%v, want %v", fired, tc.want)
			}
			for k, n := range tc.want {
				if fired[k] != n {
					t.Errorf("fired[%q]=%d, want %d (all: %v)", k, fired[k], n, fired)
				}
			}
		})
	}
}

func TestTrailClickRoutesAfterReshuffle(t *testing.T) {
	shaper := defaultShaper(t)
	before := []string{"Home", "Design", "Tokens"}
	fired := map[string]int{}

	first := segments(fired,
		[2]string{homeKey, before[0]},
		[2]string{designKey, before[1]},
		[2]string{tokensKey, before[2]},
	)
	second := segments(fired,
		[2]string{homeKey, "Home"},
		[2]string{assetsKey, "Assets"},
		[2]string{designKey, "Design"},
	)

	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveTrail(w, ops, r, frameSize, first)

	clickAt(r, centreOf(t, shaper, 1, before...))
	driveTrail(w, ops, r, frameSize, second)

	if fired[designKey] != 1 {
		t.Errorf("click on Design fired %d time(s) for %q, want 1 (all: %v)", fired[designKey], designKey, fired)
	}
	if fired[assetsKey] != 0 {
		t.Errorf("Assets took over the clicked position and fired %d time(s); the click was on Design", fired[assetsKey])
	}
	if fired[homeKey] != 0 {
		t.Errorf("Home fired %d time(s); the click was on Design", fired[homeKey])
	}
}

func TestTrailClickSurvivesSegmentLeavingTrail(t *testing.T) {
	shaper := defaultShaper(t)
	before := []string{"Home", "Design", "Tokens"}
	fired := map[string]int{}

	first := segments(fired,
		[2]string{homeKey, before[0]},
		[2]string{designKey, before[1]},
		[2]string{tokensKey, before[2]},
	)
	second := segments(fired,
		[2]string{homeKey, "Home"},
		[2]string{assetsKey, "Assets"},
	)

	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveTrail(w, ops, r, frameSize, first)

	clickAt(r, centreOf(t, shaper, 1, before...))
	driveTrail(w, ops, r, frameSize, second)
	if fired[designKey] != 1 {
		t.Fatalf("Design fired %d time(s) after leaving the trail, want 1 (all: %v)", fired[designKey], fired)
	}

	driveTrail(w, ops, r, frameSize, second)
	driveTrail(w, ops, r, frameSize, second)
	if fired[designKey] != 1 {
		t.Errorf("Design fired %d time(s) over three frames, want 1", fired[designKey])
	}
	if len(fired) != 1 {
		t.Errorf("fired=%v, want only %q", fired, designKey)
	}
}

func inserted(fired map[string]int) []breadcrumb.Segment {
	return segments(fired,
		[2]string{homeKey, "Home"},
		[2]string{assetsKey, "Assets"},
		[2]string{designKey, "Design"},
		[2]string{tokensKey, "Tokens"},
	)
}

func TestTrailKeyboardFocusFollowsTheSegment(t *testing.T) {
	fired := map[string]int{}
	first := segments(fired,
		[2]string{homeKey, "Home"},
		[2]string{designKey, "Design"},
		[2]string{tokensKey, "Tokens"},
	)
	second := inserted(fired)

	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveTrail(w, ops, r, frameSize, first)

	// Only clickable segments take a focus stop, so the stops are Home then
	// Design; the current location has none.
	r.MoveFocus(key.FocusForward)
	driveTrail(w, ops, r, frameSize, first)
	r.MoveFocus(key.FocusForward)
	driveTrail(w, ops, r, frameSize, first)

	// widget.Clickable requires a matched Press and Release to register a
	// click.
	driveTrail(w, ops, r, frameSize, second)
	r.Queue(
		key.Event{Name: key.NameReturn, State: key.Press},
		key.Event{Name: key.NameReturn, State: key.Release},
	)
	driveTrail(w, ops, r, frameSize, second)

	if fired[designKey] != 1 {
		t.Errorf("Enter on the focused segment fired Design %d time(s), want 1 (all: %v)", fired[designKey], fired)
	}
	if fired[assetsKey] != 0 {
		t.Errorf("Enter fired Assets %d time(s); Assets inherited Design's position, not its focus", fired[assetsKey])
	}
}

func TestTrailHeldPressDoesNotNavigateSomewhereElse(t *testing.T) {
	shaper := defaultShaper(t)
	before := []string{"Home", "Design", "Tokens"}
	fired := map[string]int{}

	first := segments(fired,
		[2]string{homeKey, before[0]},
		[2]string{designKey, before[1]},
		[2]string{tokensKey, before[2]},
	)
	second := inserted(fired)

	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveTrail(w, ops, r, frameSize, first)

	hit := f32.Pt(float32(centreOf(t, shaper, 1, before...)), float32(frameH)/2)
	r.Queue(pointer.Event{Kind: pointer.Press, Position: hit, Source: pointer.Touch})
	driveTrail(w, ops, r, frameSize, second)
	r.Queue(pointer.Event{Kind: pointer.Release, Position: hit, Source: pointer.Touch})
	driveTrail(w, ops, r, frameSize, second)
	driveTrail(w, ops, r, frameSize, second)

	if len(fired) != 0 {
		t.Errorf("a press held across a reshuffle navigated: %v; want nothing", fired)
	}
}

func TestTrailGrowsAndShrinks(t *testing.T) {
	shaper := defaultShaper(t)
	fired := map[string]int{}

	deep := []string{"Home", "Design", "Tokens"}
	shallow := []string{"Home", "Design"}

	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)

	deepSegs := segments(fired,
		[2]string{homeKey, deep[0]},
		[2]string{designKey, deep[1]},
		[2]string{tokensKey, deep[2]},
	)
	shallowSegs := segments(fired,
		[2]string{homeKey, shallow[0]},
		[2]string{designKey, shallow[1]},
	)

	driveTrail(w, ops, r, frameSize, shallowSegs)
	clickAt(r, centreOf(t, shaper, 0, shallow...))
	driveTrail(w, ops, r, frameSize, deepSegs)
	clickAt(r, centreOf(t, shaper, 1, deep...))
	driveTrail(w, ops, r, frameSize, shallowSegs)

	if fired[homeKey] != 1 || fired[designKey] != 1 {
		t.Errorf("fired=%v, want one click each on %q and %q", fired, homeKey, designKey)
	}
	if fired[tokensKey] != 0 {
		t.Errorf("the current location fired %d time(s), want 0", fired[tokensKey])
	}
}

func TestTrailLiveRoutesAcrossTokenChange(t *testing.T) {
	shaper := defaultShaper(t)
	titles := []string{"Home", "Design", "Tokens"}
	fired := map[string]int{}
	segs := segments(fired,
		[2]string{homeKey, titles[0]},
		[2]string{designKey, titles[1]},
		[2]string{tokensKey, titles[2]},
	)

	th := theme.Default()
	th.Platform = rx.From(tokens.PlatformLight, tokens.PlatformDark)

	var emitted []breadcrumb.TrailLayout
	if err := breadcrumb.Trail(rx.Of(th), breadcrumb.TrailProps{Shaper: shaper}).
		Subscribe(context.Background(), func(next breadcrumb.TrailLayout, _ error, done bool) {
			if !done && next != nil {
				emitted = append(emitted, next)
			}
		}).Wait(); err != nil {
		t.Fatalf("Trail subscribe: %v", err)
	}
	if len(emitted) < 2 {
		t.Fatalf("a colour change emitted %d layout(s), want one per change", len(emitted))
	}

	r := new(gioinput.Router)
	ops := new(op.Ops)
	driveTrail(emitted[0], ops, r, frameSize, segs)

	clickAt(r, centreOf(t, shaper, 1, titles...))
	driveTrail(emitted[1], ops, r, frameSize, segs)

	if fired[designKey] != 1 {
		t.Errorf("across a colour change, Design fired %d time(s), want 1 (all: %v)", fired[designKey], fired)
	}
}

func TestTrailDrawsTheSameRowAsRender(t *testing.T) {
	shaper := defaultShaper(t)
	bg := color.NRGBA{R: 240, G: 240, B: 240, A: 255}
	fired := map[string]int{}
	segs := segments(fired,
		[2]string{homeKey, "Home"},
		[2]string{designKey, "Design"},
		[2]string{tokensKey, "Tokens"},
	)

	static := breadcrumb.Render(shaper, breadcrumb.Props{Items: trail(), Shaper: shaper},
		tokens.PlatformLight, tokens.Spacing, tokens.DefaultTypography.SystemFont)
	live := newTrail(t)

	fromRender := golden.Capture(t, frameSize, scene(static, bg))
	fromTrail := golden.Capture(t, frameSize, scene(func(gtx layout.Context) layout.Dimensions {
		return live(gtx, segs)
	}, bg))
	if n := golden.PixelDiff(fromRender, fromTrail); n != 0 {
		t.Errorf("the frame-time trail and Render differ in %d pixel(s); the row is meant to be the same row", n)
	}
}

func TestTrailEmptyRendersZero(t *testing.T) {
	w := newTrail(t)
	r := new(gioinput.Router)
	ops := new(op.Ops)
	if dims := driveTrail(w, ops, r, frameSize, nil); dims.Size != (image.Point{}) {
		t.Errorf("empty trail measured %v, want zero Dimensions", dims.Size)
	}
}
