package widgets

import (
	"github.com/sixnineone/meui/graphics"
)

type foldRange struct {
	start, end int
}

// refreshFolds finds brace-delimited multi-line regions.
// foldLineLimit keeps folding responsive on very large files. Above this
// threshold the gutter stays plain and the full-document brace scan is skipped;
// folding remains available for normal source files.
const foldLineLimit = 8000

func (e *CodeEditor) refreshFolds() {
	e.foldRanges = e.foldRanges[:0]
	if len(e.lines) == 0 || len(e.lines) > foldLineLimit {
		return
	}
	type open struct {
		line int
	}
	var stack []open
	for li, line := range e.lines {
		inString := byte(0)
		for ci := 0; ci < len(line); ci++ {
			c := line[ci]
			if inString != 0 {
				if c == '\\' {
					ci++
					continue
				}
				if c == inString {
					inString = 0
				}
				continue
			}
			if c == '"' || c == '\'' || c == '`' {
				inString = c
				continue
			}
			if c == '/' && ci+1 < len(line) && line[ci+1] == '/' {
				break
			}
			if c == '{' {
				stack = append(stack, open{line: li})
			} else if c == '}' && len(stack) > 0 {
				op := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if op.line < li {
					e.foldRanges = append(e.foldRanges, foldRange{start: op.line, end: li})
				}
			}
		}
	}
	if e.folded == nil {
		e.folded = map[int]bool{}
	}
}

func (e *CodeEditor) foldAt(line int) (foldRange, bool) {
	best := foldRange{}
	ok := false
	for _, r := range e.foldRanges {
		if r.start == line && (!ok || r.end > best.end) {
			best, ok = r, true
		}
	}
	return best, ok
}

// ToggleFold folds or unfolds the brace region starting on line.
func (e *CodeEditor) ToggleFold(line int) bool {
	if e.foldDirty {
		e.refreshFolds()
		e.foldDirty = false
	}
	if _, ok := e.foldAt(line); !ok {
		return false
	}
	if e.folded == nil {
		e.folded = map[int]bool{}
	}
	e.folded[line] = !e.folded[line]
	if e.folded[line] {
		if r, ok := e.foldAt(line); ok && e.cursorLine > r.start && e.cursorLine <= r.end {
			e.cursorLine, e.cursorCol = r.start, min(e.cursorCol, len(e.lines[r.start]))
			e.collapseSelection()
		}
	}
	e.ensureCursorVisible()
	e.MarkForRedraw()
	return true
}

// IsFolded reports whether a region start is folded.
func (e *CodeEditor) IsFolded(line int) bool { return e.folded[line] }

func (e *CodeEditor) hiddenLine(line int) bool {
	for start, on := range e.folded {
		if !on {
			continue
		}
		r, ok := e.foldAt(start)
		if ok && line > r.start && line <= r.end {
			return true
		}
	}
	return false
}

func (e *CodeEditor) visibleLines() []int {
	if len(e.folded) == 0 {
		out := make([]int, len(e.lines))
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, len(e.lines))
	for i := range e.lines {
		if !e.hiddenLine(i) {
			out = append(out, i)
		}
	}
	return out
}

func (e *CodeEditor) visibleRowOf(line int) int {
	vis := e.visibleLines()
	for i, l := range vis {
		if l == line {
			return i
		}
	}
	return 0
}

func (e *CodeEditor) paintFoldMarker(canvas *graphics.Canvas, line int, y, lh, gutter float32, ed *EditorTheme) {
	if gutter < 12 {
		return
	}
	r, ok := e.foldAt(line)
	if !ok {
		return
	}
	x := float32(5)
	cy := y + lh/2
	p := graphics.NewPaint()
	p.SetColor(ed.FoldMarker)
	if e.IsFolded(line) {
		p.SetColor(ed.FoldMarkerActive)
	}
	p.SetStyle(1)
	p.SetStrokeWidth(1.2)
	if e.IsFolded(line) {
		canvas.DrawLine(x, cy-3, x+5, cy, p)
		canvas.DrawLine(x+5, cy, x, cy+3, p)
	} else {
		canvas.DrawLine(x, cy-2, x+5, cy+2, p)
		canvas.DrawLine(x+5, cy+2, x, cy+2+4, p)
	}
	_ = r
}
