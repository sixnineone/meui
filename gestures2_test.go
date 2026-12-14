package meui

import (
	"testing"
	"time"

	"github.com/sixnineone/meui/graphics"
)

type scaleSpy struct {
	starts int
	ends   int
	scales []float32
	focals []graphics.Point
}

func (s *scaleSpy) OnScaleStart(f graphics.Point) { s.starts++ }
func (s *scaleSpy) OnScaleUpdate(scale float32, f graphics.Point) {
	s.scales = append(s.scales, scale)
	s.focals = append(s.focals, f)
}
func (s *scaleSpy) OnScaleEnd() { s.ends++ }

func TestScaleRecognizerLifecycle(t *testing.T) {
	var r ScaleRecognizer
	spy := &scaleSpy{}
	p1 := graphics.Point{X: 100, Y: 100}
	p2 := graphics.Point{X: 200, Y: 100}
	if !r.Arm(spy, 1, 2, p1, p2) {
		t.Fatal("arm failed")
	}
	if r.Scale() != 1 {
		t.Fatalf("initial scale=%v, want 1", r.Scale())
	}
	// Sub-slop move: no claim, no callbacks.
	if r.PointerMoved(2, graphics.Point{X: 203, Y: 101}) {
		t.Fatal("sub-slop move claimed")
	}
	if spy.starts != 0 {
		t.Fatal("started on sub-slop move")
	}
	// Spread to 2x: claims, starts, updates.
	if !r.PointerMoved(2, graphics.Point{X: 300, Y: 100}) {
		t.Fatal("spread move did not claim")
	}
	if spy.starts != 1 {
		t.Fatalf("starts=%d, want 1", spy.starts)
	}
	if got := r.Scale(); got < 1.9 || got > 2.1 {
		t.Fatalf("scale=%v, want ~2", got)
	}
	if len(spy.scales) == 0 {
		t.Fatal("no update delivered")
	}
	// Third pointer ignored.
	if r.PointerMoved(3, graphics.Point{X: 0, Y: 0}) != r.Claimed() {
		t.Fatal("untracked pointer changed claim state")
	}
	// Up ends once.
	if !r.PointerUp(2) {
		t.Fatal("pointer up should report claimed end")
	}
	if spy.ends != 1 {
		t.Fatalf("ends=%d, want 1", spy.ends)
	}
	if r.PointerUp(1) {
		t.Fatal("second up must not re-fire end")
	}
	if spy.ends != 1 {
		t.Fatalf("ends=%d after second up, want 1", spy.ends)
	}
}

func TestScaleRecognizerFocalDriftClaims(t *testing.T) {
	var r ScaleRecognizer
	spy := &scaleSpy{}
	r.Arm(spy, 1, 2, graphics.Point{X: 100, Y: 100}, graphics.Point{X: 200, Y: 100})
	// Both fingers translate together by 30px: scale ~1, focal drift > slop.
	r.PointerMoved(1, graphics.Point{X: 130, Y: 100})
	r.PointerMoved(2, graphics.Point{X: 230, Y: 100})
	if !r.Claimed() {
		t.Fatal("focal drift past slop should claim")
	}
	if got := r.Scale(); got < 0.99 || got > 1.01 {
		t.Fatalf("pure translation scale=%v, want ~1", got)
	}
}

type dtTapSpy struct{ taps int }

func (d *dtTapSpy) OnDoubleTap(x, y float32) { d.taps++ }

func TestDoubleTapRecognizerTimeoutAndFire(t *testing.T) {
	win := NewWindow()
	win.SetTouchProfile(true)
	hit := &dtWidget{}
	win.AddChild(hit)
	hit.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	win.ensureArena()

	now := time.Now()
	// First tap: down opens the arena (production path), up arms the hold.
	win.beginArenaPress(0, hit, 50, 50, now)
	win.trackPointerDown(0, hit, 50, 50, now)
	win.trackPointerUp(0, hit, 50, 50, now.Add(50*time.Millisecond))
	if !win.doubleTap.Pending {
		t.Fatal("double-tap not pending after first tap")
	}
	// Second tap inside window: fires.
	win.trackPointerDown(0, hit, 52, 51, now.Add(150*time.Millisecond))
	if hit.taps != 1 {
		t.Fatalf("double taps=%d, want 1", hit.taps)
	}
	if win.doubleTap.Pending {
		t.Fatal("pending must clear after fire")
	}
	// Fresh tap that expires: no fire.
	win.beginArenaPress(0, hit, 50, 50, now)
	win.trackPointerDown(0, hit, 50, 50, now)
	win.trackPointerUp(0, hit, 50, 50, now.Add(50*time.Millisecond))
	if !win.doubleTap.Pending {
		t.Fatal("pending expected before expiry")
	}
	for i := 0; i < 30; i++ {
		win.doubleTapTick(16 * time.Millisecond)
	}
	if win.doubleTap.Pending {
		t.Fatal("pending should expire after timeout")
	}
	if hit.taps != 1 {
		t.Fatalf("expiry must not fire double-tap, taps=%d", hit.taps)
	}
}

type dtWidget struct {
	BaseWidget
	taps int
}

func (d *dtWidget) OnDoubleTap(x, y float32) { d.taps++ }
func (d *dtWidget) DoubleTapTarget()         {}
