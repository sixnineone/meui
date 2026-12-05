package widgets

import (
	"strings"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

type paletteCommand struct {
	title string
	run   func()
}

// OpenCommandPalette opens the quick-command overlay.
func (e *CodeEditor) OpenCommandPalette() {
	e.paletteActive = true
	e.paletteQuery = ""
	e.paletteIndex = 0
	e.paletteCommands = e.commands()
	e.MarkForRedraw()
}

// CloseCommandPalette closes the overlay.
func (e *CodeEditor) CloseCommandPalette() {
	e.paletteActive = false
	e.MarkForRedraw()
}

func (e *CodeEditor) commands() []paletteCommand {
	return []paletteCommand{
		{"Undo", func() { e.Undo() }},
		{"Redo", func() { e.Redo() }},
		{"Find", func() { e.OpenFind(false) }},
		{"Replace", func() { e.OpenFind(true) }},
		{"Go to Line", e.OpenGoto},
		{"Select All", e.SelectAll},
		{"Copy", func() { e.copyMultiple() }},
		{"Cut", func() { e.Cut() }},
		{"Paste", func() { e.Paste() }},
		{"Toggle Comment", e.ToggleComment},
		{"Duplicate Line", e.DuplicateLines},
		{"Delete Line", e.DeleteLines},
		{"Move Line Up", func() { e.MoveLines(true) }},
		{"Move Line Down", func() { e.MoveLines(false) }},
		{"Add Cursor Below", func() { e.AddCursorBelow() }},
		{"Add Next Occurrence", func() { e.AddNextOccurrence() }},
		{"Toggle Line Numbers", func() { e.ShowLineNumbers = !e.ShowLineNumbers; e.MarkForRedraw() }},
		{"Toggle Word Wrap", func() { e.SetWordWrap(!e.WordWrap) }},
		{"Toggle Fold", func() { e.ToggleFold(e.cursorLine) }},
	}
}

func (e *CodeEditor) paletteMatches() []paletteCommand {
	q := strings.ToLower(e.paletteQuery)
	if q == "" {
		return e.paletteCommands
	}
	var out []paletteCommand
	for _, c := range e.paletteCommands {
		if strings.Contains(strings.ToLower(c.title), q) {
			out = append(out, c)
		}
	}
	return out
}

func (e *CodeEditor) paletteKey(key platform.KeyCode, mod platform.Modifiers) bool {
	if !e.paletteActive {
		return false
	}
	matches := e.paletteMatches()
	switch key {
	case platform.KeyEscape:
		e.CloseCommandPalette()
		return true
	case platform.KeyDown:
		if len(matches) > 0 {
			e.paletteIndex = (e.paletteIndex + 1) % len(matches)
		}
		e.MarkForRedraw()
		return true
	case platform.KeyUp:
		if len(matches) > 0 {
			e.paletteIndex = (e.paletteIndex + len(matches) - 1) % len(matches)
		}
		e.MarkForRedraw()
		return true
	case platform.KeyReturn, platform.KeyNumPadEnter:
		if len(matches) > 0 {
			cmd := matches[min(e.paletteIndex, len(matches)-1)]
			e.CloseCommandPalette()
			cmd.run()
		}
		return true
	case platform.KeyBackspace:
		rs := []rune(e.paletteQuery)
		if len(rs) > 0 {
			e.paletteQuery = string(rs[:len(rs)-1])
			e.paletteIndex = 0
			e.MarkForRedraw()
		}
		return true
	}
	return false
}

func (e *CodeEditor) paletteChar(r rune) bool {
	if !e.paletteActive || r < 32 {
		return false
	}
	e.paletteQuery += string(r)
	e.paletteIndex = 0
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) paintPalette(canvas *graphics.Canvas, rect graphics.Rect, f graphics.Font, lh float32, ed *EditorTheme) {
	if !e.paletteActive {
		return
	}
	w := float32(420)
	if w > rect.Width-24 {
		w = rect.Width - 24
	}
	x := rect.X + (rect.Width-w)/2
	y := rect.Y + 12
	rowH := lh * 1.35
	matches := e.paletteMatches()
	h := rowH*float32(min(8, len(matches))) + rowH + 12
	bg := graphics.NewPaint()
	bg.SetColor(ed.GutterBackground)
	canvas.DrawRoundedRect(graphics.NewRect(x, y, w, h), 4, 4, bg)
	border := graphics.NewPaint()
	border.SetColor(ed.GutterBorder)
	border.SetStyle(1)
	canvas.DrawRoundedRect(graphics.NewRect(x, y, w, h), 4, 4, border)
	ink := graphics.NewPaint()
	ink.SetColor(ed.LineNumberActive)
	query := "> " + e.paletteQuery + " |"
	t := graphics.NewText(query, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
	t.Draw(canvas, x+10, y+6+f.Baseline())
	for i := 0; i < len(matches) && i < 8; i++ {
		p := graphics.NewPaint()
		if i == e.paletteIndex {
			p.SetColor(ed.SelectionBg)
			canvas.DrawRect(graphics.NewRect(x+6, y+rowH+float32(i)*rowH, w-12, rowH), p)
		}
		p.SetColor(ed.GutterText)
		if i == e.paletteIndex {
			p.SetColor(ed.LineNumberActive)
		}
		mt := graphics.NewText(matches[i].title, &graphics.TextDecoration{Font: f, OnBackgroundInk: p.Color()})
		mt.Draw(canvas, x+14, y+rowH+float32(i)*rowH+f.Baseline())
	}
}
