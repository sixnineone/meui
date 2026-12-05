package widgets

// Shared helpers for the composite catalog widgets. They deliberately use the
// active theme at paint time so a theme switch does not need a rebuild.

import (
	"strings"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/paintstyle"
	"github.com/sixnineone/meui/theme"
)

func catalogFont(size float32, bold bool) graphics.Font {
	th := theme.DefaultTheme
	f := th.BaseFont
	if f == nil {
		f = graphics.SystemFont
	}
	if f == nil {
		return nil
	}
	if size <= 0 {
		size = th.FontSizeMedium
	}
	if size <= 0 {
		size = 13
	}
	if face := f.Face(); face != nil {
		if bf := face.Font(size); bf != nil {
			f = bf
		}
	}
	return f
}

func catalogText(canvas *graphics.Canvas, text string, x, y float32, f graphics.Font, ink graphics.Color) float32 {
	if f == nil || text == "" {
		return 0
	}
	p := graphics.NewPaint()
	p.SetColor(ink)
	t := graphics.NewText(text, &graphics.TextDecoration{Font: f, OnBackgroundInk: p.Color()})
	t.Draw(canvas, x, y)
	return f.SimpleWidth(text)
}

func catalogEllipsis(f graphics.Font, text string, maxW float32) string {
	if f == nil || maxW <= 0 || f.SimpleWidth(text) <= maxW {
		return text
	}
	for len(text) > 1 && f.SimpleWidth(text+"…") > maxW {
		text = text[:len(text)-1]
	}
	return text + "…"
}

func catalogFill(canvas *graphics.Canvas, r graphics.Rect, radius float32, c graphics.Color) {
	if c == 0 || r.Width <= 0 || r.Height <= 0 {
		return
	}
	p := graphics.NewPaint()
	p.SetColor(c)
	if radius > 0 {
		canvas.DrawRoundedRect(r, radius, radius, p)
	} else {
		canvas.DrawRect(r, p)
	}
}

func catalogStroke(canvas *graphics.Canvas, r graphics.Rect, radius float32, c graphics.Color, width float32) {
	if c == 0 || r.Width <= 0 || r.Height <= 0 {
		return
	}
	p := graphics.NewPaint()
	p.SetStyle(paintstyle.Stroke)
	p.SetStrokeWidth(max(float32(1), width))
	p.SetColor(c)
	if radius > 0 {
		canvas.DrawRoundedRect(r, radius, radius, p)
	} else {
		canvas.DrawRect(r, p)
	}
}

func catalogHover(c graphics.Color, on bool) graphics.Color {
	if !on {
		return 0
	}
	if c == 0 {
		c = theme.DefaultTheme.Hovered
	}
	return c
}

func catalogClipText(f graphics.Font, text string, maxW float32) string {
	if f != nil && maxW > 0 {
		text = catalogEllipsis(f, text, maxW)
	}
	return strings.TrimSpace(text)
}

func localFrame(w interface{ FrameRect() graphics.Rect }) graphics.Rect {
	r := w.FrameRect()
	return graphics.NewRect(0, 0, r.Width, r.Height)
}
