package widgets

import (
	"fmt"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type Pagination struct {
	meui.BaseWidget
	Page, Pages int
	OnChange    func(page int)
	hover       int
}

func NewPagination() *Pagination {
	p := &Pagination{BaseWidget: *meui.NewBaseWidget(), Page: 1, Pages: 1, hover: -1}
	p.SetTabIndex(0)
	return p
}

func (p *Pagination) SetPages(n int) *Pagination {
	if n < 1 {
		n = 1
	}
	p.Pages = n
	if p.Page > n {
		p.Page = n
	}
	p.MarkForRedraw()
	return p
}

func (p *Pagination) SetPage(n int) *Pagination {
	n = max(1, min(n, p.Pages))
	if n != p.Page {
		p.Page = n
		p.MarkForRedraw()
		if p.OnChange != nil {
			p.OnChange(n)
		}
	}
	return p
}

func (p *Pagination) pageList() []string {
	var out []string
	out = append(out, "‹")
	start := max(1, p.Page-2)
	end := min(p.Pages, start+4)
	start = max(1, end-4)
	for i := start; i <= end; i++ {
		out = append(out, fmt.Sprintf("%d", i))
	}
	out = append(out, "›")
	return out
}

func (p *Pagination) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !p.Visible() {
		return
	}
	th := theme.DefaultTheme
	items := p.pageList()
	cell := float32(34)
	x := rect.X + (rect.Width-float32(len(items))*cell)/2
	f := catalogFont(th.FontSizeSmall, true)
	for i, item := range items {
		r := graphics.NewRect(x+float32(i)*cell+2, rect.Y+2, cell-4, rect.Height-4)
		sel := item == fmt.Sprintf("%d", p.Page)
		if sel {
			catalogFill(canvas, r, 4, th.Primary)
		} else if i == p.hover {
			catalogFill(canvas, r, 4, th.Hovered)
		}
		ink := th.TextSecondary
		if sel {
			ink = th.OnAccent
			if ink == 0 {
				ink = 0xFFFFFFFF
			}
		}
		w := f.SimpleWidth(item)
		catalogText(canvas, item, r.X+(r.Width-w)/2, r.Y+(r.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	}
	if p.Focused() {
		catalogStroke(canvas, rect, 5, th.BorderFocused, 1)
	}
}

func (p *Pagination) indexAt(x float32) int {
	items := p.pageList()
	cell := float32(34)
	r := p.FrameRect()
	startX := r.X + (r.Width-float32(len(items))*cell)/2
	i := int((x - startX) / cell)
	if i >= 0 && i < len(items) {
		return i
	}
	return -1
}

func (p *Pagination) activate(i int) {
	items := p.pageList()
	if i <= 0 {
		p.SetPage(p.Page - 1)
		return
	}
	if i == len(items)-1 {
		p.SetPage(p.Page + 1)
		return
	}
	var n int
	fmt.Sscanf(items[i], "%d", &n)
	p.SetPage(n)
}

func (p *Pagination) OnMouseDown(x, y float32, button int) bool {
	if !p.Enabled() || button != 0 {
		return false
	}
	i := p.indexAt(x)
	if i < 0 {
		return false
	}
	p.SetFocused(true)
	p.activate(i)
	return true
}

func (p *Pagination) OnMouseMove(x, y float32) {
	i := p.indexAt(x)
	if i != p.hover {
		p.hover = i
		p.MarkForRedraw()
	}
}

func (p *Pagination) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyLeft:
		p.SetPage(p.Page - 1)
		return true
	case platform.KeyRight:
		p.SetPage(p.Page + 1)
		return true
	case platform.KeyHome:
		p.SetPage(1)
		return true
	case platform.KeyEnd:
		p.SetPage(p.Pages)
		return true
	}
	return false
}

func (p *Pagination) Focusable() bool { return p.Enabled() }

func (p *Pagination) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "navigation", Label: fmt.Sprintf("Page %d of %d", p.Page, p.Pages), Bounds: p.FrameRect(), Focusable: true, Clickable: true}
}
