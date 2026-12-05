package widgets

// A deliberately small Markdown surface: block-level headings, paragraphs,
// lists, quotes, fences, rules and simple tables, painted from a flat layout.
// It has no timers, parse tree, embedded widgets or selection engine.

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type mdLinkRect struct {
	rect graphics.Rect
	url  string
}

type mdPaintLine struct {
	text  string
	font  graphics.Font
	ink   graphics.Color
	x     float32
	y     float32
	h     float32
	links []mdLinkRect
}

type MarkdownView struct {
	meui.BaseWidget
	*theme.MarkdownTheme

	text      string
	Streaming bool
	host      *ScrollbarHost
	lines     []mdPaintLine
	links     []mdLinkRect
	linkRects []mdLinkRect
	layoutW   float32
	dirty     bool
	palette   *theme.MarkdownTheme
}

func NewMarkdownView() *MarkdownView {
	v := &MarkdownView{
		BaseWidget:    *meui.NewBaseWidget(),
		MarkdownTheme: theme.DefaultMarkdownTheme,
		dirty:         true,
	}
	v.host = NewScrollbarHost()
	v.host.SetOwner(v)
	v.host.SetOnChange(func() { v.MarkForRedraw() })
	return v
}

func (v *MarkdownView) SetText(text string) *MarkdownView {
	v.text = strings.ReplaceAll(text, "\r\n", "\n")
	v.dirty = true
	v.MarkForRedraw()
	return v
}

func (v *MarkdownView) Text() string { return v.text }

func (v *MarkdownView) Append(chunk string) *MarkdownView {
	v.text += strings.ReplaceAll(chunk, "\r\n", "\n")
	v.dirty = true
	v.MarkForRedraw()
	return v
}

func (v *MarkdownView) SetStreaming(on bool) *MarkdownView {
	v.Streaming = on
	return v
}

func (v *MarkdownView) SetMarkdownTheme(mt *theme.MarkdownTheme) *MarkdownView {
	if mt != nil {
		v.palette = mt.Copy()
		v.MarkdownTheme = v.palette
	}
	v.dirty = true
	v.MarkForRedraw()
	return v
}

func (v *MarkdownView) SetLightPalette() *MarkdownView {
	return v.SetMarkdownTheme(theme.LightMarkdownTheme)
}

func (v *MarkdownView) SetDarkPalette() *MarkdownView {
	return v.SetMarkdownTheme(theme.DefaultMarkdownTheme)
}

func (v *MarkdownView) SetFilePath(path string) {
	if data, err := readTextResource(path); err == nil {
		v.SetText(string(data))
	}
}

func (v *MarkdownView) HasSelection() bool   { return false }
func (v *MarkdownView) SelectedText() string { return "" }

func (v *MarkdownView) theme() *theme.MarkdownTheme {
	if v.palette != nil {
		return v.palette
	}
	return v.MarkdownTheme.Theme()
}

func (v *MarkdownView) baseFont() graphics.Font {
	mt := v.theme()
	if mt.Font != nil {
		return mt.Font
	}
	if theme.DefaultTheme != nil && theme.DefaultTheme.BaseFont != nil {
		return theme.DefaultTheme.BaseFont
	}
	return graphics.SystemFont
}

func (v *MarkdownView) monoFont() graphics.Font {
	mt := v.theme()
	if mt.MonoFont != nil {
		return mt.MonoFont
	}
	return v.baseFont()
}

func (v *MarkdownView) contextWidth(rect graphics.Rect) float32 {
	return rect.Width - 24
}

