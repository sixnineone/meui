package widgets

import (
	"fmt"
	"strings"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
)

type wrapRow struct {
	line, start, end int
}

func (e *CodeEditor) wrapRows(contentW float32) []wrapRow {
	f, lh, _ := e.metrics()
	_ = f
	if !e.WordWrap || contentW < 40 {
		rows := make([]wrapRow, len(e.lines))
		for i := range e.lines {
			rows[i] = wrapRow{line: i, start: 0, end: len(e.lines[i])}
		}
		return rows
	}
	base := e.font
	if base == nil {
		base = e.resolveFont()
	}
	var rows []wrapRow
	for _, li := range e.visibleLines() {
		line := e.lines[li]
		if len(line) == 0 {
			rows = append(rows, wrapRow{line: li, start: 0, end: 0})
			continue
		}
		start := 0
		for start < len(line) {
			end := start
			lastSpace := -1
			for end < len(line) {
				next := end + 1
				for next < len(line) && (line[next]&0xC0) == 0x80 {
					next++
				}
				if base.SimpleWidth(line[start:next]) > contentW {
					break
				}
				if line[end] == ' ' || line[end] == '\t' {
					lastSpace = end
				}
				end = next
			}
			if end == start {
				end++
			}
			if end < len(line) && lastSpace > start {
				end = lastSpace
			}
			rows = append(rows, wrapRow{line: li, start: start, end: end})
			start = end
			for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
				start++
			}
		}
	}
	_ = lh
	return rows
}

func (e *CodeEditor) wrappedContentW(rect graphics.Rect, barW float32) float32 {
	f, _, gutter := e.metrics()
	w := rect.Width - gutter - 8 - barW - 8
	if w < 40 {
		w = 40
	}
	_ = f
	return w
}

func (e *CodeEditor) paintWrapped(canvas *graphics.Canvas, rect graphics.Rect) {
	if !e.Visible() || rect.Width <= 2 || rect.Height <= 2 {
		return
	}
	if e.foldDirty {
		e.refreshFolds()
		e.foldDirty = false
	}
	f, lh, gutter := e.metrics()
	e.font, e.lineH, e.gutterW = f, lh, gutter
	ed := e.EditorTheme
	if ed == nil {
		ed = DefaultEditorTheme()
	}
	if e.host == nil {
		e.host = NewScrollbarHost()
		e.host.ShowH = false
		e.host.SetOwner(e)
	}
	e.host.ScrollAmount = lh * 3
	barW := float32(0)
	if e.host.VisibleV() {
		barW = e.host.BarSize
	}
	contentW := rect.Width - barW
	rows := e.wrapRows(e.wrappedContentW(rect, barW))
	total := float32(len(rows)) * lh
	e.host.SetExtents(rect.Width, total, rect.Width, rect.Height)
	e.host.LayoutBars(rect.Width, rect.Height)
	barW = 0
	if e.host.VisibleV() {
		barW = e.host.BarSize
	}
	contentW = rect.Width - barW
	_, sy := e.host.Offsets()

	bg := graphics.NewPaint()
	bg.SetColor(ed.Background)
	canvas.DrawRect(rect, bg)
	canvas.Save()
	canvas.ClipRect(graphics.NewRect(rect.X, rect.Y, contentW, rect.Height), pathop.Intersect, false)
	if gutter > 0 {
		gp := graphics.NewPaint()
		gp.SetColor(ed.GutterBackground)
		canvas.DrawRect(graphics.NewRect(rect.X, rect.Y, gutter, rect.Height), gp)
	}
	textX := rect.X + gutter + 8
	start := int(sy / lh)
	if start < 0 {
		start = 0
	}
	visible := int(rect.Height/lh) + 2
	for ri := start; ri < len(rows) && ri < start+visible; ri++ {
		row := rows[ri]
		y := rect.Y + float32(ri)*lh - sy
		line := e.lines[row.line]
		if row.line == e.cursorLine && e.Focused() {
			cp := graphics.NewPaint()
			cp.SetColor(ed.CurrentLine)
			canvas.DrawRect(graphics.NewRect(rect.X+gutter, y, contentW-gutter, lh), cp)
		}
		seg := line[row.start:row.end]
		if row.start == 0 {
			e.paintFoldMarker(canvas, row.line, y, lh, gutter, ed)
		}
		if gutter > 0 && row.start == 0 {
			num := fmt.Sprintf("%d", row.line+1)
			np := graphics.NewPaint()
			if row.line == e.cursorLine {
				np.SetColor(ed.LineNumberActive)
			} else {
				np.SetColor(ed.GutterText)
			}
			nt := graphics.NewText(num, &graphics.TextDecoration{Font: f, OnBackgroundInk: np.Color()})
			nt.Draw(canvas, rect.X+gutter-8-nt.Width(), y+(lh-f.LineHeight())/2+f.Baseline())
		}
		e.paintWrappedRowDecorations(canvas, row, y, textX, f, lh, ed)
		e.paintRuns(canvas, seg, textX, y+(lh-f.LineHeight())/2+f.Baseline(), f, ed)
		if row.line == e.cursorLine && e.Focused() && e.cursorCol >= row.start && e.cursorCol <= row.end {
			x := textX + f.SimpleWidth(line[row.start:min(e.cursorCol, row.end)])
			cur := graphics.NewPaint()
			cur.SetColor(ed.Cursor)
			canvas.DrawRect(graphics.NewRect(x, y+2, 1.5, lh-4), cur)
		}
	}
	e.paintWrappedExtraCarets(canvas, rect, rows, sy, textX, lh, f, ed)
	canvas.Restore()
	e.paintFindBar(canvas, rect, f, lh, ed)
	e.paintPalette(canvas, rect, f, lh, ed)
	e.host.PaintBars(canvas)
}

