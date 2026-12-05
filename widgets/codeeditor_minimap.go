package widgets

import (
	"github.com/sixnineone/meui/graphics"
)

func mapWFor(width float32) float32 {
	if width < 240 {
		return 0
	}
	return 64
}

func (e *CodeEditor) scrollToMinimap(y, height float32) {
	if height <= 0 || len(e.lines) == 0 {
		return
	}
	_, lh, _ := e.metrics()
	total := float32(len(e.lines)) * lh
	frac := y / height
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	if e.host != nil {
		e.host.SetOffsets(0, frac*(total-height))
	}
	e.MarkForRedraw()
}

func (e *CodeEditor) paintMinimap(canvas *graphics.Canvas, rect graphics.Rect, contentW, mapW float32, ed *EditorTheme, sy, lh float32) {
	x := rect.X + contentW
	p := graphics.NewPaint()
	p.SetColor(ed.MinimapBackground)
	if p.Color() == 0 {
		p.SetColor(ed.GutterBackground)
	}
	canvas.DrawRect(graphics.NewRect(x, rect.Y, mapW, rect.Height), p)

	n := len(e.lines)
	if n == 0 {
		return
	}
	step := float32(1)
	if n > int(rect.Height) {
		step = float32(n) / rect.Height
	}
	ink := graphics.NewPaint()
	ink.SetColor(ed.MinimapSlider)
	if ink.Color() == 0 {
		ink.SetColor(ed.GutterText)
	}
	for row := float32(0); row < rect.Height; row += step {
		li := int(row * float32(n) / rect.Height)
		if li >= n {
			break
		}
		y := rect.Y + row
		line := e.lines[li]
		w := e.font.SimpleWidth(line)
		if w > mapW-14 {
			w = mapW - 14
		}
		if w > 1 {
			canvas.DrawRect(graphics.NewRect(x+6, y, w, 1), ink)
		}
	}
	// Viewport indicator.
	total := float32(n) * lh
	if total <= 0 {
		return
	}
	thumbH := rect.Height * rect.Height / total
	if thumbH < 8 {
		thumbH = 8
	}
	if thumbH > rect.Height {
		thumbH = rect.Height
	}
	thumbY := rect.Y + sy/total*rect.Height
	if thumbY+thumbH > rect.Y+rect.Height {
		thumbY = rect.Y + rect.Height - thumbH
	}
	vp := graphics.NewPaint()
	vp.SetColor(ed.MinimapSlider)
	if vp.Color() == 0 {
		vp.SetColor(ed.GutterBorder)
	}
	canvas.DrawRect(graphics.NewRect(x, thumbY, mapW, thumbH), vp)
}