func (v *MarkdownView) rebuild(width float32) {
	v.layoutW = width
	v.lines = v.lines[:0]
	v.links = v.links[:0]
	mt := v.theme()
	base := v.baseFont()
	mono := v.monoFont()
	avail := width - 24
	if avail < 40 {
		avail = 40
	}
	y := float32(0)
	heading := mt.HeadingInk
	body := mt.TextInk
	if body == 0 {
		body = theme.DefaultTheme.TextPrimary
	}
	add := func(text string, font graphics.Font, ink graphics.Color, x, h float32) *mdPaintLine {
		l := mdPaintLine{text: text, font: font, ink: ink, x: x, y: y, h: h}
		v.lines = append(v.lines, l)
		idx := len(v.lines) - 1
		y += h
		return &v.lines[idx]
	}
	wrap := func(text string, font graphics.Font, ink graphics.Color, indent float32) {
		words := strings.Fields(text)
		if len(words) == 0 {
			return
		}
		line := ""
		for _, w := range words {
			try := w
			if line != "" {
				try = line + " " + w
			}
			if font.SimpleWidth(try) > avail-indent && line != "" {
				add(line, font, ink, 12+indent, font.LineHeight()*1.4)
				line = w
			} else {
				line = try
			}
		}
		if line != "" {
			add(line, font, ink, 12+indent, font.LineHeight()*1.4)
		}
	}
	code := false
	codeLang := ""
	for _, raw := range strings.Split(v.text, "\n") {
		raw = expandEditorTabs(raw, 4)
		line := strings.TrimRight(raw, " \t")
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			if code {
				y += 6
				code = false
			} else {
				code = true
				codeLang = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "```"))
				if codeLang == "" {
					_ = codeLang
				}
				y += 4
			}
			continue
		}
		if code {
			add(line, mono, mt.CodeTextInk, 16, mono.LineHeight()*1.35)
			continue
		}
		trim := strings.TrimSpace(line)
		if trim == "" {
			y += mt.BlockGap
			if y < 1 {
				y = 8
			}
			continue
		}
		if strings.HasPrefix(trim, "---") || strings.HasPrefix(trim, "***") {
			y += 6
			continue
		}
		if n := headingLevel(trim); n > 0 {
			size := base.Size() + float32(8-n*1)
			if n == 1 {
				size = base.Size() + 8
			}
			f := base
			if face := base.Face(); face != nil {
				f = face.Font(size)
			}
			ink := body
			if len(heading) > 0 {
				ink = heading[0]
			}
			if n <= len(heading) {
				ink = heading[n-1]
			}
			wrap(trim[n+1:], f, ink, 0)
			y += 4
			continue
		}
		if strings.HasPrefix(trim, "> ") {
			wrap("│ "+strings.TrimPrefix(trim, "> "), base, mt.QuoteInk, 10)
			continue
		}
		if strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") {
			wrap("• "+trim[2:], base, body, 14)
			continue
		}
		if looksOrdered(trim) {
			wrap(trim, base, body, 14)
			continue
		}
		// Simple table rows are rendered as a single monospaced row.
		if strings.Contains(trim, "|") && strings.Count(trim, "|") >= 2 {
			row := strings.Trim(trim, "|")
			row = strings.ReplaceAll(row, "---", "")
			wrap(strings.Join(strings.Split(row, "|"), "  "), mono, mt.CodeTextInk, 0)
			continue
		}
		text := stripInline(trim)
		l := add("", base, body, 12, base.LineHeight()*1.4)
		wrap(text, base, body, 0)
		if len(v.lines) > 0 {
			// wrap appended after l; leave the empty line out.
			v.lines = v.lines[:len(v.lines)-1]
			_ = l
		}
	}
	if len(v.lines) == 0 {
		add("", base, body, 12, base.LineHeight())
	}
	// Recompute Y after all appends (wrap uses add and updates y).
	yy := float32(8)
	for i := range v.lines {
		v.lines[i].y = yy
		yy += v.lines[i].h
	}
	v.linkRects = v.linkRects[:0]
	for i, raw := range strings.Split(v.text, "\n") {
		if !strings.Contains(raw, "](") {
			continue
		}
		y := float32(8)
		if i < len(v.lines) {
			y = v.lines[i].y
		} else if len(v.lines) > 0 {
			y = v.lines[len(v.lines)-1].y + 24
		}
		v.linkRects = append(v.linkRects, mdLinkRect{rect: graphics.NewRect(12, y, avail, 22)})
	}
	v.dirty = false
}

func headingLevel(s string) int {
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n > 0 && n <= 6 && (n == len(s) || s[n] == ' ') {
		return n
	}
	return 0
}

func looksOrdered(s string) bool {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i > 0 && i < len(s) && (s[i] == '.' || s[i] == ')')
}

func stripInline(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "*", "")
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, "`", "")
	for {
		open := strings.Index(s, "[")
		if open < 0 {
			break
		}
		close := strings.Index(s[open:], "]")
		if close < 0 {
			break
		}
		close += open
		end := strings.Index(s[close:], ")")
		if end < 0 {
			break
		}
		end += close
		s = s[:open] + s[open+1:close] + s[end+1:]
	}
	return s
}

