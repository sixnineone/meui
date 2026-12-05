package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// BreadcrumbBar is a compact path navigator. The last item is the current
// location; earlier items are clickable.
type BreadcrumbBar struct {
	meui.BaseWidget
	items    []string
	selected int
	hover    int
	OnSelect func(index int)
}

func NewBreadcrumbBar() *BreadcrumbBar {
	b := &BreadcrumbBar{BaseWidget: *meui.NewBaseWidget(), selected: -1, hover: -1}
	b.SetTabIndex(0)
	return b
}

func (b *BreadcrumbBar) SetItems(items ...string) *BreadcrumbBar {
	b.items = append(b.items[:0], items...)
	b.selected = len(items) - 1
	b.MarkForRedraw()
	return b
}

func (b *BreadcrumbBar) Items() []string { return append([]string(nil), b.items...) }
func (b *BreadcrumbBar) Selected() int   { return b.selected }

func (b *BreadcrumbBar) SetSelected(i int) *BreadcrumbBar {
	if i >= 0 && i < len(b.items) {
		b.selected = i
		b.MarkForRedraw()
	}
	return b
}

func (b *BreadcrumbBar) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !b.Visible() {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeMedium, false)
	sepW := f.SimpleWidth("  /  ")
	x := rect.X + 4
	baseY := rect.Y + (rect.Height-f.LineHeight())/2 + f.Baseline()
	for i, item := range b.items {
		maxW := float32(220)
		text := catalogClipText(f, item, maxW)
		w := f.SimpleWidth(text)
		if i == b.selected {
			catalogText(canvas, text, x, baseY, f, th.TextPrimary)
		} else if i == b.hover && b.Enabled() {
			catalogText(canvas, text, x, baseY, f, th.Primary)
		} else {
			catalogText(canvas, text, x, baseY, f, th.TextSecondary)
		}
		x += w
		if i < len(b.items)-1 {
			catalogText(canvas, "  /  ", x, baseY, f, th.TextSecondary)
			x += sepW
		}
		if x > rect.X+rect.Width {
			break
		}
	}
	if b.Focused() {
		catalogStroke(canvas, rect, 3, th.BorderFocused, 1)
	}
}

func (b *BreadcrumbBar) itemAt(x float32) int {
	f := catalogFont(theme.DefaultTheme.FontSizeMedium, false)
	r := localFrame(b)
	cur := r.X + 4
	for i, item := range b.items {
		w := f.SimpleWidth(catalogClipText(f, item, 220))
		if x >= cur && x <= cur+w {
			return i
		}
		cur += w + f.SimpleWidth("  /  ")
	}
	return -1
}

func (b *BreadcrumbBar) OnMouseDown(x, y float32, button int) bool {
	if !b.Enabled() || button != 0 {
		return false
	}
	i := b.itemAt(x)
	if i < 0 {
		return false
	}
	b.SetFocused(true)
	b.selected = i
	if b.OnSelect != nil {
		b.OnSelect(i)
	}
	b.MarkForRedraw()
	return true
}

func (b *BreadcrumbBar) OnMouseMove(x, y float32) {
	i := b.itemAt(x)
	if i != b.hover {
		b.hover = i
		b.MarkForRedraw()
	}
}

func (b *BreadcrumbBar) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyLeft:
		if b.selected > 0 {
			b.selected--
			b.MarkForRedraw()
			if b.OnSelect != nil {
				b.OnSelect(b.selected)
			}
		}
		return true
	case platform.KeyRight:
		if b.selected < len(b.items)-1 {
			b.selected++
			b.MarkForRedraw()
			if b.OnSelect != nil {
				b.OnSelect(b.selected)
			}
		}
		return true
	case platform.KeyReturn, platform.KeySpace:
		if b.OnSelect != nil && b.selected >= 0 {
			b.OnSelect(b.selected)
		}
		return true
	}
	return false
}

func (b *BreadcrumbBar) Focusable() bool { return b.Enabled() }

func (b *BreadcrumbBar) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{
		Label: strings.Join(b.items, " / "), Role: "navigation", Bounds: b.FrameRect(),
		Focusable: true, Clickable: true,
	}
}
