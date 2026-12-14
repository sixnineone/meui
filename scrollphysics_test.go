package meui

import (
	"math"
	"testing"
	"time"
)

func TestClampingPhysics(t *testing.T) {
	p := ClampingScrollPhysics()
	if a, e := p.ApplyBoundaryConditions(0, -50, 100); a != 0 || e != -50 {
		t.Fatalf("below zero: applied=%v excess=%v, want 0/-50", a, e)
	}
	if a, e := p.ApplyBoundaryConditions(0, 150, 100); a != 100 || e != 50 {
		t.Fatalf("past max: applied=%v excess=%v, want 100/50", a, e)
	}
	if a, e := p.ApplyBoundaryConditions(10, 40, 100); a != 40 || e != 0 {
		t.Fatalf("in range: applied=%v excess=%v, want 40/0", a, e)
	}
	if p.AllowsOverscroll() {
		t.Fatal("clamping must not allow overscroll")
	}
}

func TestBouncingPhysics(t *testing.T) {
	p := BouncingScrollPhysics()
	if !p.AllowsOverscroll() {
		t.Fatal("bouncing must allow overscroll")
	}
	// Small overscroll: applied grows but less than proposed; excess > 0.
	a, e := p.ApplyBoundaryConditions(100, 160, 100)
	if a <= 100 || a >= 160 {
		t.Fatalf("rubber band: applied=%v, want in (100,160)", a)
	}
	if e <= 0 {
		t.Fatalf("excess should be positive past max, got %v", e)
	}
	// Diminishing returns: doubling the push less than doubles travel.
	a2, _ := p.ApplyBoundaryConditions(100, 100+2*60, 100)
	if a2-100 >= 2*(a-100) {
		t.Fatalf("rubber band not diminishing: first=%v second=%v", a-100, a2-100)
	}
	// Below zero mirrors.
	an, en := p.ApplyBoundaryConditions(0, -60, 100)
	if an >= 0 || an <= -60 {
		t.Fatalf("below-zero rubber: applied=%v", an)
	}
	if en >= 0 {
		t.Fatalf("below-zero excess should be negative, got %v", en)
	}
	// Huge push saturates near the cap, excess carries the rest.
	ah, eh := p.ApplyBoundaryConditions(100, 1100, 100)
	if ah > 100+180 {
		t.Fatalf("cap respected: applied=%v", ah)
	}
	if eh < 800 {
		t.Fatalf("saturated excess should carry most of the push: %v", eh)
	}
	// In range: untouched.
	if a, e := p.ApplyBoundaryConditions(10, 40, 100); a != 40 || e != 0 {
		t.Fatalf("in range: applied=%v excess=%v", a, e)
	}
}

func TestNeverScrollable(t *testing.T) {
	p := NeverScrollablePhysics()
	if a, e := p.ApplyBoundaryConditions(30, 80, 100); a != 30 || e != 50 {
		t.Fatalf("never scrollable: applied=%v excess=%v, want 30/50", a, e)
	}
	if p.ShouldAcceptUserOffset() {
		t.Fatal("must reject user offset")
	}
}

func TestSpringBackSettles(t *testing.T) {
	var s SpringBack
	s.Start(-60, 0)
	if !s.Active {
		t.Fatal("spring should be active")
	}
	steps := 0
	for {
		_, running := s.Step(16 * time.Millisecond)
		steps++
		if !running {
			break
		}
		if steps > 300 {
			t.Fatal("spring did not settle in 300 frames")
		}
	}
	if s.Current != 0 {
		t.Fatalf("settled at %v, want 0", s.Current)
	}
	if steps < 5 {
		t.Fatalf("settled suspiciously fast (%d steps)", steps)
	}
	// Monotonic approach, no overshoot past target.
	var s2 SpringBack
	s2.Start(240, 100)
	prev := float32(math.Inf(1))
	for {
		v, running := s2.Step(16 * time.Millisecond)
		if v > prev {
			t.Fatalf("non-monotonic spring: %v after %v", v, prev)
		}
		prev = v
		if !running {
			break
		}
	}
}
