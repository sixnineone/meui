package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestFrameStatsRecordAndSnapshot(t *testing.T) {
	var c windowFrameCounters
	c.record(0.1, 1.0, 2.0, 3.1)
	c.record(0.1, 3.0, 4.0, 7.1)
	s := c.snapshot()
	if s.FrameCount != 2 {
		t.Fatalf("frames=%d, want 2", s.FrameCount)
	}
	if s.PaintMs <= 0 || s.LayoutMs <= 0 || s.TotalMs <= 0 {
		t.Fatalf("EMAs must be positive after recording: %+v", s)
	}
	if s.PaintMaxMs != 4.0 || s.LayoutMaxMs != 3.0 || s.TotalMaxMs < 7.0 {
		t.Fatalf("maxima wrong: %+v", s)
	}
	// EMA moves toward the latest sample.
	if s.PaintMs <= 2.0 {
		t.Fatalf("paint EMA=%v should have moved above first sample 2.0", s.PaintMs)
	}
}

func TestWindowPaintRecordsFrameStats(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	dev := graphics.NewTestDevice(200, 200)
	canvas := graphics.NewCanvas(dev)
	win.Paint(canvas, graphics.NewRect(0, 0, 200, 200))
	st := win.FrameStats()
	if st.FrameCount < 1 {
		t.Fatalf("frame count=%d after one paint", st.FrameCount)
	}
	if st.TotalMs < 0 {
		t.Fatal("total EMA negative")
	}
}
