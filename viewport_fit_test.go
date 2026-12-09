package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

type fitSpy struct {
	BaseWidget
	downX, downY float32
	downs        int
}

func (f *fitSpy) OnMouseDown(x, y float32, button int) bool {
	f.downX, f.downY = x, y
	f.downs++
	return true
}

func TestViewportFitScalesAndMapsInput(t *testing.T) {
	win := NewWindow()
	win.SetViewportFit(100, 100)
	spy := &fitSpy{BaseWidget: *NewBaseWidget()}
	spy.SetFrameRect(graphics.NewRect(0, 0, 100, 100))
	win.AddChild(spy)
	win.touchProfileSet = true

	canvas := graphics.NewCanvas(graphics.NewTestDevice(200, 100))
	win.Paint(canvas, graphics.NewRect(0, 0, 200, 100))

	if win.fitScale <= 0 || win.fitScale >= 1 {
		t.Fatalf("fit scale = %v, want a shrink to leave bottom breathing room", win.fitScale)
	}
	if win.fitY < 0 {
		t.Fatalf("fit offset y = %v", win.fitY)
	}
	// A tap in the middle of the actual surface maps to the middle of the
	// design scene, not to raw window pixels.
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.NewPoint(100, 50)})
	if spy.downs != 1 {
		t.Fatalf("scaled surface did not route the press (downs=%d)", spy.downs)
	}
	if spy.downX < 45 || spy.downX > 55 || spy.downY < 40 || spy.downY > 60 {
		t.Fatalf("press mapped to %v,%v; want near design centre", spy.downX, spy.downY)
	}
}
