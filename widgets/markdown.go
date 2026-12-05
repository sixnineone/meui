package widgets

// A compact Markdown surface. It deliberately keeps only block-level layout
// plus inline spans; there is no parse tree, embedded-widget machinery or
// timer. The renderer draws headings, paragraphs, lists, quotes, rules,
// fenced code, task lists and tables, and keeps link hit rects for clicks.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/graphics/enums/slant"
	"github.com/sixnineone/meui/graphics/enums/spacing"
	"github.com/sixnineone/meui/graphics/enums/weight"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type mdLinkRect struct {
	rect graphics.Rect
	url  string
}

type mdSpanStyle struct {
	bold, italic, code, strike, highlight bool
	link                                  string
}

type mdInline struct {
	text string
	st   mdSpanStyle
}

type mdTextSpan struct {
	text      string
	x, w      float32
	font      graphics.Font
	ink       graphics.Color
	strike    bool
	underline bool
	code      bool
	codeBg    graphics.Color
	highlight graphics.Color
	link      string
}

type mdTableCell struct {
	text   string
	x, w   float32
	header bool
	align  byte // 'l', 'c', 'r'
	spans  []mdTextSpan
}

type MarkdownHeading struct {
	Level int
	Text  string
	Line  int
	Y     float32
}

type mdPaintLine struct {
	text   string
	font   graphics.Font
	ink    graphics.Color
	x      float32
	y      float32
	h      float32
	spans  []mdTextSpan
	links  []mdLinkRect
	bg     graphics.Color
	rule   bool
	task   int // 0 none, 1 todo, 2 done
	bullet bool
	code   bool
	quote  bool

	table      bool
	tableWidth float32
	cells      []mdTableCell
	sourceLine int

	img      *graphics.Image
	imgW     float32
	imgH     float32
	footnote int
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

	selAnchorLine, selAnchorCol int
	selCursorLine, selCursorCol int
	selActive                   bool
	dragging                    bool

	OnScroll     func(fraction float32)
	OnTaskToggle func(sourceLine int, done bool)

	baseDir     string
	images      map[string]*graphics.Image
	footnotes   map[string]string
	footnoteIDs map[string]int
	footnoteY   map[int]float32
	outline     []MarkdownHeading
	wordCount   int

	findActive  bool
	findQuery   string
	findMatches []int
	findIndex   int
}

// Headings returns the document outline discovered during layout.
func (v *MarkdownView) Headings() []MarkdownHeading {
	return append([]MarkdownHeading(nil), v.outline...)
}

// WordCount returns the number of whitespace-separated source words.
// ScrollProgress is the vertical scroll position in [0,1].
func (v *MarkdownView) ScrollProgress() float32 {
	if v.host == nil {
		return 0
	}
	_, maxY := v.host.ScrollMax()
	if maxY <= 0 {
		return 0
	}
	_, y := v.host.Offsets()
	return y / maxY
}

// SetScrollProgress scrolls to a fraction of the vertical range.
func (v *MarkdownView) SetScrollProgress(f float32) {
	if v.host == nil {
		return
	}
	_, maxY := v.host.ScrollMax()
	if maxY <= 0 {
		return
	}
	v.host.SetOffsets(0, f*maxY)
	v.MarkForRedraw()
}

func (v *MarkdownView) WordCount() int {
	if v.wordCount == 0 && v.text != "" {
		return len(strings.Fields(v.text))
	}
	return v.wordCount
}

func NewMarkdownView() *MarkdownView {
	v := &MarkdownView{
		BaseWidget:    *meui.NewBaseWidget(),
		MarkdownTheme: theme.DefaultMarkdownTheme,
		dirty:         true,
	}
	v.host = NewScrollbarHost()
	v.host.SetOwner(v)
	v.host.SetOnChange(func() {
		v.MarkForRedraw()
		if v.OnScroll != nil {
			v.OnScroll(v.ScrollProgress())
		}
	})
	return v
}

func (v *MarkdownView) SetText(text string) *MarkdownView {
	v.text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	v.wordCount = len(strings.Fields(v.text))
	v.selActive = false
	v.dirty = true
	v.MarkForRedraw()
	return v
}

func (v *MarkdownView) Text() string { return v.text }

func (v *MarkdownView) Append(chunk string) *MarkdownView {
	v.text += strings.ReplaceAll(strings.ReplaceAll(chunk, "\r\n", "\n"), "\r", "\n")
	v.wordCount = len(strings.Fields(v.text))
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
	v.baseDir = filepath.Dir(path)
	if data, err := readTextResource(path); err == nil {
		v.SetText(string(data))
	}
}

func (v *MarkdownView) HasSelection() bool {
	return v.selActive && (v.selAnchorLine != v.selCursorLine || v.selAnchorCol != v.selCursorCol)
}

func (v *MarkdownView) plainLines() []string {
	out := make([]string, len(v.lines))
	for i := range v.lines {
		out[i] = v.lines[i].text
	}
	return out
}

func (v *MarkdownView) SelectedText() string {
	if !v.HasSelection() {
		return ""
	}
	lines := v.plainLines()
	al, ac := v.selAnchorLine, v.selAnchorCol
	cl, cc := v.selCursorLine, v.selCursorCol
	if al > cl || (al == cl && ac > cc) {
		al, ac, cl, cc = cl, cc, al, ac
	}
	if al < 0 || al >= len(lines) {
		return ""
	}
	if cl >= len(lines) {
		cl, cc = len(lines)-1, len(lines[len(lines)-1])
	}
	if al == cl {
		return sliceBytes(lines[al], ac, cc)
	}
	var b strings.Builder
	b.WriteString(sliceBytes(lines[al], ac, len(lines[al])))
	for i := al + 1; i < cl; i++ {
		b.WriteByte('\n')
		b.WriteString(lines[i])
	}
	b.WriteByte('\n')
	b.WriteString(sliceBytes(lines[cl], 0, cc))
	return b.String()
}

