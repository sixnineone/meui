package widgets

import (
	"math"
	"time"

	"github.com/sixnineone/meui"
)

// flingDistanceLimit caps one fling at well under three quarters of the
// screen. A drag that ends near the screen edge should never throw the content
// all the way to the other end.
func flingDistanceLimit(w meui.Widget, viewport float32) float32 {
	h := viewport
	if w != nil {
		if ww, ok := w.(interface{ Window() *meui.Window }); ok {
			if win := ww.Window(); win != nil {
				if wh := win.FrameRect().Height; wh > 0 {
					h = wh
				}
			}
		}
	}
	if h <= 0 {
		return 0
	}
	return h * 0.65
}

// flingVelocityIsFresh rejects the stale velocity left behind when a finger
// stops moving before it is lifted. Without this a paused drag still throws.
func flingVelocityIsFresh(last time.Time) bool {
	return !last.IsZero() && time.Since(last) <= 90*time.Millisecond
}

func clampFlingDelta(delta, remaining float32) float32 {
	if remaining <= 0 {
		return 0
	}
	if math.Abs(float64(delta)) > float64(remaining) {
		if delta < 0 {
			return -remaining
		}
		return remaining
	}
	return delta
}
