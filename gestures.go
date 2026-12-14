package meui

import (
	"math"
	"time"

	"github.com/sixnineone/meui/graphics"
)

// ---------------------------------------------------------------------------
// Gesture system (Flutter-style arena + Android dispatch model)
//
// Flutter: every pointer-down opens an arena; recognizers join as members;
// the first to accept wins eagerly, otherwise the last member standing when
// the arena closes (pointer-up dispatch done) wins by default. Android:
// ViewGroup.onInterceptTouchEvent can steal a stream mid-flight when a
// pattern matches (touch slop + axis lock), which is the same eager-win
// moment. This file implements that negotiation once, centrally, so every
// scrollable widget speaks the same protocol instead of each inventing its
// own slop/axis/deferred-tap state machine:
//
//   - TapRecognizer: wins on pointer-up if still a member (never moved
//     past slop) — the deferred tap.
//   - PanRecognizer (scroll): wins eagerly once displacement crosses the
//     touch slop with a locked dominant axis; rejects taps.
//   - LongPressRecognizer: wins after the long-press timeout if the
//     pointer has not moved past slop.
//
// Recognizers are driven by Window.HandleEvent through GestureArena, keyed
// by pointer ID (0 for the synthesized primary pointer). Widgets opt in by
// implementing GestureRecognizerSource.ProposeGestures(hit) — or, more
// commonly, by being a PressOwner/DragClaimant, which the window translates
// into arena members so existing widgets keep working unchanged.
//
// Velocity: one VelocityTracker per pointer (least-squares fit over the
// last ~100ms of samples, Android VelocityTracker/Flutter model) replaces
// the per-widget EMA. Physics (fling decay) runs on the frame clock via
// Ticker (see animation.go), never on a fixed 16ms timer.
//
// QT QML note: Qt's MouseArea has no arena (explicit propagateComposedEvents
// + accepted flags); the arena here subsumes pasteurised propagation: every
// member sees pointer events until resolution, then only the winner (and
// bubble targets) do.
// ---------------------------------------------------------------------------

// GestureKind identifies a recognizer's claim on a pointer stream.
type GestureKind int

const (
	GestureTap GestureKind = iota
	GesturePan
	GestureLongPress
	GestureDrag // generic drag (sliders, splitters): eager on slop, any axis
	// GestureScale is the pinch recognizer (Flutter ScaleGestureRecognizer).
	// It is a team recognizer spanning two pointers, driven window-side
	// (see ScaleRecognizer) rather than as a per-pointer arena member;
	// the kind exists so arena outcomes can report it.
	GestureScale
	// GestureDoubleTap wins when a second tap lands inside the
	// double-tap window; the first tap is held (arena Hold) until the
	// window expires, mirroring Flutter's deferred single-tap.
	GestureDoubleTap
)

func (k GestureKind) String() string {
	switch k {
	case GestureTap:
		return "tap"
	case GesturePan:
		return "pan"
	case GestureLongPress:
		return "longPress"
	case GestureDrag:
		return "drag"
	case GestureScale:
		return "scale"
	case GestureDoubleTap:
		return "doubleTap"
	}
	return "unknown"
}

// PanRecognizer is the shared pan/scroll recognizer state ScrollPane and
// DelegateListView both drive: displacement from the press point, axis
// lock after slop, velocity samples for release. One implementation so
// nested scrollables cannot disagree about what "panning" means this frame.
type PanRecognizer struct {
	Active    bool
	Axis      int // 0 undecided, 1 horizontal, 2 vertical
	PressX    float32
	PressY    float32
	LastX     float32
	LastY     float32
	Tracker   VelocityTracker
	StartedAt time.Time
}

// Reset begins tracking a new press at (x,y,t).
func (r *PanRecognizer) Reset(x, y float32, t time.Time) {
	r.Active = false
	r.Axis = 0
	r.PressX, r.PressY = x, y
	r.LastX, r.LastY = x, y
	r.Tracker.Reset()
	r.Tracker.AddPosition(t, x, y)
	r.StartedAt = t
}

