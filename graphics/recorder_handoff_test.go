package graphics

import (
	"sync"
	"testing"
)

// FRAME-3 seam hardening: the op log must be safe to hand from the
// recording (UI) goroutine to a replay (raster) goroutine. Paints and
// paths are deep-cloned at record time, so mutating the caller's
// originals afterwards must not change the recorded ops.
func TestRecordingHandoffIsolation(t *testing.T) {
	rec := NewRecordingDevice(NewTestDevice(200, 200))
	c := NewCanvas(rec)

	p := NewPaint()
	p.SetColor(0xFFFF0000)
	path := NewPath()
	path.MoveTo(Point{X: 10, Y: 10})
	path.LineTo(Point{X: 90, Y: 10})
	path.LineTo(Point{X: 90, Y: 90})
	path.Close()
	origPathOps := len(path.Ops())

	done := make(chan struct{})
	go func() {
		defer close(done)
		c.DrawPath(path, p)
		c.DrawRect(NewRect(20, 20, 30, 30), p)
	}()
	<-done

	// Mutate the originals after recording; the log must not move.
	p.SetColor(0xFF0000FF)
	path.MoveTo(Point{X: 150, Y: 150})

	var pathOps int
	for _, op := range rec.Ops {
		if op.Paint != nil && op.Paint.Color() != 0xFFFF0000 {
			t.Fatalf("recorded paint mutated: color=%08x want ffff0000", op.Paint.Color())
		}
		if op.Path != nil {
			pathOps = len(op.Path.Ops())
		}
	}
	if pathOps != origPathOps {
		t.Fatalf("recorded path ops=%d, want %d (clone isolation)", pathOps, origPathOps)
	}
	if len(rec.Ops) == 0 {
		t.Fatal("recorder captured nothing")
	}

	// Replay on another goroutine into a fresh device; call stream
	// must match a direct paint of the original scene.
	dst := NewTestDevice(200, 200)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		rec.Replay(dst)
	}()
	wg.Wait()

	ref := NewTestDevice(200, 200)
	rc := NewCanvas(ref)
	p2 := NewPaint()
	p2.SetColor(0xFFFF0000)
	path2 := NewPath()
	path2.MoveTo(Point{X: 10, Y: 10})
	path2.LineTo(Point{X: 90, Y: 10})
	path2.LineTo(Point{X: 90, Y: 90})
	path2.Close()
	rc.DrawPath(path2, p2)
	rc.DrawRect(NewRect(20, 20, 30, 30), p2)

	if dst.Total != ref.Total {
		t.Fatalf("replay total=%d direct=%d", dst.Total, ref.Total)
	}
	for op, n := range ref.Calls {
		if dst.Calls[op] != n {
			t.Fatalf("op %s: replay=%d direct=%d", op, dst.Calls[op], n)
		}
	}
}
