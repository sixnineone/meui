package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// TransferList moves items between available and chosen lists.
type TransferList struct {
	meui.BaseWidget
	Available []string
	Chosen    []string
	OnChange  func(available, chosen []string)
	selLeft   int
	selRight  int
}

func NewTransferList() *TransferList {
	t := &TransferList{BaseWidget: *meui.NewBaseWidget(), selLeft: -1, selRight: -1}
	t.SetTabIndex(0)
	return t
}

func (t *TransferList) setLists(a, c []string) {
	t.Available, t.Chosen = a, c
	t.selLeft, t.selRight = -1, -1
	t.MarkForRedraw()
	if t.OnChange != nil {
		t.OnChange(append([]string(nil), a...), append([]string(nil), c...))
	}
}

func (t *TransferList) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !t.Visible() {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	boxW := (rect.Width - 80) / 2
	left := graphics.NewRect(rect.X, rect.Y, boxW, rect.Height)
	right := graphics.NewRect(rect.X+boxW+80, rect.Y, boxW, rect.Height)
	paintList := func(r graphics.Rect, title string, items []string, sel int) {
		catalogFill(canvas, r, 4, th.SurfaceVariant)
		catalogStroke(canvas, r, 4, th.BorderSubtle, 1)
		catalogText(canvas, title, r.X+8, r.Y+6+f.Baseline(), f, th.TextSecondary)
		for i, item := range items {
			y := r.Y + 26 + float32(i)*24
			if y+24 > r.Y+r.Height {
				break
			}
			if i == sel {
				catalogFill(canvas, graphics.NewRect(r.X+2, y, r.Width-4, 24), 2, th.SelectedWash)
			}
			catalogText(canvas, catalogEllipsis(f, item, r.Width-16), r.X+10, y+(24-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
		}
	}
	paintList(left, "Available", t.Available, t.selLeft)
	paintList(right, "Chosen", t.Chosen, t.selRight)
	cx := rect.X + boxW + 8
	for i, label := range []string{"›", "‹"} {
		r := graphics.NewRect(cx, rect.Y+rect.Height/2-30+float32(i)*34, 64, 28)
		catalogFill(canvas, r, 4, th.Primary)
		ink := th.OnAccent
		if ink == 0 {
			ink = 0xFFFFFFFF
		}
		catalogText(canvas, label, r.X+r.Width/2-f.SimpleWidth(label)/2, r.Y+(r.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	}
	if t.Focused() {
		catalogStroke(canvas, rect, 4, th.BorderFocused, 1)
	}
}

func (t *TransferList) OnMouseDown(x, y float32, button int) bool {
	if !t.Enabled() || button != 0 {
		return false
	}
	r := localFrame(t)
	boxW := (r.Width - 80) / 2
	left := graphics.NewRect(r.X, r.Y, boxW, r.Height)
	right := graphics.NewRect(r.X+boxW+80, r.Y, boxW, r.Height)
	if x >= left.X && x <= left.X+left.Width {
		i := int((y - left.Y - 26) / 24)
		if i >= 0 && i < len(t.Available) {
			t.selLeft, t.selRight = i, -1
			t.SetFocused(true)
			t.MarkForRedraw()
		}
		return true
	}
	if x >= right.X && x <= right.X+right.Width {
		i := int((y - right.Y - 26) / 24)
		if i >= 0 && i < len(t.Chosen) {
			t.selRight, t.selLeft = i, -1
			t.SetFocused(true)
			t.MarkForRedraw()
		}
		return true
	}
	if y >= r.Y+r.Height/2-30 && y <= r.Y+r.Height/2+32 {
		if t.selLeft >= 0 && t.selLeft < len(t.Available) {
			item := t.Available[t.selLeft]
			a := append([]string(nil), t.Available[:t.selLeft]...)
			a = append(a, t.Available[t.selLeft+1:]...)
			t.setLists(a, append(t.Chosen, item))
		} else if t.selRight >= 0 && t.selRight < len(t.Chosen) {
			item := t.Chosen[t.selRight]
			c := append([]string(nil), t.Chosen[:t.selRight]...)
			c = append(c, t.Chosen[t.selRight+1:]...)
			t.setLists(append(t.Available, item), c)
		}
	}
	return true
}

func (t *TransferList) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyUp:
		if t.selLeft > 0 {
			t.selLeft--
		}
		if t.selRight > 0 {
			t.selRight--
		}
		t.MarkForRedraw()
		return true
	case platform.KeyDown:
		if t.selLeft < len(t.Available)-1 {
			t.selLeft++
		}
		if t.selRight < len(t.Chosen)-1 {
			t.selRight++
		}
		t.MarkForRedraw()
		return true
	case platform.KeyRight:
		if t.selLeft >= 0 {
			item := t.Available[t.selLeft]
			a := append([]string(nil), t.Available[:t.selLeft]...)
			a = append(a, t.Available[t.selLeft+1:]...)
			t.setLists(a, append(t.Chosen, item))
		}
		return true
	case platform.KeyLeft:
		if t.selRight >= 0 {
			item := t.Chosen[t.selRight]
			c := append([]string(nil), t.Chosen[:t.selRight]...)
			c = append(c, t.Chosen[t.selRight+1:]...)
			t.setLists(append(t.Available, item), c)
		}
		return true
	}
	return false
}

func (t *TransferList) Focusable() bool { return t.Enabled() }

func (t *TransferList) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "list", Label: "Transfer list", Bounds: t.FrameRect(), Focusable: true}
}