func sliceBytes(s string, a, b int) string {
	if a < 0 {
		a = 0
	}
	if b > len(s) {
		b = len(s)
	}
	if a > b {
		a = b
	}
	return s[a:b]
}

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

func (v *MarkdownView) styledFont(base graphics.Font, st mdSpanStyle) graphics.Font {
	if st.code {
		return v.monoFont()
	}
	if !st.bold && !st.italic {
		return base
	}
	family := ""
	if base != nil && base.Face() != nil {
		family = base.Face().Family()
	}
	w := weight.Regular
	if st.bold {
		w = weight.Bold
	}
	s := slant.Upright
	if st.italic {
		s = slant.Italic
	}
	if face := graphics.MatchFontFace(family, w, spacing.Standard, s); face != nil {
		return face.Font(base.Size())
	}
	return base
}

func (v *MarkdownView) contextWidth(rect graphics.Rect) float32 { return rect.Width - 24 }

// parseInline turns the common inline Markdown markers into styled runs. It
// is deliberately forgiving: an unmatched marker is ordinary text.
func parseInline(text string) []mdInline {
	var out []mdInline
	var st mdSpanStyle
	appendText := func(s string, style mdSpanStyle) {
		if s == "" {
			return
		}
		if len(out) > 0 && out[len(out)-1].st == style {
			out[len(out)-1].text += s
			return
		}
		out = append(out, mdInline{text: s, st: style})
	}
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) {
			appendText(text[i+1:i+2], st)
			i += 2
			continue
		}
		if strings.HasPrefix(text[i:], "**") {
			st.bold = !st.bold
			i += 2
			continue
		}
		if strings.HasPrefix(text[i:], "__") {
			st.bold = !st.bold
			i += 2
			continue
		}
		if strings.HasPrefix(text[i:], "~~") {
			st.strike = !st.strike
			i += 2
			continue
		}
		if strings.HasPrefix(text[i:], "==") {
			st.highlight = !st.highlight
			i += 2
			continue
		}
		if text[i] == '`' {
			if j := strings.IndexByte(text[i+1:], '`'); j >= 0 {
				code := st
				code.code = true
				appendText(text[i+1:i+1+j], code)
				i += j + 2
				continue
			}
		}
		if text[i] == '[' {
			if j := strings.Index(text[i:], "]("); j >= 0 {
				if k := strings.IndexByte(text[i+j+2:], ')'); k >= 0 {
					label := text[i+1 : i+j]
					url := text[i+j+2 : i+j+2+k]
					link := st
					link.link = url
					appendText(label, link)
					i += j + 2 + k + 1
					continue
				}
			}
		}
		if text[i] == '*' || text[i] == '_' {
			st.italic = !st.italic
			i++
			continue
		}
		start := i
		for i < len(text) && !strings.ContainsRune("*_~=`[\\", rune(text[i])) {
			i++
		}
		if start == i {
			i++
		}
		appendText(text[start:i], st)
	}
	return out
}

func (v *MarkdownView) inlineSpans(text string, base graphics.Font, ink graphics.Color, mt *theme.MarkdownTheme) []mdTextSpan {
	segs := parseInline(text)
	var spans []mdTextSpan
	for _, seg := range segs {
		f := v.styledFont(base, seg.st)
		inkColor := ink
		if seg.st.link != "" {
			inkColor = mt.LinkInk
		}
		if seg.st.code && mt.InlineCodeInk != 0 {
			inkColor = mt.InlineCodeInk
		}
		s := mdTextSpan{
			text: seg.text, font: f, ink: inkColor, w: f.SimpleWidth(seg.text),
			strike: seg.st.strike, underline: seg.st.link != "",
			code: seg.st.code, link: seg.st.link,
		}
		if seg.st.code {
			s.codeBg = mt.InlineCodeBackground
		}
		if seg.st.highlight {
			s.highlight = mt.SearchHighlightInk
		}
		spans = append(spans, s)
	}
	return spans
}

