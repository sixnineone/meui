package meui

import (
	"math"
	"time"
)

// ---------------------------------------------------------------------------
// Scroll physics (Flutter ScrollPhysics model).
//
// A ScrollPhysics decides what a scrollable does at its edges:
//
//   - ClampingScrollPhysics (Android default): offsets hard-clamp to
//     [0, max]; excess drag delta is reported unconsumed so an enclosing
//     scrollable can take it (nested-scroll handoff).
//   - BouncingScrollPhysics (iOS default): the user can drag past the
//     ends; the overscroll portion is rubber-banded (diminishing
//     returns, Flutter's applyBoundaryConditions curve) and springs
//     back into range on release. Excess is still reported to the
//     parent once the rubber band saturates, so nested panes compose.
//
// Widgets own a ScrollPhysics value (host-level for ScrollbarHost-backed
// views); the physics maps a proposed offset to the applied offset and
// reports the unconsumed remainder. Spring-back integration runs on the
// frame ticker (see ticker.go), never on a timer.
// ---------------------------------------------------------------------------

// ScrollPhysics decides edge behaviour for a scrollable axis.
type ScrollPhysics interface {
	// ApplyBoundaryConditions maps a proposed offset (px) into the
	// scrollable range [0, max], given the current offset and the
	// proposed delta already applied by the caller. It returns the
	// offset to apply and the unconsumed remainder of proposed
	// (positive = pushed past max, negative = pushed past 0) that the
	// caller may hand to an enclosing scrollable.
	ApplyBoundaryConditions(current, proposed, max float32) (applied, excess float32)

	// AllowsOverscroll reports whether offsets may leave [0, max] at
	// all (bouncing) — widgets use it to decide whether release needs
	// a spring-back pass.
	AllowsOverscroll() bool

	// ShouldAcceptUserOffset reports whether a user drag may change
	// the offset. NeverScrollable overrides to false.
	ShouldAcceptUserOffset() bool
}

// clampingPhysics is the Android-style hard clamp.
type clampingPhysics struct{}

func (clampingPhysics) ApplyBoundaryConditions(current, proposed, max float32) (float32, float32) {
	applied := proposed
	var excess float32
	if applied > max {
		excess = applied - max
		applied = max
	}
	if applied < 0 {
		excess = applied
		applied = 0
	}
	return applied, excess
}
func (clampingPhysics) AllowsOverscroll() bool       { return false }
func (clampingPhysics) ShouldAcceptUserOffset() bool { return true }

// ClampingScrollPhysics returns the hard-clamping physics (Android default).
func ClampingScrollPhysics() ScrollPhysics { return clampingPhysics{} }

// bouncingPhysics is the iOS-style elastic edge.
type bouncingPhysics struct {
	// Resistance is the rubber-band coefficient: the further past the
	// edge, the less of each additional pixel is applied. Flutter uses
	// an exponential friction curve; this mirrors its shape with a
	// single tuneable constant.
	Resistance float32
	// MaxOverscrollPx caps how far past an edge the content can be
	// dragged; beyond it, excess flows to the enclosing scrollable.
	MaxOverscrollPx float32
}

func (p bouncingPhysics) ApplyBoundaryConditions(current, proposed, max float32) (float32, float32) {
	r := p.Resistance
	if r <= 0 {
		r = 0.52
	}
	capPx := p.MaxOverscrollPx
	if capPx <= 0 {
		capPx = 180
	}
	var applied, excess float32
	switch {
	case proposed > max:
		over := proposed - max
		// Friction curve: each additional pixel is resisted more.
		// offset' = cap * (1 - exp(-over * r / cap)) saturates at cap.
		rubber := capPx * float32(1-math.Exp(-float64(over)*float64(r)/float64(capPx)))
		applied = max + rubber
		excess = over - rubber
		if applied > max+capPx {
			excess += applied - (max + capPx)
			applied = max + capPx
		}
	case proposed < 0:
		over := -proposed
		rubber := capPx * float32(1-math.Exp(-float64(over)*float64(r)/float64(capPx)))
		applied = -rubber
		excess = proposed + rubber // negative
		if applied < -capPx {
			excess += applied + capPx
			applied = -capPx
		}
	default:
		applied = proposed
	}
	return applied, excess
}
func (bouncingPhysics) AllowsOverscroll() bool         { return true }
func (b bouncingPhysics) ShouldAcceptUserOffset() bool { return true }

// BouncingScrollPhysics returns the elastic-edge physics (iOS default).
func BouncingScrollPhysics() ScrollPhysics { return bouncingPhysics{} }

// neverScrollablePhysics rejects all user offsets (programmatic only).
type neverScrollablePhysics struct{}

func (neverScrollablePhysics) ApplyBoundaryConditions(current, proposed, max float32) (float32, float32) {
	return current, proposed - current
}
func (neverScrollablePhysics) AllowsOverscroll() bool       { return false }
func (neverScrollablePhysics) ShouldAcceptUserOffset() bool { return false }

// NeverScrollablePhysics returns physics that ignores user scroll input.
func NeverScrollablePhysics() ScrollPhysics { return neverScrollablePhysics{} }

// ---------------------------------------------------------------------------
// Spring-back integration for overscrolled offsets.
// ---------------------------------------------------------------------------

// SpringBack integrates an out-of-range offset back to its edge with a
// critically-damped-ish exponential decay on the frame clock: each step
// moves the offset a fixed fraction of the remaining distance, so it
// settles asymptotically and snaps at the end.
type SpringBack struct {
	Current float32 // current offset (may be outside [0, max])
	Target  float32 // edge to return to
	Active  bool
	// Stiffness is the per-second decay rate (1/s). Higher = faster.
	Stiffness float32
}

// Start begins spring-back from current toward target.
func (s *SpringBack) Start(current, target float32) {
	s.Current = current
	s.Target = target
	s.Active = current != target
	if s.Stiffness <= 0 {
		s.Stiffness = 14
	}
}

// Step advances one frame; returns the new offset and whether the
// spring is still running.
func (s *SpringBack) Step(dt time.Duration) (float32, bool) {
	if !s.Active {
		return s.Current, false
	}
	if dt <= 0 {
		dt = 16 * time.Millisecond
	}
	k := s.Stiffness
	if k <= 0 {
		k = 14
	}
	remain := s.Target - s.Current
	decay := float32(math.Exp(-float64(k) * dt.Seconds()))
	s.Current = s.Target - remain*decay
	if math.Abs(float64(remain*decay)) < 0.5 {
		s.Current = s.Target
		s.Active = false
		return s.Current, false
	}
	return s.Current, true
}

// Stop cancels the spring.
func (s *SpringBack) Stop() {
	s.Active = false
}
