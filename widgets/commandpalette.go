package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type CommandPaletteItem struct {
	Title  string
	Detail string
	Run    func()
}

// CommandPalette is a reusable fuzzy-ish command launcher overlay. Set its
// frame to the window content rect; Open dims the backdrop and captures input.
type CommandPalette struct {
	meui.BaseWidget
	Items    []CommandPaletteItem
	OnClose  func()
	OnRun    func(item CommandPaletteItem)
	open     bool
	query    string
	selected int
	filtered []int
}

func NewCommandPalette() *CommandPalette {
	c := &CommandPalette{BaseWidget: *meui.NewBaseWidget(), selected: -1}
	c.SetTabIndex(0)
	c.SetVisible(false)
	return c
}

func (c *CommandPalette) SetItems(items []CommandPaletteItem) *CommandPalette {
	c.Items = append(c.Items[:0], items...)
	c.refilter()
	c.MarkForRedraw()
	return c
}

func (c *CommandPalette) Open() *CommandPalette {
	c.open = true
	c.SetVisible(true)
	for p := c.Parent(); p != nil; {
		if f, ok := p.(interface{ SetFocusedChild(meui.Widget) }); ok {
			f.SetFocusedChild(c)
			break
		}
		pp, ok := p.(interface{ Parent() meui.Widget })
		if !ok {
			break
		}
		p = pp.Parent()
	}
	c.query = ""
	c.selected = 0
	c.refilter()
	c.SetFocused(true)
	c.MarkForRedraw()
	return c
}

func (c *CommandPalette) Close() *CommandPalette {
	if !c.open {
		return c
	}
	c.open = false
	c.SetVisible(false)
	c.SetFocused(false)
	for p := c.Parent(); p != nil; {
		if f, ok := p.(interface {
			FocusedChild() meui.Widget
			SetFocusedChild(meui.Widget)
		}); ok {
			if f.FocusedChild() == c {
				f.SetFocusedChild(nil)
			}
			break
		}
		pp, ok := p.(interface{ Parent() meui.Widget })
		if !ok {
			break
		}
		p = pp.Parent()
	}
	c.MarkForRedraw()
	if c.OnClose != nil {
		c.OnClose()
	}
	return c
}

func (c *CommandPalette) IsOpen() bool  { return c.open }
func (c *CommandPalette) Query() string { return c.query }

func (c *CommandPalette) refilter() {
	c.filtered = c.filtered[:0]
	q := strings.ToLower(strings.TrimSpace(c.query))
	for i, item := range c.Items {
		if q == "" || strings.Contains(strings.ToLower(item.Title+" "+item.Detail), q) {
			c.filtered = append(c.filtered, i)
		}
	}
	if len(c.filtered) == 0 {
		c.selected = -1
	} else if c.selected < 0 || c.selected >= len(c.filtered) {
		c.selected = 0
	}
}

func (c *CommandPalette) panelRect() graphics.Rect {
	r := localFrame(c)
	w := min(560, r.Width-80)
	if w < 240 {
		w = r.Width - 20
	}
	h := min(float32(380), r.Height-80)
	if h < 120 {
		h = r.Height - 20
	}
	return graphics.NewRect(r.X+(r.Width-w)/2, r.Y+r.Height*0.14, w, h)
}

func (c *CommandPalette) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !c.open || !c.Visible() {
		return
	}
	th := theme.DefaultTheme
	dim := graphics.NewPaint()
	dim.SetColor(0x99000000)
	canvas.DrawRect(rect, dim)
	pr := c.panelRect()
	catalogFill(canvas, pr, 8, th.Surface)
	catalogStroke(canvas, pr, 8, th.BorderStrong, 1)
	f := catalogFont(th.FontSizeMedium, false)
	title := catalogFont(th.FontSizeSmall, true)
	q := c.query
	if q == "" {
		q = "Type a command…"
	}
	ink := th.TextPrimary
	if c.query == "" {
		ink = th.TextSecondary
	}
	catalogText(canvas, q, pr.X+14, pr.Y+12+f.Baseline(), f, ink)
	catalogFill(canvas, graphics.NewRect(pr.X+10, pr.Y+42, pr.Width-20, 1), 0, th.BorderSubtle)
	rowH := float32(38)
	maxRows := int((pr.Height - 54) / rowH)
	if maxRows < 1 {
		maxRows = 1
	}
	for i := 0; i < len(c.filtered) && i < maxRows; i++ {
		item := c.Items[c.filtered[i]]
		r := graphics.NewRect(pr.X+6, pr.Y+48+float32(i)*rowH, pr.Width-12, rowH-2)
		if i == c.selected {
			catalogFill(canvas, r, 4, th.SelectedWash)
		}
		catalogText(canvas, catalogEllipsis(title, item.Title, r.Width-24), r.X+10, r.Y+6+title.Baseline(), title, th.TextPrimary)
		if item.Detail != "" {
			catalogText(canvas, catalogEllipsis(f, item.Detail, r.Width-24), r.X+10, r.Y+20+f.Baseline(), f, th.TextSecondary)
		}
	}
	if len(c.filtered) == 0 {
		catalogText(canvas, "No matching commands", pr.X+14, pr.Y+62+f.Baseline(), f, th.TextSecondary)
	}
}

func (c *CommandPalette) activate(i int) {
	if i < 0 || i >= len(c.filtered) {
		return
	}
	item := c.Items[c.filtered[i]]
	c.Close()
	if c.OnRun != nil {
		c.OnRun(item)
	}
	if item.Run != nil {
		item.Run()
	}
}

func (c *CommandPalette) OnMouseDown(x, y float32, button int) bool {
	if !c.open || button != 0 {
		return false
	}
	pr := c.panelRect()
	if x < pr.X || x > pr.X+pr.Width || y < pr.Y || y > pr.Y+pr.Height {
		c.Close()
		return true
	}
	rowH := float32(38)
	i := int((y - pr.Y - 48) / rowH)
	if i >= 0 && i < len(c.filtered) {
		c.selected = i
		c.activate(i)
	}
	return true
}

func (c *CommandPalette) OnCharacter(r rune) {
	if !c.open || r < 32 {
		return
	}
	c.query += string(r)
	c.selected = 0
	c.refilter()
	c.MarkForRedraw()
}

func (c *CommandPalette) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	if !c.open {
		return false
	}
	switch key {
	case platform.KeyEscape:
		c.Close()
		return true
	case platform.KeyBackspace:
		if c.query != "" {
			rs := []rune(c.query)
			c.query = string(rs[:len(rs)-1])
			c.refilter()
			c.MarkForRedraw()
		}
		return true
	case platform.KeyUp:
		if c.selected > 0 {
			c.selected--
			c.MarkForRedraw()
		}
		return true
	case platform.KeyDown:
		if c.selected < len(c.filtered)-1 {
			c.selected++
			c.MarkForRedraw()
		}
		return true
	case platform.KeyReturn, platform.KeyNumPadEnter:
		c.activate(c.selected)
		return true
	}
	return true
}

func (c *CommandPalette) Focusable() bool { return c.open }

func (c *CommandPalette) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "dialog", Label: "Command palette", Bounds: c.panelRect(), Focusable: true}
}

// WantsTextInput is true while the command palette search is open.
func (c *CommandPalette) WantsTextInput() bool { return c.open }
