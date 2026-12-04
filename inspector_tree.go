package meui

import (
	"os"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/paintstyle"
)

// paintInspectorTree outlines widget bounds. It is opt-in and runs as the very
// last paint step, so it cannot change layout or input.
func (w *Window) paintInspectorTree(canvas *graphics.Canvas) {
	if w == nil || canvas == nil || os.Getenv("MEUI_INSPECTOR_TREE") != "1" {
		return
	}
	walkInspector(w, canvas, 0)
}

func walkInspector(w Widget, canvas *graphics.Canvas, depth int) {
	if w == nil {
		return
	}
	if p, ok := w.(interface{ Visible() bool }); ok && !p.Visible() {
		return
	}
	fr := w.FrameRect()
	pt := graphics.NewPoint(fr.X, fr.Y)
	if p, ok := w.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt = p.PointToRoot(0, 0)
	}
	paint := graphics.NewPaint()
	paint.SetStyle(paintstyle.Stroke)
	paint.SetStrokeWidth(1)
	switch depth % 3 {
	case 0:
		paint.SetColor(graphics.Color(0xFFFF3B30))
	case 1:
		paint.SetColor(graphics.Color(0xFF34C759))
	default:
		paint.SetColor(graphics.Color(0xFF0A84FF))
	}
	canvas.DrawRect(graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height), paint)
	if c, ok := w.(interface{ Children() []Widget }); ok {
		for _, child := range c.Children() {
			walkInspector(child, canvas, depth+1)
		}
	}
}
