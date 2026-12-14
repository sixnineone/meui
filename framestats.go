package meui

import (
	"fmt"
	"math"
	"sync/atomic"
)

// ---------------------------------------------------------------------------
// Frame budget counters (FRAME-3 foundation).
//
// Flutter's scheduler exposes per-phase timings (build/layout/paint/
// raster) so a frame that blows its 16ms budget is attributable, not
// just slow. MeUI paints on one thread today; these counters give the
// same attribution: ticker integration, layout validation, and paint
// are timed in Window.Paint and kept as EMA + max + last values.
// ---------------------------------------------------------------------------

// FrameStats is a point-in-time copy of the window's frame counters.
type FrameStats struct {
	FrameCount  int64
	TickerMs    float64 // EMA of ticker-integration time
	LayoutMs    float64 // EMA of layout validation time
	PaintMs     float64 // EMA of content paint time
	TotalMs     float64 // EMA of whole Paint() time
	PaintMaxMs  float64 // worst paint since window creation
	LayoutMaxMs float64
	TotalMaxMs  float64
	// SlowestPaintWidget is the top-level child with the highest EMA
	// paint time while MEUI_INSPECTOR=1 attribution is on ("" when off).
	SlowestPaintWidget string
	SlowestPaintMs     float64
	// DamagePct is the percentage of the window surface covered by
	// the last frame's damage union (RENDER-4 accounting). 100 means
	// full-surface damage (the common case today).
	DamagePct float64
	// JankFrames counts frames whose total time exceeded the frame
	// budget (1000/targetFPS ms; default 16.7ms at 60fps).
	JankFrames int64
}

// frameCounters is the atomic backing store (paint may be observed
// from tests/other goroutines; single-writer in practice).
type windowFrameCounters struct {
	frames    atomic.Int64
	tickerEma atomic.Uint64 // float64 bits via Float64bits-style packing below
	layoutEma atomic.Uint64
	paintEma  atomic.Uint64
	totalEma  atomic.Uint64
	paintMax  atomic.Uint64
	layoutMax atomic.Uint64
	totalMax  atomic.Uint64
	// jank counts frames over the 16.7ms (60fps) budget.
	jank atomic.Int64
}

func emaUpdate(cur, sample float64) float64 {
	if cur == 0 {
		return sample
	}
	return cur*0.9 + sample*0.1
}

func (c *windowFrameCounters) record(tickerMs, layoutMs, paintMs, totalMs float64) {
	c.frames.Add(1)
	if totalMs > 16.7 {
		c.jank.Add(1)
	}
	upd := func(slot *atomic.Uint64, sample float64) {
		for {
			old := slot.Load()
			cur := math.Float64frombits(old)
			nv := emaUpdate(cur, sample)
			if slot.CompareAndSwap(old, math.Float64bits(nv)) {
				return
			}
		}
	}
	maxUpd := func(slot *atomic.Uint64, sample float64) {
		for {
			old := slot.Load()
			if sample <= math.Float64frombits(old) {
				return
			}
			if slot.CompareAndSwap(old, math.Float64bits(sample)) {
				return
			}
		}
	}
	upd(&c.tickerEma, tickerMs)
	upd(&c.layoutEma, layoutMs)
	upd(&c.paintEma, paintMs)
	upd(&c.totalEma, totalMs)
	maxUpd(&c.paintMax, paintMs)
	maxUpd(&c.layoutMax, layoutMs)
	maxUpd(&c.totalMax, totalMs)
}

func (c *windowFrameCounters) snapshot() FrameStats {
	get := func(slot *atomic.Uint64) float64 { return math.Float64frombits(slot.Load()) }
	return FrameStats{
		FrameCount:  c.frames.Load(),
		TickerMs:    get(&c.tickerEma),
		LayoutMs:    get(&c.layoutEma),
		PaintMs:     get(&c.paintEma),
		TotalMs:     get(&c.totalEma),
		PaintMaxMs:  get(&c.paintMax),
		LayoutMaxMs: get(&c.layoutMax),
		TotalMaxMs:  get(&c.totalMax),
	}
}

// FrameStats returns a copy of this window's frame counters.
func (w *Window) FrameStats() FrameStats {
	if w == nil {
		return FrameStats{}
	}
	st := w.frameStats.snapshot()
	// Damage percentage of the current (unpresented) damage union.
	if r, ok := w.DamageRect(); ok {
		fr := w.FrameRect()
		surf := fr.Width * fr.Height
		if surf > 0 {
			st.DamagePct = float64(r.Width*r.Height) / float64(surf) * 100
		}
	}
	st.JankFrames = w.frameStats.jank.Load()
	// Slowest top-level child by EMA paint time (inspector attribution).
	var bestW Widget
	var bestMs float64
	for child, ms := range w.paintTimes {
		if ms > bestMs {
			bestMs, bestW = ms, child
		}
	}
	if bestW != nil {
		st.SlowestPaintWidget = widgetTypeName(bestW)
		st.SlowestPaintMs = bestMs
	}
	return st
}

func widgetTypeName(w Widget) string {
	if w == nil {
		return ""
	}
	return fmt.Sprintf("%T", w)
}
