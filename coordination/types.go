// Deprecated: use [github.com/vibrantgio/mvu/stream.Value] instead. That
// primitive is smaller and faster, has no subscriber ceiling, and its
// conflating write cannot be blocked by a consumer that stops draining.
//
// It is deliberately not a forwarder to stream.Value. A forwarder would
// compile everywhere and change delivery policy, subscriber ceiling and
// buffering under a signature that still type-checks; the rule is to break
// outright rather than deprecate quietly.
package coordination

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/reactivego/rx"
)

// The depth for Subjects that emit on every pointer event (drag, hover). It
// is sized to ~2×60 fps so the frame goroutine is never blocked under burst
// pointer events.
const BufCapPointer = 128

// The depth for infrequent coordination signals (dialog depth, focus owner,
// tooltip arbitration).
const BufCapSignal = 8

// It is a leak detector, not a backpressure control. Reaching it means that
// subscriptions are being created and never unsubscribed, and the limit
// makes that show up as ErrSubscriberLimit, which names the holders, rather
// than as unbounded goroutine and buffer growth. The value is deliberately
// well above any plausible live subscriber count (rx's own default
// subscription capacity is 32).
const MaxSubscribers = 64

// It is delivered as the subscription's error rather than panicking,
// matching how rx reports ErrOutOfSubjectSubscriptions.
var ErrSubscriberLimit = errors.Join(rx.Err, errors.New("coordination: Subject subscriber limit reached"))

// The Observer side is held by one producer. bufCap is the producer-side
// buffer depth, applied per subscription, and it must exceed the maximum
// burst.
//
// Delivery is asynchronous: a cross-component state change is visible on the
// frame after the emitting frame, which is imperceptible at ≥30 fps. Gesture
// accumulators (gesture.Drag, gesture.Hover, widget.Clickable) must live in
// the owning struct, not inside rx.Map closures that are regenerated on every
// Subject emission. Under burst, intermediate emissions are silently dropped:
// the mvu.Window atomic snapshot retains only the most recent layout.Widget
// closure before the next frame fires. Signals where every value is
// load-bearing (undo stacks, event logs) require a different mechanism.
//
// Deprecated: use [github.com/vibrantgio/mvu/stream.Value], which lives at
// tier 0 where every layer can use it, costs no goroutine while nobody is
// watching, has no subscriber ceiling, and cannot be blocked by a consumer
// that stops draining.
func Subject[T any](bufCap int) (rx.Observer[T], rx.Observable[T]) {
	h := &hub[T]{bufCap: bufCap}
	return h.emit, h.subscribe
}

// rx.Subject reuses a subscription entry only once that entry's cursor has
// been parked, and only the subscription's own receiver task parks it, which
// Unsubscribe cancels before it can run. Under a bare rx.Subject a slot is
// consumed for the life of the process, and the departed subscription's
// frozen cursor pins the ring buffer's window: once the producer has written
// bufCap more items, it blocks forever on whatever goroutine called it.
//
// So hub keeps its own registry of live subscriptions and gives each one a
// private single-subscriber rx.Subject, so that rx's scheduler backoff,
// trampoline support and one-frame-lag semantics are all still rx's, while
// the lifetime is this package's. The producer fans out to a snapshot of the
// list taken under the mutex and released before any delivery, so that a
// subscriber departing while the producer is blocked inside its buffer can
// always make progress.
type hub[T any] struct {
	bufCap int

	mu     sync.Mutex
	legs   []*leg[T]
	closed bool
	err    error
}

type leg[T any] struct {
	send     rx.Observer[T]
	site     string
	since    time.Time
	detached atomic.Bool
}

// The Observer side is held by one producer, as rx.Subject's is.
func (h *hub[T]) emit(next T, err error, done bool) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	if done {
		h.closed, h.err = true, err
	}
	legs := make([]*leg[T], len(h.legs))
	copy(legs, h.legs)
	if done {
		h.legs = nil
	}
	h.mu.Unlock()

	for _, l := range legs {
		if l.detached.Load() {
			continue
		}
		l.send(next, err, done)
	}
}

