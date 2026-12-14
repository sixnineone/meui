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

	if win.fitScale <= 0 {
		t.Fatalf("fit scale = %v", win.fitScale)
	}
	if win.fitX > 0 || win.fitY > 0 {
		t.Fatalf("cover fit left a gutter: offset %v,%v", win.fitX, win.fitY)
	}
	// Cover scale=max(200/100,100/100)=2 with fitX=fitY=0, so the design
	// centre (50,50) sits at window (100,100) — the bottom half of the
	// design is cropped, never the top.
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.NewPoint(100, 100)})
	if spy.downs != 1 {
		t.Fatalf("scaled surface did not route the press (downs=%d)", spy.downs)
	}
	if spy.downX < 45 || spy.downX > 55 || spy.downY < 40 || spy.downY > 60 {
		t.Fatalf("press mapped to %v,%v; want near design centre", spy.downX, spy.downY)
	}
	if win.fitY != 0 {
		t.Fatalf("fitY=%v, want top-anchored 0", win.fitY)
	}
}