func (v *MarkdownView) rebuild(width float32) {
	v.layoutW = width
	v.lines = v.lines[:0]
	v.links = v.links[:0]
	v.linkRects = v.linkRects[:0]
	mt := v.theme()
	base := v.baseFont()
	mono := v.monoFont()
	avail := width - 24
	if avail < 40 {
		avail = 40
	}
	body := mt.TextInk
	if body == 0 {
		body = theme.DefaultTheme.TextPrimary
	}
	y := float32(0)
	add := func(l mdPaintLine) *mdPaintLine {
		l.y = y
		v.lines = append(v.lines, l)
		y += l.h
		return &v.lines[len(v.lines)-1]
	}

	// layout wraps styled words and returns the next line's spans.
	layout := func(text string, indent, h float32, ink graphics.Color, base graphics.Font) {
		text = v.expandFootnoteRefs(text)
		spans := v.inlineSpans(text, base, ink, mt)
		if len(spans) == 0 {
			return
		}
		var line []mdTextSpan
		var lineW float32
		maxW := avail - indent
		if maxW < 40 {
			maxW = 40
		}
		flush := func() {
			if len(line) == 0 {
				return
			}
			x := float32(12 + indent)
			for i := range line {
				line[i].x = x
				x += line[i].w
			}
			textLine := ""
			for _, s := range line {
				textLine += s.text
			}
			add(mdPaintLine{x: 12 + indent, h: h, font: base, ink: ink, text: textLine, spans: line})
			line = nil
			lineW = 0
		}
		for _, span := range spans {
			fields := strings.Fields(span.text)
			if len(fields) == 0 {
				continue
			}
			for _, word := range fields {
				ws := span
				ws.text = word
				ws.w = ws.font.SimpleWidth(word)
				spaceW := ws.font.SimpleWidth(" ")
				if lineW > 0 && lineW+spaceW+ws.w > maxW {
					flush()
				}
				if lineW > 0 {
					sp := ws
					sp.text = " "
					sp.w = spaceW
					line = append(line, sp)
					lineW += spaceW
				}
				line = append(line, ws)
				lineW += ws.w
			}
		}
		flush()
	}

	v.wordCount = len(strings.Fields(v.text))
	if v.images == nil {
		v.images = map[string]*graphics.Image{}
	}
	v.footnotes = map[string]string{}
	v.footnoteIDs = map[string]int{}
	v.footnoteY = map[int]float32{}
	v.outline = nil
	rawLines := strings.Split(v.text, "\n")
	startLine := 0
	if len(rawLines) > 0 && strings.TrimSpace(rawLines[0]) == "---" {
		for j := 1; j < len(rawLines); j++ {
			if strings.TrimSpace(rawLines[j]) == "---" {
				startLine = j + 1
				break
			}
		}
	}
	var toc []MarkdownHeading
	inFence := false
	for i := startLine; i < len(rawLines); i++ {
		t := strings.TrimSpace(rawLines[i])
		if strings.HasPrefix(t, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if n := headingLevel(t); n > 0 {
			toc = append(toc, MarkdownHeading{Level: n, Text: headingText(t)})
		}
		if id, text, ok := parseFootnoteDef(t); ok {
			v.footnotes[id] = text
			if _, seen := v.footnoteIDs[id]; !seen {
				v.footnoteIDs[id] = len(v.footnoteIDs) + 1
			}
		}
	}
	code := false
	codeLang := ""
	tocDone := false
	for i := startLine; i < len(rawLines); i++ {
		raw := expandEditorTabs(rawLines[i], 4)
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "```") {
			if !code {
				code = true
				codeLang = strings.TrimSpace(strings.TrimPrefix(trim, "```"))
				y += 4
				if codeLang != "" {
					lbl := mdPaintLine{x: 16, h: base.LineHeight() * 1.2, font: base, ink: mt.CodeLabelInk, text: codeLang, bg: mt.CodeBackground}
					add(lbl)
				}
			} else {
				code = false
				y += 6
			}
			continue
		}
		if code {
			spans := markdownCodeSpans(raw, codeLang, mono, mt)
			add(mdPaintLine{x: 16, h: mono.LineHeight() * 1.35, font: mono, ink: mt.CodeTextInk, text: raw, spans: spans, bg: mt.CodeBackground, code: true})
			continue
		}
		if trim == "" {
			gap := mt.BlockGap
			if gap <= 0 {
				gap = 8
			}
			y += gap
			continue
		}
		if !tocDone && strings.EqualFold(trim, "[TOC]") {
			tocDone = true
			tocInk := body
			if len(mt.HeadingInk) > 0 {
				tocInk = mt.HeadingInk[0]
			}
			layout("Contents", 0, base.LineHeight()*1.3, tocInk, base)
			for _, h := range toc {
				layout("  "+h.Text, float32(12+h.Level*4), base.LineHeight()*1.4, body, base)
			}
			continue
		}
		if id, _, ok := parseFootnoteDef(trim); ok {
			_ = id
			continue
		}
		if alt, url, ok := parseImage(trim); ok {
			img, iw, ih := v.imageFor(url, alt)
			if img != nil && iw > 0 && ih > 0 {
				maxW := avail - 24
				scale := float32(1)
				if iw > maxW {
					scale = maxW / iw
				}
				iw *= scale
				ih *= scale
				if ih > 360 {
					scale = 360 / ih
					iw *= scale
					ih *= scale
				}
				add(mdPaintLine{x: 12, h: ih + 8, text: alt, font: base, ink: body, img: img, imgW: iw, imgH: ih})
			} else {
				layout(alt, 0, base.LineHeight()*1.4, body, base)
			}
			continue
		}
		if strings.HasPrefix(trim, "---") || strings.HasPrefix(trim, "***") || strings.HasPrefix(trim, "___") {
			add(mdPaintLine{h: 12, rule: true, font: base, ink: mt.RuleInk})
			continue
		}
		if n := headingLevel(trim); n > 0 {
			sz := base.Size() + float32(9-n)
			hf := base
			if face := base.Face(); face != nil {
				hf = face.Font(sz)
			}
			ink := body
			if len(mt.HeadingInk) > 0 {
				ink = mt.HeadingInk[0]
			}
			if n <= len(mt.HeadingInk) {
				ink = mt.HeadingInk[n-1]
			}
			lineIndex := len(v.lines)
			layout(trim[n+1:], 0, hf.LineHeight()*1.25, ink, hf)
			v.outline = append(v.outline, MarkdownHeading{Level: n, Text: headingText(trim), Line: lineIndex})
			y += 4
			continue
		}
		if strings.HasPrefix(trim, "> ") {
			layout(strings.TrimPrefix(trim, "> "), 12, base.LineHeight()*1.4, mt.QuoteInk, base)
			if len(v.lines) > 0 {
				v.lines[len(v.lines)-1].quote = true
				v.lines[len(v.lines)-1].bg = mt.QuoteBackground
				v.lines[len(v.lines)-1].x += 10
			}
			continue
		}
		if strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") {
			bodyText := trim[2:]
			task := 0
			if len(bodyText) >= 4 && (strings.HasPrefix(bodyText, "[ ] ") || strings.HasPrefix(bodyText, "[x] ") || strings.HasPrefix(bodyText, "[X] ")) {
				if bodyText[1] == ' ' {
					task = 1
				} else {
					task = 2
				}
				bodyText = bodyText[4:]
			}
			if task > 0 {
				bodyText = v.expandFootnoteRefs(bodyText)
				spans := v.inlineSpans(bodyText, base, body, mt)
				x := float32(32)
				for i := range spans {
					spans[i].x = x
					x += spans[i].w
				}
				textLine := ""
				for _, s := range spans {
					textLine += s.text
				}
				add(mdPaintLine{x: 32, h: base.LineHeight() * 1.4, font: base, ink: body, task: task, sourceLine: i, spans: spans, text: textLine})
			} else {
				bodyText = v.expandFootnoteRefs(bodyText)
				bodyText = v.expandFootnoteRefs(bodyText)
				spans := v.inlineSpans(bodyText, base, body, mt)
				x := float32(30)
				for i := range spans {
					spans[i].x = x
					x += spans[i].w
				}
				textLine := ""
				for _, sp := range spans {
					textLine += sp.text
				}
				add(mdPaintLine{x: 30, h: base.LineHeight() * 1.4, font: base, ink: body, bullet: true, spans: spans, text: textLine})
			}
			continue
		}
		if looksOrdered(trim) {
			layout(trim, 14, base.LineHeight()*1.4, body, base)
			continue
		}
		if strings.Contains(trim, "|") && strings.Count(trim, "|") >= 2 {
			start := i
			var rows []string
			for i < len(rawLines) {
				t := strings.TrimSpace(rawLines[i])
				if !strings.Contains(t, "|") || strings.Count(t, "|") < 2 {
					break
				}
				rows = append(rows, t)
				i++
			}
			i--
			v.layoutTable(rows, base, mt, avail, add)
			_ = start
			continue
		}
		layout(trim, 0, base.LineHeight()*1.4, body, base)
	}
	if len(v.footnotes) > 0 {
		y += 8
		add(mdPaintLine{h: 12, rule: true, font: base, ink: mt.RuleInk})
		for n := 1; n <= len(v.footnoteIDs); n++ {
			for id, num := range v.footnoteIDs {
				if num != n {
					continue
				}
				text := fmtInt(n) + ". " + v.footnotes[id]
				add(mdPaintLine{x: 12, h: base.LineHeight() * 1.4, font: base, ink: body, text: text, footnote: n})
			}
		}
	}
	if len(v.lines) == 0 {
		add(mdPaintLine{x: 12, h: base.LineHeight(), font: base, ink: body})
	}
	yy := float32(8)
	for i := range v.lines {
		v.lines[i].y = yy
		yy += v.lines[i].h
	}
	for i := range v.outline {
		if v.outline[i].Line >= 0 && v.outline[i].Line < len(v.lines) {
			v.outline[i].Y = v.lines[v.outline[i].Line].y
		}
	}
	for i := range v.lines {
		if v.lines[i].footnote > 0 {
			v.footnoteY[v.lines[i].footnote] = v.lines[i].y
		}
	}
	v.dirty = false
}

