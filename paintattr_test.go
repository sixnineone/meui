package meui

import (
	"testing"
	"time"

	"github.com/sixnineone/meui/graphics"
)

// busyPanel burns a little CPU in Paint so attribution has something
// to measure deterministically (test device records ops cheaply, so
// busywork must be real work, not draw calls).
type busyPanel struct {
	Panel
	sink int
}

func (b *busyPanel) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	x := 0
	for i := 0; i < 20000; i++ {
		x += i * 31
	}
	b.sink = x
	b.Panel.Paint(canvas, rect)
}

func TestPaintAttributionOffByDefault(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	win.AddChild(NewPanel())
	dev := graphics.NewTestDevice(200, 200)
	t.Setenv("MEUI_INSPECTOR", "")
	win.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 200, 200))
	if len(win.paintTimes) != 0 {
		t.Fatal("attribution must be off without MEUI_INSPECTOR=1")
	}
	if got := win.FrameStats().SlowestPaintWidget; got != "" {
		t.Fatalf("slowest=%q with inspector off", got)
	}
}

func TestPaintAttributionFindsSlowestChild(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	fast := NewPanel()
	slow := &busyPanel{}
	slow.Panel = *NewPanel()
	win.AddChild(fast)
	win.AddChild(slow)

	dev := graphics.NewTestDevice(200, 200)
	canvas := graphics.NewCanvas(dev)
	t.Setenv("MEUI_INSPECTOR", "1")
	for i := 0; i < 5; i++ {
		win.Paint(canvas, graphics.NewRect(0, 0, 200, 200))
	}
	st := win.FrameStats()
	if st.SlowestPaintWidget == "" {
		t.Fatal("no slowest widget recorded")
	}
	if st.SlowestPaintWidget != "*meui.busyPanel" {
		t.Fatalf("slowest=%q, want *meui.busyPanel (fast=%v slow=%v)",
			st.SlowestPaintWidget, win.paintTimes[fast], win.paintTimes[slow])
	}
	if st.SlowestPaintMs <= 0 {
		t.Fatal("slowest ms must be positive")
	}
	_ = time.Now
}
