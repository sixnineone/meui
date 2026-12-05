package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type EmptyState struct {
	meui.BaseWidget
	Title       string
	Description string
	Action      string
	OnAction    func()
	hover       bool
}

func NewEmptyState() *EmptyState {
	e := &EmptyState{BaseWidget: *meui.NewBaseWidget()}
	e.SetTabIndex(0)
	return e
}

func (e *EmptyState) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !e.Visible() {
		return
	}
	th := theme.DefaultTheme
	cy := rect.Y + rect.Height/2
	titleF := catalogFont(th.FontSizeLarge, true)
	descF := catalogFont(th.FontSizeSmall, false)
	tw := titleF.SimpleWidth(e.Title)
	catalogText(canvas, e.Title, rect.X+(rect.Width-tw)/2, cy-26, titleF, th.TextPrimary)
	dw := descF.SimpleWidth(e.Description)
	catalogText(canvas, e.Description, rect.X+(rect.Width-dw)/2, cy+4, descF, th.TextSecondary)
	if e.Action != "" {
		aw := descF.SimpleWidth(e.Action) + 24
		ar := graphics.NewRect(rect.X+(rect.Width-aw)/2, cy+24, aw, 28)
		fill := th.Primary
		if e.hover {
			fill = th.Secondary
		}
		catalogFill(canvas, ar, 4, fill)
		ink := th.OnAccent
		if ink == 0 {
			ink = 0xFFFFFFFF
		}
		catalogText(canvas, e.Action, ar.X+12, ar.Y+(ar.Height-descF.LineHeight())/2+descF.Baseline(), descF, ink)
	}
	if e.Focused() {
		catalogStroke(canvas, rect, 5, th.BorderFocused, 1)
	}
}

func (e *EmptyState) OnMouseDown(x, y float32, button int) bool {
	if !e.Enabled() || button != 0 || e.Action == "" {
		return false
	}
	th := theme.DefaultTheme
	descF := catalogFont(th.FontSizeSmall, false)
	aw := descF.SimpleWidth(e.Action) + 24
	ar := graphics.NewRect(e.FrameRect().X+(e.FrameRect().Width-aw)/2, e.FrameRect().Y+e.FrameRect().Height/2+24, aw, 28)
	if x >= ar.X && x <= ar.X+ar.Width && y >= ar.Y && y <= ar.Y+ar.Height {
		if e.OnAction != nil {
			e.OnAction()
		}
		return true
	}
	return false
}

func (e *EmptyState) OnMouseMove(x, y float32) {
	th := theme.DefaultTheme
	descF := catalogFont(th.FontSizeSmall, false)
	aw := descF.SimpleWidth(e.Action) + 24
	ar := graphics.NewRect(e.FrameRect().X+(e.FrameRect().Width-aw)/2, e.FrameRect().Y+e.FrameRect().Height/2+24, aw, 28)
	on := e.Action != "" && x >= ar.X && x <= ar.X+ar.Width && y >= ar.Y && y <= ar.Y+ar.Height
	if on != e.hover {
		e.hover = on
		e.MarkForRedraw()
	}
}

func (e *EmptyState) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	if key == platform.KeyReturn && e.OnAction != nil {
		e.OnAction()
		return true
	}
	return false
}

func (e *EmptyState) Focusable() bool { return e.Enabled() }

func (e *EmptyState) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "status", Label: e.Title + ". " + e.Description, Bounds: e.FrameRect(), Focusable: true}
}
