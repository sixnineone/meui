package meui

import (
	"sync"
	"time"

	"github.com/sixnineone/meui/platform"
)

// ---------------------------------------------------------------------------
// Frame ticker: the single clock for animations, flings and physics.
//
// Flutter's Ticker / Android's Choreographer post a callback per vsync.
// Everything time-based (Animation easing, Fling integration, Behavior)
// used to poll: animations re-wrote dirty flags from inside Paint, flings
// ran on a fixed 16ms InvokeTaskAfter timer (jitter vs the real vsync).
// The ticker fixes both: subscribers are notified once per presented
// frame with the real frame delta, and the render loop's idle gate keeps
// frames flowing while any subscriber is active.
//
// Registration is process-global (one UI thread by toolkit contract, like
// the rest of the toolkit). platform.InvokeTaskAfter remains for deferred
// work; the ticker is only for per-frame integration.
// ---------------------------------------------------------------------------

// TickerCallback receives the frame delta.
type TickerCallback func(dt time.Duration)

// tickerSub is one subscriber.
type tickerSub struct {
	id int
	fn TickerCallback
}

// TickerRegistry owns frame subscribers.
type TickerRegistry struct {
	mu   sync.Mutex
	subs []tickerSub
	next int
	last time.Time
}

// DefaultTicker is the process-wide ticker. Window paint drives it once
// per presented frame (see Window.Paint -> driveTicker).
var DefaultTicker = &TickerRegistry{}

// Subscribe registers fn; call the returned cancel to unregister.
func (r *TickerRegistry) Subscribe(fn TickerCallback) (cancel func()) {
	r.mu.Lock()
	id := r.next
	r.next++
	r.subs = append(r.subs, tickerSub{id: id, fn: fn})
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i, s := range r.subs {
			if s.id == id {
				r.subs = append(r.subs[:i], r.subs[i+1:]...)
				break
			}
		}
	}
}

// Active reports whether any subscriber is registered.
func (r *TickerRegistry) Active() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.subs) > 0
}

// Tick delivers one frame delta to all subscribers. Called by the window
// paint path (and by tests). The first tick after idle reports 16ms.
func (r *TickerRegistry) Tick(now time.Time) {
	r.mu.Lock()
	subs := append([]tickerSub(nil), r.subs...)
	dt := 16 * time.Millisecond
	if !r.last.IsZero() {
		dt = now.Sub(r.last)
		if dt <= 0 {
			dt = 16 * time.Millisecond
		}
		if dt > 250*time.Millisecond {
			dt = 250 * time.Millisecond
		}
	}
	r.last = now
	r.mu.Unlock()
	for _, s := range subs {
		s.fn(dt)
	}
}

// driveTicker is called once per presented frame by Window.Paint.
func driveTicker() {
	if DefaultTicker.Active() {
		DefaultTicker.Tick(time.Now())
		// Subscribers that keep animating request another frame through
		// the same gate Animation uses.
		requestAnimationFrame()
	}
}

// EnsureTickerFrame requests a frame when the ticker has subscribers, so a
// window that went idle mid-fling still gets its next integration step.
func EnsureTickerFrame() {
	if DefaultTicker.Active() {
		requestAnimationFrame()
	}
}

var _ = platform.InvokeTaskAfter