func (v *MarkdownView) layoutTable(rows []string, base graphics.Font, mt *theme.MarkdownTheme, avail float32, add func(mdPaintLine) *mdPaintLine) {
	type row struct {
		cells []string
	}
	var parsed []row
	header := false
	for _, raw := range rows {
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "|") {
			trim = trim[1:]
		}
		if strings.HasSuffix(trim, "|") {
			trim = trim[:len(trim)-1]
		}
		parts := strings.Split(trim, "|")
		isSep := len(parts) > 0
		for _, p := range parts {
			t := strings.TrimSpace(strings.Trim(p, ":"))
			if t == "" || strings.Trim(t, "-") != "" {
				isSep = false
				break
			}
		}
		if isSep {
			if len(parsed) == 1 {
				header = true
			}
			continue
		}
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		parsed = append(parsed, row{cells: parts})
	}
	if len(parsed) == 0 {
		return
	}
	cols := 0
	for _, r := range parsed {
		if len(r.cells) > cols {
			cols = len(r.cells)
		}
	}
	if cols == 0 {
		return
	}
	padX := mt.TableCellPadX
	if padX <= 0 {
		padX = 8
	}
	widths := make([]float32, cols)
	for _, r := range parsed {
		for c := 0; c < len(r.cells) && c < cols; c++ {
			w := base.SimpleWidth(r.cells[c]) + 2*padX
			if w > widths[c] {
				widths[c] = w
			}
		}
	}
	total := float32(0)
	for _, w := range widths {
		total += w
	}
	for total > avail && total > 0 {
		scale := avail / total
		for i := range widths {
			widths[i] *= scale
		}
		total = avail
	}
	aligns := make([]byte, cols)
	for _, raw := range rows {
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "|") {
			trim = trim[1:]
		}
		if strings.HasSuffix(trim, "|") {
			trim = trim[:len(trim)-1]
		}
		parts := strings.Split(trim, "|")
		all := len(parts) > 0
		for ci, p := range parts {
			v := strings.TrimSpace(p)
			if strings.Trim(v, "-: ") != "" {
				all = false
				break
			}
			if ci < len(aligns) {
				switch {
				case strings.HasPrefix(v, ":") && strings.HasSuffix(v, ":"):
					aligns[ci] = 'c'
				case strings.HasSuffix(v, ":"):
					aligns[ci] = 'r'
				default:
					aligns[ci] = 'l'
				}
			}
		}
		if all {
			break
		}
	}
	padY := mt.TableCellPadY
	if padY <= 0 {
		padY = 4
	}
	rowH := base.LineHeight() + 2*padY
	if mt.TableRowMinHeight > rowH {
		rowH = mt.TableRowMinHeight
	}
	for ri, r := range parsed {
		cells := make([]mdTableCell, 0, cols)
		x := float32(0)
		for c := 0; c < cols; c++ {
			text := ""
			if c < len(r.cells) {
				text = r.cells[c]
			}
			h := header && ri == 0
			spans := v.inlineSpans(text, base, mt.TextInk, mt)
			cells = append(cells, mdTableCell{text: text, x: x, w: widths[c], header: h, align: aligns[c], spans: spans})
			x += widths[c]
		}
		bg := mt.TableRowEvenBackground
		if ri%2 == 1 {
			bg = mt.TableRowOddBackground
		}
		if header && ri == 0 {
			bg = mt.TableHeaderBackground
		}
		add(mdPaintLine{x: 12, h: rowH, font: base, ink: mt.TextInk, table: true, tableWidth: total, cells: cells, bg: bg})
	}
}

