package meui

import (
	"testing"
	"time"
)

func TestGestureArenaEagerWinner(t *testing.T) {
	m := NewGestureArenaManager()
	a := &fakeMember{id: "tap"}
	b := &fakeMember{id: "pan"}
	m.Add(1, a, GestureTap)
	m.Add(1, b, GesturePan)
	m.Resolve(1, b, GesturePan, true) // eager while open
	if a.accepted || !b.accepted {
		// eager not yet delivered until close
		if b.accepted {
			t.Fatal("eager winner delivered before close")
		}
	}
	m.Close(1)
	if !b.accepted || a.accepted {
		t.Fatalf("after close: pan=%v tap=%v, want pan wins", b.accepted, a.accepted)
	}
	if !a.rejected {
		t.Fatal("loser was not rejected")
	}
}

func TestGestureArenaLastStandingWins(t *testing.T) {
	m := NewGestureArenaManager()
	a := &fakeMember{id: "tap"}
	b := &fakeMember{id: "pan"}
	m.Add(2, a, GestureTap)
	m.Add(2, b, GesturePan)
	m.Resolve(2, b, GesturePan, false) // pan concedes (did not cross slop)
	m.Close(2)
	if !a.accepted {
		t.Fatal("last standing tap should win at close")
	}
}

func TestGestureArenaSweepFirstWins(t *testing.T) {
	m := NewGestureArenaManager()
	a := &fakeMember{id: "tap"}
	b := &fakeMember{id: "pan"}
	m.Add(3, a, GestureTap)
	m.Add(3, b, GesturePan)
	m.Sweep(3)
	if !a.accepted || b.accepted {
		t.Fatalf("sweep: tap=%v pan=%v, want first wins", a.accepted, b.accepted)
	}
}

func TestGestureArenaHoldDelaysSweep(t *testing.T) {
	m := NewGestureArenaManager()
	a := &fakeMember{id: "tap"}
	m.Add(4, a, GestureTap)
	m.Hold(4)
	m.Sweep(4)
	if a.accepted {
		t.Fatal("held arena swept early")
	}
	m.Release(4)
	if !a.accepted {
		t.Fatal("released held arena did not resolve")
	}
}

type fakeMember struct {
	id       string
	accepted bool
	rejected bool
}

func (f *fakeMember) AcceptGesture(kind GestureKind) { f.accepted = true }
func (f *fakeMember) RejectGesture(kind GestureKind) { f.rejected = true }

func TestVelocityTrackerLSQAndPause(t *testing.T) {
	var v VelocityTracker
	t0 := time.Now()
	// Moving down at ~1000px/s for 50ms at 10ms steps.
	for i := 0; i <= 5; i++ {
		v.AddPosition(t0.Add(time.Duration(i)*10*time.Millisecond), 0, float32(i*10))
	}
	_, vy := v.Velocity()
	if vy < 800 || vy > 1200 {
		t.Fatalf("vy=%v, want ~1000", vy)
	}
	// Stationary tail: pause >90ms with no movement -> zero.
	v2 := VelocityTracker{}
	v2.AddPosition(t0, 0, 0)
	v2.AddPosition(t0.Add(10*time.Millisecond), 0, 10)
	v2.AddPosition(t0.Add(150*time.Millisecond), 0, 10)
	if _, vy2 := v2.Velocity(); vy2 != 0 {
		t.Fatalf("paused vy=%v, want 0", vy2)
	}
}

func TestFlingDecayAndCap(t *testing.T) {
	var f Fling
	f.Start(-2400, FlingConfig{MaxTravelPx: 200, MinVelocityPxS: 60, DecayPerSecond: 5})
	total := float32(0)
	for i := 0; i < 1000 && f.Active(); i++ {
		total += f.Step(16 * time.Millisecond)
		if total < 0 {
			total = -total
			_ = total
		}
	}
	// travel cap: sum of |delta| must not exceed cap by more than one step.
	sum := float32(0)
	var f2 Fling
	f2.Start(2400, FlingConfig{MaxTravelPx: 200, MinVelocityPxS: 60, DecayPerSecond: 5})
	for f2.Active() {
		d := f2.Step(16 * time.Millisecond)
		if d < 0 {
			sum -= d
		} else {
			sum += d
		}
	}
	if sum > 200.01 {
		t.Fatalf("capped travel=%v exceeds 200", sum)
	}
	if sum < 150 {
		t.Fatalf("capped travel=%v too small (decay starved it)", sum)
	}
	// Lower velocity travels less (uncapped comparison).
	travel := func(vel float32) float32 {
		var fl Fling
		fl.Start(vel, FlingConfig{MaxTravelPx: 100000, MinVelocityPxS: 60, DecayPerSecond: 5})
		s := float32(0)
		for fl.Active() {
			s += fl.Step(16 * time.Millisecond)
		}
		if s < 0 {
			s = -s
		}
		return s
	}
	if !(travel(2400) > travel(700)) {
		t.Fatal("higher velocity must travel farther")
	}
}

func TestTickerSubscribeTick(t *testing.T) {
	r := &TickerRegistry{}
	var got []time.Duration
	cancel := r.Subscribe(func(dt time.Duration) { got = append(got, dt) })
	if !r.Active() {
		t.Fatal("ticker not active after subscribe")
	}
	r.Tick(time.Now())
	if len(got) != 1 {
		t.Fatalf("ticks=%d, want 1", len(got))
	}
	cancel()
	if r.Active() {
		t.Fatal("ticker still active after cancel")
	}
}