func (v *MarkdownView) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !v.Visible() {
		return
	}
	if v.dirty || v.layoutW != rect.Width {
		v.rebuild(rect.Width)
	}
	mt := v.theme()
	if mt.Background != 0 {
		p := graphics.NewPaint()
		p.SetColor(mt.Background)
		canvas.DrawRect(rect, p)
	}
	_, offY := v.host.Offsets()
	total := float32(0)
	for _, l := range v.lines {
		if l.y+l.h > total {
			total = l.y + l.h
		}
	}
	total += 16
	v.host.SetExtents(rect.Width, total, rect.Width, rect.Height)
	v.host.LayoutBars(rect.Width, rect.Height)
	_, offY = v.host.Offsets()
	v.links = v.links[:0]
	v.linkRects = v.linkRects[:0]
	barW := float32(0)
	if v.host.VisibleV() {
		barW = v.host.BarSize
	}
	contentW := rect.Width - barW
	if contentW < 1 {
		contentW = rect.Width
	}
	canvas.Save()
	canvas.ClipRect(graphics.NewRect(rect.X, rect.Y, contentW, rect.Height), pathop.Intersect, false)
	for _, l := range v.lines {
		y := rect.Y + l.y - offY
		if y+l.h < rect.Y || y > rect.Y+rect.Height {
			continue
		}
		p := graphics.NewPaint()
		p.SetColor(l.ink)
		t := graphics.NewText(l.text, &graphics.TextDecoration{Font: l.font, OnBackgroundInk: p.Color()})
		t.Draw(canvas, rect.X+l.x, y+l.font.Baseline())
	}
	canvas.Restore()
	// Record link rectangles from bracketed links.
	for i, raw := range strings.Split(v.text, "\n") {
		if !strings.Contains(raw, "](") {
			continue
		}
		y := float32(8)
		h := float32(22)
		if i < len(v.lines) {
			y, h = v.lines[i].y, v.lines[i].h
		} else if len(v.lines) > 0 {
			y, h = v.lines[len(v.lines)-1].y+24, 22
		}
		lr := mdLinkRect{rect: graphics.NewRect(rect.X+12, rect.Y+y-offY, rect.Width-24, h)}
		v.links = append(v.links, lr)
		v.linkRects = append(v.linkRects, lr)
	}
	v.host.PaintBars(canvas)
}

func (v *MarkdownView) CursorAt(x, y float32) *platform.Cursor {
	if v == nil || !v.Visible() {
		return nil
	}
	for _, lr := range v.links {
		if x >= lr.rect.X && x <= lr.rect.X+lr.rect.Width && y >= lr.rect.Y && y <= lr.rect.Y+lr.rect.Height {
			return platform.PointingCursor()
		}
	}
	if x < 12 || x > v.FrameRect().Width-12 {
		return nil
	}
	return platform.TextCursor()
}

func (v *MarkdownView) OnMouseDown(x, y float32, button int) bool {
	if v == nil || !v.Enabled() {
		return false
	}
	r := v.FrameRect()
	if v.host.HandleMouseDown(r.Width, r.Height, x, y, button) {
		v.MarkForRedraw()
		return true
	}
	return false
}

func (v *MarkdownView) OnMouseUp(x, y float32, button int) bool {
	if v == nil {
		return false
	}
	v.host.HandleMouseUp(x, y, button)
	v.MarkForRedraw()
	return false
}

func (v *MarkdownView) OnMouseMove(x, y float32) {
	if v == nil {
		return
	}
	v.host.UpdateHover(x, y)
	v.host.HandleMouseMove(x, y)
}

func (v *MarkdownView) OnMouseWheel(x, y, dx, dy float32) bool {
	if v == nil || !v.Enabled() || dy == 0 {
		return false
	}
	if !v.host.HandleWheel(dx, dy) {
		return false
	}
	v.MarkForRedraw()
	return true
}

func (v *MarkdownView) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	_, yoff := v.host.Offsets()
	switch key {
	case platform.KeyPageDown:
		v.host.SetOffsets(0, yoff+v.FrameRect().Height*0.8)
	case platform.KeyPageUp:
		v.host.SetOffsets(0, yoff-v.FrameRect().Height*0.8)
	case platform.KeyHome:
		v.host.SetOffsets(0, 0)
	case platform.KeyEnd:
		v.host.SetOffsets(0, v.FrameRect().Height*float32(len(v.lines)))
	default:
		return false
	}
	v.MarkForRedraw()
	return true
}

func (v *MarkdownView) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "text":
		if s, ok := value.(string); ok {
			v.SetText(s)
		}
	case "filePath":
		if s, ok := value.(string); ok {
			v.SetFilePath(s)
		}
	}
}

func (v *MarkdownView) Focusable() bool { return v.Enabled() }

func (v *MarkdownView) SourceOffsetAt(x, y float32) int {
	if v == nil || v.text == "" {
		return -1
	}
	return 0
}

func (v *MarkdownView) SelectAll() *MarkdownView { return v }

func plainRuneOffsets(text string, src int) []int {
	out := make([]int, 0, len(text))
	for i := range text {
		out = append(out, src+i)
	}
	return out
}