func (v *MarkdownView) lineAt(y float32) int {
	_, offY := v.host.Offsets()
	for i := range v.lines {
		if y+offY >= v.lines[i].y && y+offY <= v.lines[i].y+v.lines[i].h {
			return i
		}
	}
	if len(v.lines) == 0 {
		return -1
	}
	if y+offY < v.lines[0].y {
		return 0
	}
	return len(v.lines) - 1
}

func (v *MarkdownView) colAt(line int, x float32) int {
	if line < 0 || line >= len(v.lines) {
		return 0
	}
	l := v.lines[line]
	last := 0
	for _, s := range l.spans {
		if x < s.x+s.w/2 {
			return last
		}
		last += len(s.text)
	}
	return len(l.text)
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
	total := float32(16)
	if len(v.lines) > 0 {
		l := v.lines[len(v.lines)-1]
		total = l.y + l.h + 16
	}
	v.host.SetExtents(rect.Width, total, rect.Width, rect.Height)
	v.host.LayoutBars(rect.Width, rect.Height)
	_, offY := v.host.Offsets()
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
	v.links = v.links[:0]
	v.linkRects = v.linkRects[:0]
	if v.HasSelection() {
		v.paintSelection(canvas, rect, offY)
	}
	v.paintPreviewFind(canvas, rect, offY, v.baseFont(), false)

	for i := range v.lines {
		l := &v.lines[i]
		y := rect.Y + l.y - offY
		if y+l.h < rect.Y || y > rect.Y+rect.Height {
			continue
		}
		if l.img != nil {
			canvas.DrawImageInRect(l.img, graphics.NewRect(rect.X+l.x, y+4, l.imgW, l.imgH), nil, nil)
			continue
		}
		if l.bg != 0 {
			p := graphics.NewPaint()
			p.SetColor(l.bg)
			w := l.tableWidth
			if w <= 0 {
				w = contentW - 12
			}
			canvas.DrawRect(graphics.NewRect(rect.X+12, y, w, l.h), p)
		}
		if l.rule {
			p := graphics.NewPaint()
			p.SetColor(mt.RuleInk)
			canvas.DrawLine(rect.X+12, y+l.h/2, rect.X+contentW-10, y+l.h/2, p)
			continue
		}
		if l.quote {
			p := graphics.NewPaint()
			p.SetColor(mt.QuoteInk)
			canvas.DrawRect(graphics.NewRect(rect.X+12, y, mt.QuoteBarWidth, l.h), p)
		}
		if l.task > 0 {
			box := graphics.NewPaint()
			box.SetColor(mt.TaskTodoInk)
			if l.task == 2 {
				box.SetColor(mt.TaskDoneInk)
			}
			box.SetStrokeWidth(1)
			canvas.DrawRect(graphics.NewRect(rect.X+16, y+l.h/2-4, 8, 8), box)
			if l.task == 2 {
				check := graphics.NewPaint()
				check.SetColor(mt.TaskDoneInk)
				check.SetStrokeWidth(1.5)
				canvas.DrawLine(rect.X+17, y+l.h/2, rect.X+19.5, y+l.h/2+2.5, check)
				canvas.DrawLine(rect.X+19.5, y+l.h/2+2.5, rect.X+23, y+l.h/2-2, check)
			}
		}
		if l.table {
			p := graphics.NewPaint()
			p.SetColor(mt.TableBorderInk)
			p.SetStrokeWidth(1)
			x := rect.X + l.x
			canvas.DrawLine(x, y, x, y+l.h, p)
			for _, c := range l.cells {
				ca := rect.X + l.x + c.x
				canvas.DrawLine(ca+c.w, y, ca+c.w, y+l.h, p)
				ink := mt.TextInk
				if c.header {
					ink = mt.TableHeaderInk
				}
				textW := float32(0)
				for _, sp := range c.spans {
					textW += sp.w
				}
				tx := ca + mt.TableCellPadX
				switch c.align {
				case 'c':
					tx = ca + (c.w-textW)/2
				case 'r':
					tx = ca + c.w - mt.TableCellPadX - textW
				}
				for _, sp := range c.spans {
					p2 := graphics.NewPaint()
					p2.SetColor(sp.ink)
					if c.header && ink != 0 {
						p2.SetColor(ink)
					}
					t := graphics.NewText(sp.text, &graphics.TextDecoration{Font: sp.font, OnBackgroundInk: p2.Color()})
					t.Draw(canvas, tx, y+mt.TableCellPadY+l.font.Baseline())
					tx += sp.w
				}
			}
			line := graphics.NewPaint()
			line.SetColor(mt.TableBorderInk)
			canvas.DrawLine(rect.X+l.x, y+l.h, rect.X+l.x+l.tableWidth, y+l.h, line)
			continue
		}
		if l.bullet {
			dot := graphics.NewPaint()
			dot.SetColor(mt.ListMarkerInk)
			canvas.DrawOval(graphics.NewRect(rect.X+16, y+l.h/2-2, 4, 4), dot)
		}
		baseline := y + (l.h-l.font.LineHeight())/2 + l.font.Baseline()
		for _, s := range l.spans {
			if s.codeBg != 0 {
				p := graphics.NewPaint()
				p.SetColor(s.codeBg)
				canvas.DrawRect(graphics.NewRect(rect.X+s.x, y+1, s.w, l.h-2), p)
			}
			if s.highlight != 0 {
				p := graphics.NewPaint()
				p.SetColor(s.highlight)
				canvas.DrawRect(graphics.NewRect(rect.X+s.x, y+1, s.w, l.h-2), p)
			}
			p := graphics.NewPaint()
			p.SetColor(s.ink)
			t := graphics.NewText(s.text, &graphics.TextDecoration{Font: s.font, OnBackgroundInk: p.Color(), StrikeThrough: s.strike})
			t.Draw(canvas, rect.X+s.x, baseline)
			if s.underline {
				u := graphics.NewPaint()
				u.SetColor(s.ink)
				canvas.DrawLine(rect.X+s.x, baseline+2, rect.X+s.x+s.w, baseline+2, u)
			}
			if s.link != "" {
				lr := mdLinkRect{rect: graphics.NewRect(rect.X+s.x, y, s.w, l.h), url: s.link}
				l.links = append(l.links, lr)
				v.linkRects = append(v.linkRects, lr)
				v.links = append(v.links, lr)
			}
		}
	}

	canvas.Restore()
	v.paintPreviewFind(canvas, rect, offY, v.baseFont(), true)
	v.host.PaintBars(canvas)
}