// Update feeds a move. Returns (crossedSlop, dx, dy) where dx/dy are the
// incremental deltas to apply this move (axis-locked once decided).
// crossedSlop is true exactly on the move that first wins the pan.
func (r *PanRecognizer) Update(x, y float32, t time.Time, slop float32) (bool, float32, float32) {
	r.Tracker.AddPosition(t, x, y)
	if !r.Active {
		dx, dy := x-r.PressX, y-r.PressY
		if dx*dx+dy*dy <= slop*slop {
			return false, 0, 0
		}
		r.Active = true
		if dx*dx > dy*dy {
			r.Axis = 1
		} else {
			r.Axis = 2
		}
		r.LastX, r.LastY = x, y
		// First winning move applies accumulated travel from the press
		// point so no pixels are lost between slop crossings.
		return true, r.PressX - x, r.PressY - y
	}
	dx, dy := r.LastX-x, r.LastY-y
	r.LastX, r.LastY = x, y
	if r.Axis == 1 {
		dy = 0
	} else if r.Axis == 2 {
		dx = 0
	}
	return false, dx, dy
}

// Velocity returns the release velocity along the locked axis (px/s,
// finger space: positive when the finger moved down/right, so content
// scrolls the opposite way — callers negate as they did before).
func (r *PanRecognizer) Velocity() (vx, vy float32) {
	vx, vy = r.Tracker.Velocity()
	if r.Axis == 1 {
		vy = 0
	} else if r.Axis == 2 {
		vx = 0
	}
	return vx, vy
}

// TouchSlop is the displacement (logical px) before a press becomes a pan.
// Matches Android's ViewConfiguration.getScaledTouchSlop semantics and the
// value the scroll widgets already used ad-hoc (8dp at this density scale
// is applied by callers via Window.TouchSlop() when set).
const TouchSlop = 8.0

// LongPressTimeout is how long a stationary press must hold before the
// long-press recognizer wins eagerly (Android ViewConfiguration).
const LongPressTimeout = 500 * time.Millisecond

// GestureMember is one arena participant. Exactly one of Accept/Reject is
// called, mirroring Flutter's GestureArenaMember contract.
type GestureMember interface {
	AcceptGesture(kind GestureKind)
	RejectGesture(kind GestureKind)
}

// gestureArenaState is one pointer's negotiation.
type gestureArenaState struct {
	members      []GestureMember
	kinds        []GestureKind
	open         bool
	held         bool
	pendingSweep bool
	eager        GestureMember // first member to accept while open
	eagerKind    GestureKind
	resolved     bool
}

// GestureArenaManager owns one arena per pointer ID.
type GestureArenaManager struct {
	arenas map[int]*gestureArenaState
}

// NewGestureArenaManager creates an empty arena manager.
func NewGestureArenaManager() *GestureArenaManager {
	return &GestureArenaManager{arenas: make(map[int]*gestureArenaState)}
}

// Add registers a member for a pointer. The arena opens on first add.
func (m *GestureArenaManager) Add(pointer int, member GestureMember, kind GestureKind) {
	if member == nil {
		return
	}
	st := m.arenas[pointer]
	if st == nil || st.resolved {
		st = &gestureArenaState{open: true}
		m.arenas[pointer] = st
	}
	if !st.open {
		// Late joiner after close: it can only win by eager accept
		// against a still-unresolved arena; append for sweep order.
	}
	st.members = append(st.members, member)
	st.kinds = append(st.kinds, kind)
}

// Close prevents new members and resolves if an eager winner exists or a
// single member remains (last-standing wins, deferred to sweep semantics).
func (m *GestureArenaManager) Close(pointer int) {
	st := m.arenas[pointer]
	if st == nil || st.resolved {
		return
	}
	st.open = false
	if st.eager != nil {
		m.resolveInFavor(pointer, st, st.eager)
		return
	}
	if len(st.members) == 0 {
		delete(m.arenas, pointer)
		return
	}
	if len(st.members) == 1 {
		m.resolveInFavor(pointer, st, st.members[0])
	}
	// >1 members, no eager winner: stays open for sweep on pointer-up.
}

// Sweep forces resolution: first member wins. Called after pointer-up
// dispatch completes (Flutter semantics).
func (m *GestureArenaManager) Sweep(pointer int) {
	st := m.arenas[pointer]
	if st == nil || st.resolved {
		return
	}
	if st.held {
		st.pendingSweep = true
		return
	}
	st.open = false
	if len(st.members) == 0 {
		delete(m.arenas, pointer)
		return
	}
	winner := st.members[0]
	m.resolveInFavor(pointer, st, winner)
}

// Hold prevents sweep until Release.
func (m *GestureArenaManager) Hold(pointer int) {
	if st := m.arenas[pointer]; st != nil {
		st.held = true
	}
}