func (e *CodeEditor) wrappedLineColAt(x, y float32) (int, int) {
	f, lh, gutter := e.metrics()
	if e.host == nil {
		return 0, 0
	}
	barW := float32(0)
	if e.host.VisibleV() {
		barW = e.host.BarSize
	}
	rows := e.wrapRows(e.wrappedContentW(e.LocalRect(), barW))
	_, sy := e.host.Offsets()
	ri := int((y + sy) / lh)
	if ri < 0 {
		ri = 0
	}
	if ri >= len(rows) {
		ri = len(rows) - 1
	}
	if ri < 0 {
		return 0, 0
	}
	row := rows[ri]
	line := e.lines[row.line]
	col := row.start
	if x > gutter+8 {
		target := x - gutter - 8
		for col < row.end {
			next := nextRuneCol(line, col)
			if f.SimpleWidth(line[row.start:next]) >= target {
				break
			}
			col = next
		}
	}
	return row.line, min(col, len(line))
}

// SetWordWrap toggles visual wrapping without changing logical lines.
func (e *CodeEditor) SetWordWrap(on bool) {
	e.WordWrap = on
	e.ensureCursorVisible()
	e.MarkForRedraw()
}

func (e *CodeEditor) ensureWrappedCursorVisible() bool {
	if !e.WordWrap || e.host == nil {
		return false
	}
	r := e.FrameRect()
	barW := float32(0)
	if e.host.VisibleV() {
		barW = e.host.BarSize
	}
	if e.hiddenLine(e.cursorLine) {
		for start, on := range e.folded {
			if !on {
				continue
			}
			if fr, ok := e.foldAt(start); ok && e.cursorLine > fr.start && e.cursorLine <= fr.end {
				e.folded[start] = false
			}
		}
	}
	rows := e.wrapRows(e.wrappedContentW(r, barW))
	rowIndex := 0
	for i, row := range rows {
		if row.line == e.cursorLine && e.cursorCol >= row.start && e.cursorCol <= row.end {
			rowIndex = i
			break
		}
	}
	_, lh, _ := e.metrics()
	top := float32(rowIndex) * lh
	bottom := top + lh
	_, sy := e.host.Offsets()
	if top < sy {
		sy = top
	}
	if bottom > sy+r.Height {
		sy = bottom - r.Height
	}
	if sy < 0 {
		sy = 0
	}
	e.host.SetOffsets(0, sy)
	return true
}

func (e *CodeEditor) paintWrappedRowDecorations(canvas *graphics.Canvas, row wrapRow, y, textX float32, f graphics.Font, lh float32, ed *EditorTheme) {
	line := e.lines[row.line]
	fill := func(a, b int, color graphics.Color) {
		a = max(a, row.start)
		b = min(b, row.end)
		if b <= a {
			return
		}
		x := textX + f.SimpleWidth(line[row.start:a])
		w := f.SimpleWidth(line[a:b])
		if w < 1 {
			w = 1
		}
		p := graphics.NewPaint()
		p.SetColor(color)
		canvas.DrawRect(graphics.NewRect(x, y, w, lh), p)
	}
	if word := e.CurrentWord(); len(word) > 1 {
		from := row.start
		for {
			at := strings.Index(line[from:row.end], word)
			if at < 0 {
				break
			}
			at += from
			fill(at, at+len(word), ed.CurrentWordBg)
			from = at + len(word)
		}
	}
	for k, r := range e.findRanges {
		if r.startLine != row.line {
			continue
		}
		color := ed.SearchMatchBg
		if k == e.findIndex {
			color = ed.SearchMatchCurrent
		}
		fill(r.startCol, r.endCol, color)
	}
	if a, b, ok := e.selectionOnLine(row.line, len(line)); ok {
		fill(a, b, ed.SelectionBg)
	}
	for _, c := range e.extraCursors {
		if !c.selActive || c.line != row.line {
			continue
		}
		a, b := c.anchorCol, c.col
		if a > b {
			a, b = b, a
		}
		fill(a, b, ed.SelectionBg)
	}
	if al, ac, bl, bc, ok := e.bracketPair(); ok {
		if row.line == al {
			fill(ac, ac+1, ed.BracketMatchBg)
		}
		if row.line == bl {
			fill(bc, bc+1, ed.BracketMatchBg)
		}
	}
}

func (e *CodeEditor) paintWrappedExtraCarets(canvas *graphics.Canvas, rect graphics.Rect, rows []wrapRow, sy, textX, lh float32, f graphics.Font, ed *EditorTheme) {
	for _, c := range e.extraCursors {
		for ri, row := range rows {
			if row.line != c.line || c.col < row.start || c.col > row.end {
				continue
			}
			x := textX + f.SimpleWidth(e.lines[c.line][row.start:min(c.col, row.end)])
			y := rect.Y + float32(ri)*lh - sy
			p := graphics.NewPaint()
			p.SetColor(ed.Cursor)
			canvas.DrawRect(graphics.NewRect(x, y+2, 1.5, lh-4), p)
			break
		}
	}
}