func (v *MarkdownView) paintSelection(canvas *graphics.Canvas, rect graphics.Rect, offY float32) {
	if len(v.lines) == 0 {
		return
	}
	al, ac := v.selAnchorLine, v.selAnchorCol
	cl, cc := v.selCursorLine, v.selCursorCol
	if al > cl || (al == cl && ac > cc) {
		al, ac, cl, cc = cl, cc, al, ac
	}
	p := graphics.NewPaint()
	p.SetColor(graphics.Color(0x553A6EA5))
	for i := al; i <= cl && i < len(v.lines); i++ {
		l := v.lines[i]
		a, b := 0, len(l.text)
		if i == al {
			a = min(ac, b)
		}
		if i == cl {
			b = min(cc, b)
		}
		if a >= b {
			continue
		}
		x1 := rect.X + l.x
		x2 := x1
		col := 0
		for _, s := range l.spans {
			next := col + len(s.text)
			if next > a && col < b {
				if col <= a {
					x1 = rect.X + s.x + float32(a-col)/max(1, float32(len(s.text)))*s.w
				}
				if next >= b {
					x2 = rect.X + s.x + float32(b-col)/max(1, float32(len(s.text)))*s.w
				}
			}
			col = next
		}
		if x2 <= x1 {
			x2 = x1 + 4
		}
		canvas.DrawRect(graphics.NewRect(x1, rect.Y+l.y-offY, x2-x1, l.h), p)
	}
}

func (v *MarkdownView) OnMouseDown(x, y float32, button int) bool {
	if v == nil || !v.Enabled() || button != 0 {
		return false
	}
	r := v.FrameRect()
	if v.host != nil && v.host.HandleMouseDown(r.Width, r.Height, x, y, button) {
		v.MarkForRedraw()
		return true
	}
	lineIdx := v.lineAt(y)
	if lineIdx >= 0 && lineIdx < len(v.lines) && v.lines[lineIdx].task > 0 && x < 40 {
		l := &v.lines[lineIdx]
		nowDone := l.task != 2
		if nowDone {
			l.task = 2
		} else {
			l.task = 1
		}
		if v.OnTaskToggle != nil {
			v.OnTaskToggle(l.sourceLine, nowDone)
		}
		v.MarkForRedraw()
		return true
	}
	for _, lr := range v.linkRects {
		if x >= lr.rect.X && x <= lr.rect.X+lr.rect.Width && y >= lr.rect.Y && y <= lr.rect.Y+lr.rect.Height {
			if strings.HasPrefix(lr.url, "#fn-") {
				id := strings.TrimPrefix(lr.url, "#fn-")
				if n, ok := v.footnoteIDs[id]; ok {
					if fy, ok := v.footnoteY[n]; ok {
						v.host.SetOffsets(0, fy-20)
						v.MarkForRedraw()
					}
				}
				return true
			}
			_ = platform.OpenURL(lr.url)
			return true
		}
	}
	line := lineIdx
	col := v.colAt(line, x)
	v.selAnchorLine, v.selAnchorCol = line, col
	v.selCursorLine, v.selCursorCol = line, col
	v.selActive = false
	v.dragging = true
	v.MarkForRedraw()
	return true
}

