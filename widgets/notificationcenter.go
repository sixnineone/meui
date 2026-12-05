package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type Notification struct {
	Title string
	Body  string
	Kind  string // info, success, warning, error
}

type NotificationCenter struct {
	meui.BaseWidget
	Notifications []Notification
	MaxVisible    int
	OnDismiss     func(index int)
	hover         int
}

func NewNotificationCenter() *NotificationCenter {
	n := &NotificationCenter{BaseWidget: *meui.NewBaseWidget(), MaxVisible: 4, hover: -1}
	n.SetTabIndex(0)
	return n
}

func (n *NotificationCenter) Push(title, body, kind string) *NotificationCenter {
	n.Notifications = append(n.Notifications, Notification{Title: title, Body: body, Kind: kind})
	if n.MaxVisible > 0 && len(n.Notifications) > n.MaxVisible {
		n.Notifications = n.Notifications[len(n.Notifications)-n.MaxVisible:]
	}
	n.MarkForRedraw()
	return n
}

func (n *NotificationCenter) Dismiss(i int) {
	if i < 0 || i >= len(n.Notifications) {
		return
	}
	n.Notifications = append(n.Notifications[:i], n.Notifications[i+1:]...)
	n.MarkForRedraw()
	if n.OnDismiss != nil {
		n.OnDismiss(i)
	}
}

func (n *NotificationCenter) cardRect(i int) graphics.Rect {
	r := localFrame(n)
	w := min(360, r.Width-16)
	h := float32(58)
	y := r.Y + 8 + float32(i)*(h+8)
	return graphics.NewRect(r.X+r.Width-w-8, y, w, h)
}

func (n *NotificationCenter) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !n.Visible() {
		return
	}
	th := theme.DefaultTheme
	for i := range n.Notifications {
		note := n.Notifications[i]
		cr := n.cardRect(i)
		if cr.Y > rect.Y+rect.Height {
			break
		}
		catalogFill(canvas, cr, 6, th.Surface)
		catalogStroke(canvas, cr, 6, th.BorderSubtle, 1)
		ink := th.Primary
		switch note.Kind {
		case "success":
			ink = th.Success
		case "warning":
			ink = th.Warning
		case "error":
			ink = th.Error
		}
		catalogFill(canvas, graphics.NewRect(cr.X, cr.Y, 4, cr.Height), 2, ink)
		tf := catalogFont(th.FontSizeSmall, true)
		bf := catalogFont(th.FontSizeSmall, false)
		catalogText(canvas, catalogEllipsis(tf, note.Title, cr.Width-54), cr.X+14, cr.Y+8+tf.Baseline(), tf, th.TextPrimary)
		catalogText(canvas, catalogEllipsis(bf, note.Body, cr.Width-54), cr.X+14, cr.Y+28+bf.Baseline(), bf, th.TextSecondary)
		cx, cy := cr.X+cr.Width-18, cr.Y+18
		xp := graphics.NewPaint()
		xp.SetColor(th.TextSecondary)
		xp.SetStyle(1)
		xp.SetStrokeWidth(1.2)
		canvas.DrawLine(cx-4, cy-4, cx+4, cy+4, xp)
		canvas.DrawLine(cx+4, cy-4, cx-4, cy+4, xp)
	}
}

func (n *NotificationCenter) OnMouseDown(x, y float32, button int) bool {
	if !n.Enabled() || button != 0 {
		return false
	}
	for i := range n.Notifications {
		r := n.cardRect(i)
		if x >= r.X && x <= r.X+r.Width && y >= r.Y && y <= r.Y+r.Height {
			if x >= r.X+r.Width-30 {
				n.Dismiss(i)
			}
			return true
		}
	}
	return false
}

func (n *NotificationCenter) OnMouseMove(x, y float32) {
	hover := -1
	for i := range n.Notifications {
		r := n.cardRect(i)
		if x >= r.X && x <= r.X+r.Width && y >= r.Y && y <= r.Y+r.Height {
			hover = i
			break
		}
	}
	if hover != n.hover {
		n.hover = hover
		n.MarkForRedraw()
	}
}

func (n *NotificationCenter) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	if key == platform.KeyEscape && len(n.Notifications) > 0 {
		n.Dismiss(0)
		return true
	}
	return false
}

func (n *NotificationCenter) Focusable() bool { return n.Enabled() }

func (n *NotificationCenter) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "status", Label: "Notifications", Bounds: n.FrameRect()}
}

// Toast is the single-notification value pushed into a NotificationCenter.
type Toast = Notification
