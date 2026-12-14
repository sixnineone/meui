package meui

import (
	"fmt"
	"os"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/paintstyle"
)

// paintInspectorTree outlines widget bounds. It is opt-in and runs as the very
// last paint step, so it cannot change layout or input.
//
// MEUI_INSPECTOR=1 additionally paints the inspector panel: frame-budget
// counters (FRAME-3) and a shallow tree listing at the top-right, so a
// slow frame is attributable (layout vs paint) without a debugger.
func (w *Window) paintInspectorTree(canvas *graphics.Canvas) {
	if w == nil || canvas == nil {
		return
	}
	tree := os.Getenv("MEUI_INSPECTOR_TREE") == "1"
	panel := os.Getenv("MEUI_INSPECTOR") == "1"
	if !tree && !panel {
		return
	}
	if tree {
		walkInspector(w, canvas, 0)
	}
	if panel {
		w.paintInspectorPanel(canvas)
	}
}

// paintInspectorPanel draws the frame-stats strip + tree listing +
// the picked widget (click-to-select, DEV-3).
func (w *Window) paintInspectorPanel(canvas *graphics.Canvas) {
	// Picked-widget highlight first (under the panel itself).
	if p := w.inspectorPicked; p != nil {
		if v, ok := p.(interface{ Visible() bool }); ok && v.Visible() {
			fr := p.FrameRect()
			pt := graphics.NewPoint(fr.X, fr.Y)
			if pp, ok := p.(interface {
				PointToRoot(float32, float32) graphics.Point
			}); ok {
				pt = pp.PointToRoot(0, 0)
			}
			hl := graphics.NewPaint()
			hl.SetStyle(paintstyle.Stroke)
			hl.SetStrokeWidth(3)
			hl.SetColor(graphics.Color(0xFFFFCC00))
			canvas.DrawRect(graphics.NewRect(pt.X-1, pt.Y-1, fr.Width+2, fr.Height+2), hl)
		}
	}
	st := w.FrameStats()
	fr := w.FrameRect()
	const panelW = 300.0
	panelH := float32(180)
	x := fr.X + fr.Width - panelW - 8
	y := fr.Y + 8
	bg := graphics.NewPaint()
	bg.SetColor(graphics.Color(0xE61A1A22))
	canvas.DrawRect(graphics.NewRect(x, y, panelW, panelH), bg)
	border := graphics.NewPaint()
	border.SetStyle(paintstyle.Stroke)
	border.SetStrokeWidth(1)
	border.SetColor(graphics.Color(0xFF888899))
	canvas.DrawRect(graphics.NewRect(x, y, panelW, panelH), border)

	font := graphics.SystemFont
	ink := graphics.NewPaint()
	ink.SetColor(graphics.Color(0xFFFFFFFF))
	line := func(i int, s string) {
		txt := graphics.NewText(s, &graphics.TextDecoration{Font: font, OnBackgroundInk: ink.Color()})
		txt.Draw(canvas, x+8, y+18+float32(i)*16)
	}
	line(0, "MEUI INSPECTOR")
	jankPct := float64(0)
	if st.FrameCount > 0 {
		jankPct = float64(st.JankFrames) / float64(st.FrameCount) * 100
	}
	line(1, fmt.Sprintf("frames=%d total=%.2fms (max %.2f) jank=%d(%.1f%%) dmg=%.0f%%", st.FrameCount, st.TotalMs, st.TotalMaxMs, st.JankFrames, jankPct, st.DamagePct))
	line(2, fmt.Sprintf("layout=%.2fms (max %.2f) paint=%.2fms (max %.2f)", st.LayoutMs, st.LayoutMaxMs, st.PaintMs, st.PaintMaxMs))
	if st.SlowestPaintWidget != "" {
		line(3, fmt.Sprintf("slowest: %s %.2fms", st.SlowestPaintWidget, st.SlowestPaintMs))
	} else {
		line(3, fmt.Sprintf("ticker=%.2fms", st.TickerMs))
	}
	if p := w.inspectorPicked; p != nil {
		cr := p.FrameRect()
		path := StateKey(p)
		if path == "" {
			path = "?"
		}
		line(4, fmt.Sprintf("picked: %T path=%s %dx%d", p, path, int(cr.Width), int(cr.Height)))
	} else {
		line(4, "picked: (click a widget)")
	}

	// Shallow tree listing (depth <= 2) under the stats.
	count := 0
	var walk func(cur Widget, depth int)
	walk = func(cur Widget, depth int) {
		if cur == nil || depth > 2 || count >= 6 {
			return
		}
		prefix := ""
		for i := 0; i < depth; i++ {
			prefix += "  "
		}
		cr := cur.FrameRect()
		line(5+count, fmt.Sprintf("%s%T %dx%d", prefix, cur, int(cr.Width), int(cr.Height)))
		count++
		if c, ok := cur.(interface{ Children() []Widget }); ok {
			for _, ch := range c.Children() {
				walk(ch, depth+1)
			}
		}
	}
	walk(w, 0)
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
