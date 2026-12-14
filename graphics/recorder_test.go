package graphics

import (
	"reflect"
	"testing"
)

func paintSampleScene(c *Canvas) {
	bg := NewPaint()
	bg.SetColor(RGBA(20, 20, 30, 255))
	c.ClearWithViewport(0xFF14141E, 0, 0, 200, 120)

	c.Save()
	c.Translate(10, 10)
	red := NewPaint()
	red.SetColor(RGBA(255, 0, 0, 255))
	c.DrawRect(NewRect(0, 0, 50, 30), red)
	c.DrawCircle(80, 15, 12, red)
	c.Restore()

	c.Save()
	c.Scale(2, 2)
	grn := NewPaint()
	grn.SetColor(RGBA(0, 200, 0, 255))
	grn.SetStyle(1) // stroke-ish; device records generically
	c.DrawLine(5, 5, 60, 5, grn)
	c.Restore()

	blue := NewPaint()
	blue.SetColor(RGBA(0, 0, 255, 255))
	p := NewPath()
	p.MoveTo(Point{X: 10, Y: 90})
	p.LineTo(Point{X: 90, Y: 90})
	p.LineTo(Point{X: 50, Y: 110})
	p.Close()
	c.DrawPath(p, blue)
	c.ClipRect(NewRect(0, 0, 100, 60), 0, false)
	c.DrawRect(NewRect(0, 0, 200, 120), blue)
	c.ResetClip()
}

func TestRecordingReplayMatchesDirect(t *testing.T) {
	// Direct: paint onto a TestDevice.
	direct := NewTestDevice(200, 120)
	paintSampleScene(NewCanvas(direct))

	// Recorded: paint through the recorder onto another TestDevice,
	// then replay the log onto a third.
	mid := NewTestDevice(200, 120)
	rec := NewRecordingDevice(mid)
	paintSampleScene(NewCanvas(rec))

	replayed := NewTestDevice(200, 120)
	rec.Replay(replayed)

	if !reflect.DeepEqual(direct.Calls, replayed.Calls) {
		t.Fatalf("op counts differ:\ndirect:  %v\nreplayed:%v", direct.Calls, replayed.Calls)
	}
	if direct.Total != replayed.Total {
		t.Fatalf("totals: direct=%d replayed=%d", direct.Total, replayed.Total)
	}
	if len(rec.Ops) == 0 {
		t.Fatal("recorder captured nothing")
	}
	// The recording device itself must have seen the same stream.
	if !reflect.DeepEqual(direct.Calls, mid.Calls) {
		t.Fatalf("forwarded stream differs:\ndirect: %v\nmid:    %v", direct.Calls, mid.Calls)
	}
}

func TestRecordingResetClearsLog(t *testing.T) {
	d := NewTestDevice(10, 10)
	rec := NewRecordingDevice(d)
	c := NewCanvas(rec)
	paint := NewPaint()
	paint.SetColor(RGBA(1, 2, 3, 255))
	c.DrawRect(NewRect(0, 0, 5, 5), paint)
	if len(rec.Ops) == 0 {
		t.Fatal("nothing recorded")
	}
	rec.Reset()
	if len(rec.Ops) != 0 {
		t.Fatalf("after Reset ops=%d, want 0", len(rec.Ops))
	}
}