func (v *MarkdownView) OnMouseUp(x, y float32, button int) bool {
	v.dragging = false
	if v.host != nil {
		v.host.HandleMouseUp(x, y, button)
		v.MarkForRedraw()
	}
	return false
}

func (v *MarkdownView) OnMouseMove(x, y float32) {
	if v.dragging {
		line := v.lineAt(y)
		col := v.colAt(line, x)
		if line != v.selCursorLine || col != v.selCursorCol {
			v.selCursorLine, v.selCursorCol = line, col
			v.selActive = line != v.selAnchorLine || col != v.selAnchorCol
			v.MarkForRedraw()
		}
	}
	if v.host != nil {
		v.host.UpdateHover(x, y)
		v.host.HandleMouseMove(x, y)
	}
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
	if v.findActive {
		if v.handlePreviewFindKey(key, mod) {
			return true
		}
	}
	if key == platform.KeyF && mod.ControlDown() {
		v.OpenFind()
		return true
	}
	if key == platform.KeyA && mod.ControlDown() {
		v.SelectAll()
		return true
	}
	if key == platform.KeyC && mod.ControlDown() {
		if text := v.SelectedText(); text != "" {
			platform.GlobalClipboard.SetText(text)
		}
		return true
	}
	_, yoff := v.host.Offsets()
	switch key {
	case platform.KeyPageDown:
		v.host.SetOffsets(0, yoff+v.FrameRect().Height*0.8)
	case platform.KeyPageUp:
		v.host.SetOffsets(0, yoff-v.FrameRect().Height*0.8)
	case platform.KeyHome:
		v.host.SetOffsets(0, 0)
	case platform.KeyEnd:
		v.host.SetOffsets(0, unreachableContentHeight(v.lines))
	default:
		return false
	}
	v.MarkForRedraw()
	return true
}

func unreachableContentHeight(lines []mdPaintLine) float32 {
	if len(lines) == 0 {
		return 0
	}
	l := lines[len(lines)-1]
	return l.y + l.h
}

func (v *MarkdownView) SelectAll() {
	if len(v.lines) == 0 {
		return
	}
	v.selAnchorLine, v.selAnchorCol = 0, 0
	v.selCursorLine = len(v.lines) - 1
	v.selCursorCol = len(v.lines[len(v.lines)-1].text)
	if v.selCursorLine == 0 && v.selCursorCol == 0 {
		return
	}
	v.selActive = true
	v.MarkForRedraw()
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
	if len(v.lines) == 0 || v.SourceOffsetAt(0, 0) == -1 {
		return nil
	}
	if x < 12 || x > v.FrameRect().Width-12 {
		return nil
	}
	return platform.TextCursor()
}

func (v *MarkdownView) SourceOffsetAt(x, y float32) int {
	if v == nil || v.text == "" || len(v.lines) == 0 {
		return -1
	}
	return 0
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

func plainRuneOffsets(text string, src int) []int {
	out := make([]int, 0, len(text))
	for i := range text {
		out = append(out, src+i)
	}
	return out
}

func headingText(s string) string {
	if n := headingLevel(s); n > 0 {
		return strings.TrimSpace(s[n:])
	}
	return strings.TrimSpace(s)
}

func parseFootnoteDef(line string) (id, text string, ok bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "[^") {
		return "", "", false
	}
	end := strings.Index(t, "]:")
	if end < 3 {
		return "", "", false
	}
	id = t[2:end]
	text = strings.TrimSpace(t[end+2:])
	if id == "" {
		return "", "", false
	}
	return id, text, true
}

func (v *MarkdownView) expandFootnoteRefs(text string) string {
	if len(v.footnoteIDs) == 0 {
		return text
	}
	for id, n := range v.footnoteIDs {
		text = strings.ReplaceAll(text, "[^"+id+"]", "["+fmtInt(n)+"](#fn-"+id+")")
	}
	return text
}

func fmtInt(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (v *MarkdownView) imageFor(url, alt string) (*graphics.Image, float32, float32) {
	if v.images == nil {
		v.images = map[string]*graphics.Image{}
	}
	if img, ok := v.images[url]; ok {
		return img, float32(img.Width()), float32(img.Height())
	}
	path := url
	if !filepath.IsAbs(path) {
		path = filepath.Join(v.baseDir, path)
	}
	img, err := graphics.NewImageFromFilePathOrURL(path, 1)
	if err != nil {
		return nil, 0, 0
	}
	v.images[url] = img
	return img, float32(img.Width()), float32(img.Height())
}

func parseImage(line string) (alt, url string, ok bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "![") {
		return "", "", false
	}
	end := strings.Index(t, "](")
	if end < 0 {
		return "", "", false
	}
	close := strings.IndexByte(t[end+2:], ')')
	if close < 0 {
		return "", "", false
	}
	return t[2:end], t[end+2 : end+2+close], true
}

