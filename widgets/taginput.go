package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// TagInput is a single-line chip editor: type and press Enter/comma to add a
// tag, click the × on a chip (or Backspace on an empty input) to remove it.
type TagInput struct {
	meui.BaseWidget
	tags        []string
	input       string
	Placeholder string
	OnChange    func(tags []string)
	cursor      bool
}

func NewTagInput() *TagInput {
	t := &TagInput{BaseWidget: *meui.NewBaseWidget(), Placeholder: "Add tag…"}
	t.SetTabIndex(0)
	return t
}

func (t *TagInput) SetTags(tags []string) *TagInput {
	t.tags = append(t.tags[:0], tags...)
	t.MarkForRedraw()
	return t
}

func (t *TagInput) Tags() []string { return append([]string(nil), t.tags...) }
func (t *TagInput) Input() string  { return t.input }

func (t *TagInput) addTag(s string) {
	s = strings.TrimSpace(strings.TrimSuffix(s, ","))
	if s == "" {
		return
	}
	for _, existing := range t.tags {
		if strings.EqualFold(existing, s) {
			t.input = ""
			return
		}
	}
	t.tags = append(t.tags, s)
	t.input = ""
	t.MarkForRedraw()
	if t.OnChange != nil {
		t.OnChange(t.Tags())
	}
}

func (t *TagInput) removeAt(i int) {
	if i < 0 || i >= len(t.tags) {
		return
	}
	t.tags = append(t.tags[:i], t.tags[i+1:]...)
	t.MarkForRedraw()
	if t.OnChange != nil {
		t.OnChange(t.Tags())
	}
}

func (t *TagInput) chipWidth(s string, f graphics.Font) float32 {
	return f.SimpleWidth(s) + 30
}

func (t *TagInput) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !t.Visible() {
		return
	}
	th := theme.DefaultTheme
	catalogFill(canvas, rect, 4, th.SurfaceVariant)
	catalogStroke(canvas, rect, 4, th.BorderSubtle, 1)
	f := catalogFont(th.FontSizeSmall, false)
	x := rect.X + 6
	y := rect.Y + 5
	h := rect.Height - 10
	limit := rect.X + rect.Width - 8
	for i, tag := range t.tags {
		w := t.chipWidth(tag, f)
		if x+w > limit {
			catalogText(canvas, "+ more", x, y+(h-f.LineHeight())/2+f.Baseline(), f, th.TextSecondary)
			return
		}
		r := graphics.NewRect(x, y, w, h)
		catalogFill(canvas, r, 3, th.SelectedWash)
		catalogText(canvas, tag, x+6, y+(h-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
		cx := x + w - 14
		cy := y + h/2
		xp := graphics.NewPaint()
		xp.SetColor(th.TextSecondary)
		xp.SetStyle(1)
		xp.SetStrokeWidth(1)
		canvas.DrawLine(cx-3, cy-3, cx+3, cy+3, xp)
		canvas.DrawLine(cx+3, cy-3, cx-3, cy+3, xp)
		x += w + 5
		_ = i
	}
	input := t.input
	if input == "" {
		input = t.Placeholder
	}
	ink := th.TextPrimary
	if t.input == "" {
		ink = th.TextSecondary
	}
	if x < limit {
		catalogText(canvas, catalogEllipsis(f, input, limit-x), x+2, y+(h-f.LineHeight())/2+f.Baseline(), f, ink)
		if t.Focused() && t.input != "" {
			cx := x + 2 + f.SimpleWidth(t.input)
			cp := graphics.NewPaint()
			cp.SetColor(th.Primary)
			canvas.DrawRect(graphics.NewRect(cx, y+3, 1.5, h-6), cp)
		}
	}
	if t.Focused() {
		catalogStroke(canvas, rect, 4, th.BorderFocused, 1)
	}
}

func (t *TagInput) OnMouseDown(x, y float32, button int) bool {
	if !t.Enabled() || button != 0 {
		return false
	}
	t.SetFocused(true)
	f := catalogFont(theme.DefaultTheme.FontSizeSmall, false)
	r := localFrame(t)
	cx := r.X + 6
	for i, tag := range t.tags {
		w := t.chipWidth(tag, f)
		if x >= cx && x <= cx+w {
			if x >= cx+w-20 {
				t.removeAt(i)
			}
			return true
		}
		cx += w + 5
	}
	t.MarkForRedraw()
	return true
}

func (t *TagInput) OnCharacter(r rune) {
	if !t.Enabled() || !t.Focused() {
		return
	}
	if r == ',' || r == '\n' {
		t.addTag(t.input)
		return
	}
	if r >= 32 {
		t.input += string(r)
		t.MarkForRedraw()
	}
}

func (t *TagInput) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyBackspace:
		if t.input != "" {
			rs := []rune(t.input)
			t.input = string(rs[:len(rs)-1])
		} else if len(t.tags) > 0 {
			t.removeAt(len(t.tags) - 1)
		}
		t.MarkForRedraw()
		return true
	case platform.KeyReturn, platform.KeyNumPadEnter:
		t.addTag(t.input)
		return true
	case platform.KeyEscape:
		t.input = ""
		t.MarkForRedraw()
		return true
	}
	return false
}

func (t *TagInput) Focusable() bool { return t.Enabled() }

func (t *TagInput) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "textbox", Label: strings.Join(t.tags, ", "), Value: t.input, Bounds: t.FrameRect(), Focusable: true}
}

// WantsTextInput reports whether the tag input is accepting typed text.
func (t *TagInput) WantsTextInput() bool { return t.Enabled() && t.Focused() }
