package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// MarkdownOutline is a compact heading navigator for MarkdownEditor. It is a
// plain painted list: no parse tree, no timer, one click per heading.
type MarkdownOutline struct {
	meui.BaseWidget
	headings []MarkdownHeading
	selected int
	scroll   int
	OnSelect func(line int)
}

func NewMarkdownOutline() *MarkdownOutline {
	o := &MarkdownOutline{BaseWidget: *meui.NewBaseWidget(), selected: -1}
	o.SetTabIndex(0)
	return o
}

func (o *MarkdownOutline) SetHeadings(h []MarkdownHeading) *MarkdownOutline {
	o.headings = append(o.headings[:0], h...)
	o.selected = -1
	o.scroll = 0
	o.MarkForRedraw()
	return o
}

func (o *MarkdownOutline) Headings() []MarkdownHeading {
	return append([]MarkdownHeading(nil), o.headings...)
}

func (o *MarkdownOutline) rowHeight() float32 {
	f := theme.DefaultTheme.BaseFont
	if f == nil {
		return 22
	}
	return f.LineHeight() + 8
}

func (o *MarkdownOutline) visibleRows() int {
	h := o.FrameRect().Height
	rh := o.rowHeight()
	if rh <= 0 {
		return 0
	}
	return int(h/rh) + 1
}

func (o *MarkdownOutline) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !o.Visible() {
		return
	}
	th := theme.DefaultTheme
	bg := graphics.NewPaint()
	bg.SetColor(th.Background)
	canvas.DrawRect(rect, bg)
	f := th.BaseFont
	if f == nil {
		f = graphics.SystemFont
	}
	rh := o.rowHeight()
	ink := graphics.NewPaint()
	for i := o.scroll; i < len(o.headings) && i < o.scroll+o.visibleRows(); i++ {
		y := rect.Y + float32(i-o.scroll)*rh
		if i == o.selected {
			sel := graphics.NewPaint()
			sel.SetColor(th.SelectedWash)
			canvas.DrawRect(graphics.NewRect(rect.X, y, rect.Width, rh), sel)
		}
		h := o.headings[i]
		indent := float32(8 + (h.Level-1)*10)
		ink.SetColor(th.TextPrimary)
		if i == o.selected {
			ink.SetColor(th.Primary)
		}
		t := graphics.NewText(h.Text, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
		t.Draw(canvas, rect.X+indent, y+4+f.Baseline())
	}
}

func (o *MarkdownOutline) OnMouseDown(x, y float32, button int) bool {
	if !o.Enabled() || button != 0 {
		return false
	}
	rh := o.rowHeight()
	if rh <= 0 {
		return false
	}
	i := o.scroll + int(y/rh)
	if i >= 0 && i < len(o.headings) {
		o.selected = i
		if o.OnSelect != nil {
			o.OnSelect(o.headings[i].Line)
		}
		o.MarkForRedraw()
		return true
	}
	return false
}

func (o *MarkdownOutline) OnMouseWheel(x, y, dx, dy float32) bool {
	if dy == 0 {
		return false
	}
	if dy < 0 {
		o.scroll++
	} else {
		o.scroll--
	}
	if o.scroll < 0 {
		o.scroll = 0
	}
	if max := len(o.headings) - o.visibleRows(); o.scroll > max {
		o.scroll = max
	}
	if o.scroll < 0 {
		o.scroll = 0
	}
	o.MarkForRedraw()
	return true
}

func (o *MarkdownOutline) CursorAt(x, y float32) *platform.Cursor {
	if len(o.headings) == 0 {
		return nil
	}
	return platform.PointingCursor()
}

func (o *MarkdownOutline) Focusable() bool { return true }
