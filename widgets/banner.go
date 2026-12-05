package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// Banner is a persistent inline notice with an optional action and dismiss.
type Banner struct {
	meui.BaseWidget
	Text      string
	Kind      string // info, success, warning, error
	Action    string
	Closable  bool
	OnAction  func()
	OnDismiss func()
	hover     int // 0 action, 1 close
}

func NewBanner() *Banner {
	b := &Banner{BaseWidget: *meui.NewBaseWidget(), Kind: "info", Closable: true, hover: -1}
	b.SetTabIndex(0)
	return b
}

func (b *Banner) color() graphics.Color {
	th := theme.DefaultTheme
	switch b.Kind {
	case "success":
		return th.Success
	case "warning":
		return th.Warning
	case "error":
		return th.Error
	default:
		return th.Primary
	}
}

func (b *Banner) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !b.Visible() {
		return
	}
	th := theme.DefaultTheme
	ink := b.color()
	catalogFill(canvas, rect, 5, th.SurfaceVariant)
	catalogFill(canvas, graphics.NewRect(rect.X, rect.Y, 4, rect.Height), 2, ink)
	f := catalogFont(th.FontSizeSmall, false)
	right := rect.X + rect.Width - 10
	if b.Closable {
		right -= 22
		xp := graphics.NewPaint()
		xp.SetColor(th.TextSecondary)
		xp.SetStyle(1)
		xp.SetStrokeWidth(1.2)
		cx, cy := rect.X+rect.Width-16, rect.Y+rect.Height/2
		canvas.DrawLine(cx-4, cy-4, cx+4, cy+4, xp)
		canvas.DrawLine(cx+4, cy-4, cx-4, cy+4, xp)
	}
	if b.Action != "" {
		aw := f.SimpleWidth(b.Action) + 12
		right -= aw
		catalogText(canvas, b.Action, right+6, rect.Y+(rect.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	}
	maxW := right - rect.X - 16
	text := catalogEllipsis(f, b.Text, maxW)
	catalogText(canvas, text, rect.X+14, rect.Y+(rect.Height-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
	if b.Focused() {
		catalogStroke(canvas, rect, 5, th.BorderFocused, 1)
	}
}

func (b *Banner) actionRect() graphics.Rect {
	r := localFrame(b)
	f := catalogFont(theme.DefaultTheme.FontSizeSmall, false)
	aw := f.SimpleWidth(b.Action) + 12
	return graphics.NewRect(r.X+r.Width-aw-28, r.Y, aw, r.Height)
}

func (b *Banner) OnMouseDown(x, y float32, button int) bool {
	if !b.Enabled() || button != 0 {
		return false
	}
	if b.Closable && x >= b.FrameRect().X+b.FrameRect().Width-28 {
		if b.OnDismiss != nil {
			b.OnDismiss()
		}
		return true
	}
	if b.Action != "" && x >= b.actionRect().X && x <= b.actionRect().X+b.actionRect().Width {
		if b.OnAction != nil {
			b.OnAction()
		}
		return true
	}
	return false
}

func (b *Banner) Focusable() bool { return b.Enabled() }

func (b *Banner) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "status", Label: b.Kind + ": " + b.Text, Bounds: b.FrameRect(), Focusable: true}
}

// InfoBar is the common name for the same inline notice surface.
type InfoBar = Banner