func markdownCodeSpans(line, language string, mono graphics.Font, mt *theme.MarkdownTheme) []mdTextSpan {
	lang := strings.ToLower(strings.TrimSpace(language))
	if lang == "" {
		return []mdTextSpan{{text: line, font: mono, ink: mt.CodeTextInk, w: mono.SimpleWidth(line), x: 16}}
	}
	runs := highlightLine(line, lang, GlobalSyntaxTheme)
	var spans []mdTextSpan
	x := float32(16)
	for _, r := range runs {
		ink := r.style.Color
		if ink == 0 {
			ink = mt.CodeTextInk
		}
		sp := mdTextSpan{text: r.text, font: mono, ink: ink, w: mono.SimpleWidth(r.text), x: x}
		spans = append(spans, sp)
		x += sp.w
	}
	if len(spans) == 0 {
		return []mdTextSpan{{text: line, font: mono, ink: mt.CodeTextInk, w: mono.SimpleWidth(line), x: 16}}
	}
	return spans
}

// OpenFind opens the in-preview find bar.
func (v *MarkdownView) OpenFind() {
	v.findActive = true
	v.findIndex = -1
	v.refreshPreviewFind()
	v.MarkForRedraw()
}

// CloseFind closes the preview find bar.
func (v *MarkdownView) CloseFind() {
	v.findActive = false
	v.findMatches = nil
	v.findIndex = -1
	v.MarkForRedraw()
}

// SetFindQuery updates the preview query and highlights matches.
func (v *MarkdownView) SetFindQuery(q string) {
	v.findQuery = q
	v.refreshPreviewFind()
	v.MarkForRedraw()
}

// PreviewFindMatchCount returns the number of rendered lines containing the query.
func (v *MarkdownView) PreviewFindMatchCount() int { return len(v.findMatches) }

func (v *MarkdownView) refreshPreviewFind() {
	v.findMatches = nil
	v.findIndex = -1
	if v.findQuery == "" {
		return
	}
	q := strings.ToLower(v.findQuery)
	for i, l := range v.lines {
		if strings.Contains(strings.ToLower(l.text), q) {
			v.findMatches = append(v.findMatches, i)
		}
	}
	if len(v.findMatches) > 0 {
		v.findIndex = 0
	}
}

// FindNext scrolls to the next matching rendered line.
func (v *MarkdownView) FindNext() bool {
	if len(v.findMatches) == 0 {
		v.refreshPreviewFind()
	}
	if len(v.findMatches) == 0 {
		return false
	}
	v.findIndex = (v.findIndex + 1) % len(v.findMatches)
	v.scrollToLine(v.findMatches[v.findIndex])
	return true
}

// FindPrev scrolls to the previous matching rendered line.
func (v *MarkdownView) FindPrev() bool {
	if len(v.findMatches) == 0 {
		v.refreshPreviewFind()
	}
	if len(v.findMatches) == 0 {
		return false
	}
	v.findIndex--
	if v.findIndex < 0 {
		v.findIndex = len(v.findMatches) - 1
	}
	v.scrollToLine(v.findMatches[v.findIndex])
	return true
}

func (v *MarkdownView) scrollToLine(i int) {
	if i < 0 || i >= len(v.lines) {
		return
	}
	h := v.FrameRect().Height
	y := v.lines[i].y
	if y > h/2 {
		y -= h / 2
	} else {
		y = 0
	}
	v.host.SetOffsets(0, y)
	v.MarkForRedraw()
}

func (v *MarkdownView) handlePreviewFindKey(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyEscape:
		v.CloseFind()
		return true
	case platform.KeyBackspace:
		rs := []rune(v.findQuery)
		if len(rs) > 0 {
			v.findQuery = string(rs[:len(rs)-1])
			v.refreshPreviewFind()
			v.MarkForRedraw()
		}
		return true
	case platform.KeyReturn, platform.KeyNumPadEnter:
		if mod.ShiftDown() {
			v.FindPrev()
		} else {
			v.FindNext()
		}
		return true
	case platform.KeyUp:
		v.FindPrev()
		return true
	case platform.KeyDown:
		v.FindNext()
		return true
	}
	return false
}

// OnCharacter edits the preview find query when open.
func (v *MarkdownView) OnCharacter(r rune) {
	if !v.findActive || r < 32 {
		return
	}
	v.findQuery += string(r)
	v.refreshPreviewFind()
	v.MarkForRedraw()
}

func (v *MarkdownView) paintPreviewFind(canvas *graphics.Canvas, rect graphics.Rect, offY float32, f graphics.Font, barOnly bool) {
	if !v.findActive {
		return
	}
	if barOnly {
		w := float32(300)
		if w > rect.Width-24 {
			w = rect.Width - 24
		}
		x := rect.X + rect.Width - w - 12
		y := rect.Y + 8
		bar := graphics.NewPaint()
		bar.SetColor(v.theme().QuoteBackground)
		canvas.DrawRoundedRect(graphics.NewRect(x, y, w, f.LineHeight()+10), 3, 3, bar)
		ink := graphics.NewPaint()
		ink.SetColor(v.theme().TextInk)
		status := fmt.Sprintf("Find: %s", v.findQuery)
		if len(v.findMatches) > 0 {
			status += fmt.Sprintf("  (%d/%d)", v.findIndex+1, len(v.findMatches))
		}
		t := graphics.NewText(status, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
		t.Draw(canvas, x+8, y+5+f.Baseline())
		return
	}
	// Highlight matching rows behind the content.
	p := graphics.NewPaint()
	p.SetColor(v.theme().SearchHighlightInk)
	for _, i := range v.findMatches {
		if i < 0 || i >= len(v.lines) {
			continue
		}
		l := v.lines[i]
		y := rect.Y + l.y - offY
		if y+l.h < rect.Y || y > rect.Y+rect.Height {
			continue
		}
		canvas.DrawRect(graphics.NewRect(rect.X+12, y, rect.Width-24, l.h), p)
	}
}