// Release lifts a hold; a pending sweep then resolves immediately.
func (m *GestureArenaManager) Release(pointer int) {
	st := m.arenas[pointer]
	if st == nil {
		return
	}
	st.held = false
	if st.pendingSweep {
		m.Sweep(pointer)
	}
}

// Resolve lets a member claim victory (accepted=true) or concede
// (accepted=false). Eager accepts while open are recorded and win at close;
// rejects remove the member immediately (last-standing may win at close).
func (m *GestureArenaManager) Resolve(pointer int, member GestureMember, kind GestureKind, accepted bool) {
	st := m.arenas[pointer]
	if st == nil || st.resolved {
		return
	}
	idx := -1
	for i, mm := range st.members {
		if mm == member && st.kinds[i] == kind {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	if !accepted {
		st.members = append(st.members[:idx], st.members[idx+1:]...)
		st.kinds = append(st.kinds[:idx], st.kinds[idx+1:]...)
		if st.eager == member {
			st.eager = nil
		}
		member.RejectGesture(kind)
		if !st.open {
			if len(st.members) == 1 {
				m.resolveInFavor(pointer, st, st.members[0])
			} else if len(st.members) == 0 {
				delete(m.arenas, pointer)
			}
		}
		return
	}
	// accepted
	if st.open {
		if st.eager == nil {
			st.eager = member
			st.eagerKind = kind
		}
		return
	}
	m.resolveInFavor(pointer, st, member)
}

func (m *GestureArenaManager) resolveInFavor(pointer int, st *gestureArenaState, winner GestureMember) {
	if st.resolved {
		return
	}
	st.resolved = true
	winKind := GestureTap
	for i, mm := range st.members {
		if mm == winner {
			winKind = st.kinds[i]
			break
		}
	}
	// Capture then clear so re-entrant Resolve calls are no-ops.
	members := st.members
	kinds := st.kinds
	delete(m.arenas, pointer)
	// Losers first, then winner — Flutter rejects others before accepting
	// the winner in _resolveInFavorOf... actually Flutter rejects others
	// then accepts winner; widgets cancelling pressed state must run
	// before the winner's first move handling.
	for i, mm := range members {
		if mm != winner {
			mm.RejectGesture(kinds[i])
		}
	}
	winner.AcceptGesture(winKind)
}

// WinnerKind reports the kind of the current eager/default winner, if any.
func (m *GestureArenaManager) WinnerKind(pointer int) (GestureKind, bool) {
	st := m.arenas[pointer]
	if st == nil {
		return GestureTap, false
	}
	if st.eager != nil {
		return st.eagerKind, true
	}
	if len(st.members) == 1 && !st.open {
		return st.kinds[0], true
	}
	return GestureTap, false
}

// HasArena reports whether a pointer's arena is still negotiating.
func (m *GestureArenaManager) HasArena(pointer int) bool {
	st := m.arenas[pointer]
	return st != nil && !st.resolved
}

// arenaMember adapts a widget to the arena: losing a pan arena cancels
// its press (Android's ACTION_CANCEL to the child when the parent
// intercepts); winning replays nothing — moves already flowed through
// the press-forwarding path, so acceptance only un-cancels future
// cancellation and lets the owner keep the stream.
type arenaMember struct {
	w    Widget
	kind GestureKind
	win  *Window
}

func (m *arenaMember) AcceptGesture(kind GestureKind) {}

// RejectGesture implements GestureMember: a lost TAP releases the armed
// press on the tapped leaf widget (far-out mouse-up, the established
// cancel idiom). It must NEVER do that to a PressOwner: on a scroll
// list the tap member and the pan member wrap the SAME widget, so the
// far-out up cleared pressActive before the winning move was delivered
// — the device scroll regression (presses worked, lists never moved).
// For an owner, pan winning simply means "keep the stream"; the owner
// cancels its own tap selection from its slop logic on the move itself.
// A lost PAN likewise only repaints: calling the owner's full
// CancelPress zeroes its live press/pan state and stops its fling.
func (m *arenaMember) RejectGesture(kind GestureKind) {
	if m.win == nil {
		return
	}
	if kind == GestureTap {
		if _, isOwner := m.w.(PressOwner); !isOwner {
			if el, ok := m.w.(EventListener); ok {
				el.OnMouseUp(-1e6, -1e6, 0)
			}
			if pc, ok := m.w.(PressCanceller); ok {
				pc.CancelPress()
			}
		}
	}
	m.w.MarkForRedraw()
}

// GestureRecognizerSource is implemented by widgets that want explicit
// arena membership (their own recognizers). PressOwner widgets get the
// pan member automatically on touch-profile windows.
type GestureRecognizerSource interface {
	ProposeGestures() []GestureProposal
}

// GestureProposal is one recognizer a source offers for a press.
type GestureProposal struct {
	Kind   GestureKind
	Member GestureMember
}

// ---------------------------------------------------------------------------
// Scale (pinch) recognizer — Flutter ScaleGestureRecognizer model.
//
// Pinch is a team recognizer: it spans two pointers, so it cannot be a
// per-pointer arena member. The window drives one ScaleRecognizer: it
// arms when a second pointer goes down while a first is tracked, and
// delivers start/update/end to the nearest ScaleTarget ancestor of the
// focal point. Scale is relative to the spread when the second pointer
// landed (1.0 = unchanged), focal is the midpoint in window content
// coordinates. Once scale or focal drift crosses the slop-equivalent
// threshold the recognizer claims the stream: both pointers' arenas
// are rejected so taps/pans do not also fire.
// ---------------------------------------------------------------------------

// ScaleTarget receives pinch updates (image viewers, maps, canvases).
type ScaleTarget interface {
	OnScaleStart(focal graphics.Point)
	OnScaleUpdate(scale float32, focal graphics.Point)
	OnScaleEnd()
}

// ScaleRecognizer tracks two pointers and reports pinch geometry.
type ScaleRecognizer struct {
	Target   ScaleTarget
	active   bool // two pointers tracked
	claimed  bool // slop crossed; stream owned by the target
	p1, p2   int
	pos1     graphics.Point
	pos2     graphics.Point
	basePos1 graphics.Point
	basePos2 graphics.Point
	baseDist float64
	focal0   graphics.Point
}

// Arming reports whether two pointers are being tracked.
func (s *ScaleRecognizer) Arming() bool { return s != nil && s.active }

// Claimed reports whether the recognizer has won the stream.
func (s *ScaleRecognizer) Claimed() bool { return s != nil && s.claimed }

// Arm starts tracking a pointer pair. Returns false if already armed
// with a different pair.
func (s *ScaleRecognizer) Arm(target ScaleTarget, id1, id2 int, p1, p2 graphics.Point) bool {
	if s.active {
		return false
	}
	s.Target = target
	s.active = true
	s.claimed = false
	s.p1, s.p2 = id1, id2
	s.pos1, s.pos2 = p1, p2
	s.basePos1, s.basePos2 = p1, p2
	s.baseDist = math.Hypot(float64(p1.X-p2.X), float64(p1.Y-p2.Y))
	s.focal0 = graphics.Point{X: (p1.X + p2.X) / 2, Y: (p1.Y + p2.Y) / 2}
	return true
}

// PointerMoved updates one tracked pointer; returns true when this move
// should route to scale handling (claimed, or newly claiming).
func (s *ScaleRecognizer) PointerMoved(id int, p graphics.Point) bool {
	if !s.active {
		return false
	}
	if id == s.p1 {
		s.pos1 = p
	} else if id == s.p2 {
		s.pos2 = p
	} else {
		return s.claimed
	}
	if s.Target == nil {
		return false
	}
	focal := graphics.Point{X: (s.pos1.X + s.pos2.X) / 2, Y: (s.pos1.Y + s.pos2.Y) / 2}
	scale := s.Scale()
	if !s.claimed {
		dx := focal.X - s.focal0.X
		dy := focal.Y - s.focal0.Y
		spread := math.Abs(math.Hypot(float64(s.pos1.X-s.pos2.X), float64(s.pos1.Y-s.pos2.Y)) - s.baseDist)
		if spread <= TouchSlop && dx*dx+dy*dy <= TouchSlop*TouchSlop {
			return false
		}
		s.claimed = true
		s.Target.OnScaleStart(focal)
	}
	s.Target.OnScaleUpdate(scale, focal)
	return true
}

// Scale returns the current scale relative to the armed spread.
func (s *ScaleRecognizer) Scale() float32 {
	if s == nil || s.baseDist <= 0 {
		return 1
	}
	d := math.Hypot(float64(s.pos1.X-s.pos2.X), float64(s.pos1.Y-s.pos2.Y))
	return float32(d / s.baseDist)
}

// Focal returns the current midpoint.
func (s *ScaleRecognizer) Focal() graphics.Point {
	return graphics.Point{X: (s.pos1.X + s.pos2.X) / 2, Y: (s.pos1.Y + s.pos2.Y) / 2}
}

// Involves reports whether id is one of the tracked pointers.
func (s *ScaleRecognizer) Involves(id int) bool {
	return s != nil && s.active && (id == s.p1 || id == s.p2)
}

// PointerUp ends tracking for a pointer. Returns true if the recognizer
// had claimed (caller should fire OnScaleEnd exactly once).
func (s *ScaleRecognizer) PointerUp(id int) bool {
	if !s.active {
		return false
	}
	if id != s.p1 && id != s.p2 {
		return false
	}
	wasClaimed := s.claimed
	target := s.Target
	s.active = false
	s.claimed = false
	s.Target = nil
	if wasClaimed && target != nil {
		target.OnScaleEnd()
	}
	return wasClaimed
}

// Reset drops all tracking without callbacks (window teardown/cancel).
func (s *ScaleRecognizer) Reset() {
	s.active = false
	s.claimed = false
	s.Target = nil
}

// ---------------------------------------------------------------------------
// Double-tap recognizer (Flutter DoubleTapGestureRecognizer model).
//
// The window holds the first tap's arena (arena.Hold) for
// DoubleTapTimeout; a second press inside the window and slop radius
// rejects the held tap and fires OnDoubleTap on the hit. Expiry is
// driven by the frame ticker, not a goroutine timer.
// ---------------------------------------------------------------------------

// DoubleTapTimeout is how long the first tap waits for its partner.
const DoubleTapTimeout = 300 * time.Millisecond

// DoubleTapTarget receives double-tap hits (text word-select, zoom).
type DoubleTapTarget interface {
	OnDoubleTap(x, y float32)
}

// DoubleTapRecognizer is the window-side pending-tap state.
type DoubleTapRecognizer struct {
	Target   DoubleTapTarget
	Pointer  int
	X, Y     float32
	DownAt   time.Time
	Pending  bool
	elapsed  time.Duration
	cancel   func()
	onExpire func(pointer int)
}

// // ---------------------------------------------------------------------------
// VelocityTracker: least-squares velocity over recent samples (Android
// VelocityTracker / Flutter model). One per pointer, fed by Window on every
// move; queried once at release. Replaces per-widget EMA smoothing.
// ---------------------------------------------------------------------------

type velocitySample struct {
	t time.Time
	x float32
	y float32
}

// VelocityTracker estimates pointer velocity from timestamped samples.
type VelocityTracker struct {
	samples []velocitySample
}

// Window for the fit: samples older than this are dropped at query time.
const velocityWindow = 100 * time.Millisecond

// AddPosition records a sample (cheap; called on every move).
func (v *VelocityTracker) AddPosition(t time.Time, x, y float32) {
	v.samples = append(v.samples, velocitySample{t: t, x: x, y: y})
	if len(v.samples) > 64 {
		v.samples = v.samples[len(v.samples)-64:]
	}
}

// Reset clears all samples.
func (v *VelocityTracker) Reset() { v.samples = v.samples[:0] }

// Velocity returns the fitted velocity in px/s at the last sample.
// Least-squares linear fit over the window; falls back to the mean of
// per-interval velocities when the fit is degenerate. Zero when the
// pointer is stationary at the end (last interval >= pause horizon) —
// a held finger must not fling with stale speed (the classic bug).
func (v *VelocityTracker) Velocity() (vx, vy float32) {
	n := len(v.samples)
	if n < 2 {
		return 0, 0
	}
	last := v.samples[n-1]
	cutoff := last.t.Add(-velocityWindow)
	pts := v.samples
	for len(pts) > 0 && pts[0].t.Before(cutoff) {
		pts = pts[1:]
	}
	if len(pts) < 2 {
		return 0, 0
	}
	// Stationary tail: if the last movement is older than ~90ms before
	// the final sample time, velocity is zero (finger paused).
	if n >= 2 {
		prev := v.samples[n-2]
		if last.t.Sub(prev.t) > 90*time.Millisecond && (last.x == prev.x && last.y == prev.y) {
			return 0, 0
		}
	}
	t0 := float64(pts[0].t.UnixNano()) / 1e9
	var sx, sy, st, stt, sxt, syt float64
	var cnt float64
	for _, p := range pts {
		t := float64(p.t.UnixNano())/1e9 - t0
		sx += float64(p.x)
		sy += float64(p.y)
		st += t
		stt += t * t
		sxt += float64(p.x) * t
		syt += float64(p.y) * t
		cnt++
	}
	den := cnt*stt - st*st
	if math.Abs(den) < 1e-9 {
		// All samples at one instant: fall back to endpoint slope.
		a, b := pts[0], pts[len(pts)-1]
		dt := float64(b.t.Sub(a.t)) / float64(time.Second)
		if dt <= 0 {
			return 0, 0
		}
		return float32((b.x - a.x) / float32(dt)), float32((b.y - a.y) / float32(dt))
	}
	vx = float32((cnt*sxt - sx*st) / den)
	vy = float32((cnt*syt - sy*st) / den)
	return vx, vy
}

// ---------------------------------------------------------------------------
// Fling physics: exponential decay integrated on the FRAME clock.
// One implementation for every scrollable (ScrollPane, DelegateListView,
// VirtualList). Travel is capped (default: half the viewport height — the
// tuned constant from device feedback; faster releases decay sooner).
// ---------------------------------------------------------------------------

// FlingConfig tunes a fling instance.
type FlingConfig struct {
	// MaxTravelPx caps total travel; <=0 means viewport/2 (caller supplies).
	MaxTravelPx float32
	// MinVelocityPxS below which the fling stops.
	MinVelocityPxS float32
	// DecayPerSecond is the exponential decay rate (1/s). 0.92^60 ≈ e^-5.
	DecayPerSecond float32
}

// DefaultFlingConfig returns the tuned defaults.
func DefaultFlingConfig(viewportPx float32) FlingConfig {
	return FlingConfig{
		MaxTravelPx:    viewportPx * 0.5,
		MinVelocityPxS: 60,
		DecayPerSecond: 5.0,
	}
}

// Fling integrates a decaying velocity over frame durations.
// Step returns the displacement for dt and whether to continue.
type Fling struct {
	vel    float32 // signed px/s along the fling axis (caller splits axes)
	travel float32
	cfg    FlingConfig
	active bool
	done   bool
}

// Start begins a fling with the given signed velocity (px/s).
func (f *Fling) Start(vel float32, cfg FlingConfig) {
	f.vel = vel
	f.travel = 0
	f.cfg = cfg
	f.active = math.Abs(float64(vel)) >= float64(cfg.MinVelocityPxS)
	f.done = !f.active
}

// Active reports whether the fling is still integrating.
func (f *Fling) Active() bool { return f.active && !f.done }

// Stop cancels the fling immediately.
func (f *Fling) Stop() {
	f.active = false
	f.done = true
	f.vel = 0
}

// Velocity returns the current signed velocity.
func (f *Fling) Velocity() float32 { return f.vel }

// Step advances by dt seconds, returning the axis displacement to apply.
// Travel caps: once the cap is reached the remaining delta is truncated
// (and reported via the returned consumed fraction implicitly: callers
// hand the unconsumed remainder upwards as before).
func (f *Fling) Step(dt time.Duration) float32 {
	if !f.Active() {
		return 0
	}
	secs := float32(dt.Seconds())
	if secs <= 0 {
		secs = 1.0 / 60
	}
	d := f.vel * secs
	// Cap this step so cumulative travel never exceeds the limit.
	if f.cfg.MaxTravelPx > 0 {
		remain := f.cfg.MaxTravelPx - f.travel
		if remain <= 0 {
			f.Stop()
			return 0
		}
		if ad := float32(math.Abs(float64(d))); ad > remain {
			if d < 0 {
				d = -remain
			} else {
				d = remain
			}
		}
	}
	f.travel += float32(math.Abs(float64(d)))
	// Exponential decay: v *= exp(-k*dt).
	decay := f.cfg.DecayPerSecond
	if decay <= 0 {
		decay = 5.0
	}
	f.vel *= float32(math.Exp(float64(-decay * secs)))
	if math.Abs(float64(f.vel)) < float64(f.cfg.MinVelocityPxS) {
		f.Stop()
		return d
	}
	return d
}

// ---------------------------------------------------------------------------
// Circle/offset helpers shared by recognizers.
// ---------------------------------------------------------------------------

func gestureDist2(ax, ay, bx, by float32) float32 {
	dx, dy := ax-bx, ay-by
	return dx*dx + dy*dy
}

var _ = graphics.Point{}
