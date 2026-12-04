package meui

import (
	"testing"

	"github.com/sixnineone/meui/theme"
)

func TestWindowNeedsPaintAndMarkPainted(t *testing.T) {
	w := NewWindow()
	if !w.NeedsPaint() {
		t.Fatal("new window should need its first frame")
	}
	w.MarkPainted()
	if w.needsRedraw {
		t.Fatal("window redraw flag not cleared by MarkPainted")
	}
	child := NewBaseWidget()
	w.AddChild(child)
	child.MarkForRedraw()
	if !w.NeedsPaint() {
		t.Fatal("child redraw did not mark the window")
	}
	w.MarkPainted()
	if child.NeedsRedraw() {
		t.Fatal("child redraw flag was not cleared")
	}
}

func TestAnimationRequestsFrames(t *testing.T) {
	var requests int
	SetAnimationFrameRequester(func() { requests++ })
	defer SetAnimationFrameRequester(nil)

	a := &Animation{}
	a.Set(1, theme.Timing{DurationMS: 1000, Easing: theme.EaseLinear})
	if !a.Active() || requests == 0 {
		t.Fatalf("Set did not request a frame: active=%v requests=%d", a.Active(), requests)
	}
	before := requests
	a.Value()
	if requests <= before {
		t.Fatal("Value did not request the next animation frame")
	}
	a.Snap(1)
	if a.Active() {
		t.Fatal("Snap left animation active")
	}
}