func (h *hub[T]) subscribe(observe rx.Observer[T], scheduler rx.Scheduler, subscriber rx.Subscriber) {
	h.mu.Lock()
	switch {
	case h.closed:
		err := h.err
		h.mu.Unlock()
		terminate(observe, scheduler, subscriber, err)
		return
	case len(h.legs) >= MaxSubscribers:
		err := fmt.Errorf("%w: %d of %d slots are held by live subscriptions; a slot is released only by Unsubscribe. Held by:\n%s",
			ErrSubscriberLimit, len(h.legs), MaxSubscribers, h.holdersLocked())
		h.mu.Unlock()
		terminate(observe, scheduler, subscriber, err)
		return
	}
	send, stream := rx.Subject[T](0, 0, h.bufCap, 1)
	l := &leg[T]{send: send, site: subscribeSite(), since: time.Now()}
	h.legs = append(h.legs, l)
	h.mu.Unlock()

	// The leg's own receiver task registers its cancellation on subscriber here.
	// Detach is registered after it, so by the time we close the leg its
	// receiver is already cancelled and the downstream observer sees no spurious
	// completion.
	stream(observe, scheduler, subscriber)
	subscriber.OnUnsubscribe(func() { h.detach(l) })
}

// Closing matters as much as removing: a producer parked inside a full leg
// buffer only returns once that buffer leaves the active state.
func (h *hub[T]) detach(l *leg[T]) {
	if l.detached.Swap(true) {
		return
	}
	h.mu.Lock()
	for i, x := range h.legs {
		if x == l {
			h.legs = append(h.legs[:i], h.legs[i+1:]...)
			break
		}
	}
	h.mu.Unlock()

	var zero T
	l.send(zero, nil, true)
}

// Callers must hold h.mu.
func (h *hub[T]) holdersLocked() string {
	type row struct {
		site   string
		count  int
		oldest time.Duration
	}
	order := make([]string, 0, len(h.legs))
	byRow := make(map[string]*row, len(h.legs))
	now := time.Now()
	for _, l := range h.legs {
		r, ok := byRow[l.site]
		if !ok {
			r = &row{site: l.site}
			byRow[l.site] = r
			order = append(order, l.site)
		}
		r.count++
		if age := now.Sub(l.since); age > r.oldest {
			r.oldest = age
		}
	}
	var b strings.Builder
	for _, site := range order {
		r := byRow[site]
		fmt.Fprintf(&b, "  %d× %s (oldest %s)\n", r.count, r.site, r.oldest.Round(time.Millisecond))
	}
	return strings.TrimRight(b.String(), "\n")
}

// It delivers err on the subscriber's own scheduler, exactly as rx.Subject
// reports ErrOutOfSubjectSubscriptions.
func terminate[T any](observe rx.Observer[T], scheduler rx.Scheduler, subscriber rx.Subscriber, err error) {
	runner := scheduler.Schedule(func() {
		if subscriber.Subscribed() {
			var zero T
			observe(zero, err, true)
		}
	})
	subscriber.OnUnsubscribe(runner.Cancel)
}

// Subscription is rare, so walking the stack here costs nothing that
// matters, and it is the difference between an error that names the leak and
// one that surfaces on a bystander.
func subscribeSite() string {
	var pcs [64]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	parts := make([]string, 0, 3)
	for len(parts) < 3 {
		f, more := frames.Next()
		if f.Function == "" && !more {
			break
		}
		if !strings.Contains(f.Function, "github.com/reactivego/") &&
			!strings.Contains(f.Function, "github.com/vibrantgio/components/coordination.") {
			parts = append(parts, fmt.Sprintf("%s (%s:%d)", shortFunc(f.Function), shortFile(f.File), f.Line))
		}
		if !more {
			break
		}
	}
	if len(parts) == 0 {
		return "unknown call site"
	}
	return strings.Join(parts, " ← ")
}

func shortFunc(fn string) string {
	if i := strings.LastIndex(fn, "/"); i >= 0 {
		return fn[i+1:]
	}
	return fn
}

func shortFile(file string) string {
	if i := strings.LastIndex(file, "/"); i > 0 {
		if j := strings.LastIndex(file[:i], "/"); j >= 0 {
			return file[j+1:]
		}
	}
	return file
}
