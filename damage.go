package meui

import (
	"github.com/sixnineone/meui/graphics"
)

// ---------------------------------------------------------------------------
// Damage tracking (RENDER-4 foundation).
//
// Widgets mark themselves damaged in MarkForRedraw (see widget.go);
// the window unions their frames (in window/root space) into a single
// damage rect. Hosts/backends may use it for scissored clears and
// partial repaints; the default path still clears full-surface every
// frame (see ClearWithViewport), because framebuffer retention across
// swap is a backend contract, not a given. DamageRect is cleared by
// MarkPainted (called by the host after a presented frame).
// ---------------------------------------------------------------------------

// noteDamaged records a widget as damaged (tree-walk-free union done
// lazily in DamageRect from the recorded set).
func (w *Window) noteDamaged(child Widget) {
	if w == nil || child == nil {
		return
	}
	if w.damaged == nil {
		w.damaged = make(map[Widget]struct{})
	}
	w.damaged[child] = struct{}{}
}

// DamageRect returns the union of frames (window space) of all widgets
// that requested repaint since the last MarkPainted, or the zero rect
// when nothing is damaged. The second result is false when the whole
// surface should be treated as damaged (unknown/invalid state).
func (w *Window) DamageRect() (graphics.Rect, bool) {
	if w == nil {
		return graphics.Rect{}, false
	}
	if len(w.damaged) == 0 {
		return graphics.Rect{}, true
	}
	var union graphics.Rect
	first := true
	for child := range w.damaged {
		fr := child.FrameRect()
		if fr.Width <= 0 || fr.Height <= 0 {
			continue
		}
		pt := graphics.NewPoint(fr.X, fr.Y)
		if p, ok := child.(interface {
			PointToRoot(float32, float32) graphics.Point
		}); ok {
			pt = p.PointToRoot(0, 0)
		}
		r := graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height)
		if first {
			union, first = r, false
		} else {
			union = unionUnion(union, r)
		}
	}
	if first {
		// Damaged widgets had no geometry (e.g. during construction):
		// treat the full frame as damaged.
		fr := w.FrameRect()
		return graphics.NewRect(fr.X, fr.Y, fr.Width, fr.Height), true
	}
	return union, true
}

func unionUnion(a, b graphics.Rect) graphics.Rect {
	x0 := minf(a.X, b.X)
	y0 := minf(a.Y, b.Y)
	x1 := maxf(a.X+a.Width, b.X+b.Width)
	y1 := maxf(a.Y+a.Height, b.Y+b.Height)
	return graphics.NewRect(x0, y0, x1-x0, y1-y0)
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// clearDamage resets the damaged set (called from MarkPainted).
func (w *Window) clearDamage() {
	w.damaged = nil
}
