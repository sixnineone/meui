package widgets

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestEditorAutoPairsAndWrapsSelection(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("")
	e.OnCharacter('(')
	if e.Text() != "()" || e.cursorCol != 1 {
		t.Fatalf("auto pair = %q col=%d", e.Text(), e.cursorCol)
	}
	e.OnKeyDown(platform.KeyBackspace, 0)
	if e.Text() != "" {
		t.Fatalf("backspace pair = %q", e.Text())
	}
	e.SetText("word")
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeyRight, platform.ModShift)
	e.OnKeyDown(platform.KeyRight, platform.ModShift)
	e.OnCharacter('[')
	if e.Text() != "[wo]rd" {
		t.Fatalf("wrap selection = %q", e.Text())
	}
}

func TestEditorCommentAndLineOperations(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("alpha\nbeta\ngamma")
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeySlash, platform.ModCtrl)
	if !strings.HasPrefix(e.GetLine(0), "// alpha") {
		t.Fatalf("comment = %q", e.GetLine(0))
	}
	e.ToggleComment()
	if e.GetLine(0) != "alpha" {
		t.Fatalf("uncomment = %q", e.GetLine(0))
	}
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeyD, platform.ModCtrl|platform.ModShift)
	if e.Text() != "alpha\nalpha\nbeta\ngamma" {
		t.Fatalf("duplicate = %q", e.Text())
	}
	e.SetCursor(1, 0)
	e.MoveLines(true)
	if e.GetLine(0) != "alpha" || e.GetLine(1) != "alpha" {
		t.Fatalf("move = %q", e.Text())
	}
	e.DeleteLines()
	if strings.Count(e.Text(), "alpha") != 1 {
		t.Fatalf("delete line = %q", e.Text())
	}
}

func TestEditorFindOptions(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("cat Cat catalog concatenate")
	e.OpenFind(false)
	e.SetFindQuery("cat")
	if got := e.FindMatchCount(); got != 4 {
		t.Fatalf("case-insensitive matches = %d", got)
	}
	e.toggleFindOption("word")
	if got := e.FindMatchCount(); got != 2 {
		t.Fatalf("whole-word matches = %d", got)
	}
	e.toggleFindOption("regex")
	e.SetFindQuery(`cat\w+`)
	if got := e.FindMatchCount(); got != 2 {
		t.Fatalf("regex matches = %d", got)
	}
	if n := e.ReplaceAll(`cat\w+`, " feline"); n != 2 {
		t.Fatalf("regex replace = %d (%q)", n, e.Text())
	}
}

func TestEditorMultiCursorOccurrences(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("alpha beta alpha")
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeyD, platform.ModCtrl)
	e.OnKeyDown(platform.KeyD, platform.ModCtrl)
	if len(e.extraCursors) != 1 || !e.extraCursors[0].selActive {
		t.Fatalf("extra cursors = %+v", e.extraCursors)
	}
	e.OnCharacter('X')
	if e.Text() != "X beta X" {
		t.Fatalf("multi replace = %q", e.Text())
	}
}

func TestEditorMultiCursorBelow(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("one\ntwo")
	e.SetCursor(0, len("one"))
	e.OnKeyDown(platform.KeyDown, platform.ModCtrl|platform.ModAlt)
	if len(e.extraCursors) != 1 || e.extraCursors[0].line != 1 {
		t.Fatalf("cursor below = %+v", e.extraCursors)
	}
	e.OnCharacter('!')
	if e.Text() != "one!\ntwo!" {
		t.Fatalf("multi insert = %q", e.Text())
	}
}

func TestEditorCommandPaletteRunsUndo(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("base")
	e.SetCursor(0, 4)
	e.OnCharacter('X')
	if e.Text() != "baseX" {
		t.Fatalf("setup = %q", e.Text())
	}
	e.OpenCommandPalette()
	for _, r := range "undo" {
		e.OnCharacter(r)
	}
	e.OnKeyDown(platform.KeyReturn, 0)
	if e.paletteActive {
		t.Fatal("palette stayed open")
	}
	if e.Text() != "base" {
		t.Fatalf("palette undo = %q", e.Text())
	}
}

func TestEditorMinimapPaintsAndScrolls(t *testing.T) {
	e := NewCodeEditor()
	e.ShowMinimap = true
	var b strings.Builder
	for i := 0; i < 300; i++ {
		b.WriteString("line of code\n")
	}
	e.SetText(b.String())
	e.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	if e.OnMouseDown(470, 150, 0) != true {
		t.Fatal("minimap press not consumed")
	}
	if e.ScrollOffset() <= 0 {
		t.Fatalf("minimap did not scroll: %v", e.ScrollOffset())
	}
}

func TestEditorWordWrapPaintsAndMapsClicks(t *testing.T) {
	e := NewCodeEditor()
	e.WordWrap = true
	e.SetText(strings.Repeat("word ", 120))
	e.SetFrameRect(graphics.NewRect(0, 0, 320, 140))
	dev := graphics.NewSoftDevice(320, 140)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 320, 140))
	rows := e.wrapRows(200)
	if len(rows) < 2 {
		t.Fatalf("word wrap produced %d rows", len(rows))
	}
	line, col := e.lineColAt(100, 80)
	if line != 0 || col <= 0 {
		t.Fatalf("wrapped hit test = line %d col %d", line, col)
	}
	e.SetCursor(0, len(e.lines[0]))
	e.ensureCursorVisible()
	if e.ScrollOffset() <= 0 {
		t.Fatalf("wrapped cursor did not scroll: %v", e.ScrollOffset())
	}
}

func TestEditorFoldsBraceRegions(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("func main() {\n\tprintln(1)\n\tprintln(2)\n}\nprintln(3)")
	e.SetFrameRect(graphics.NewRect(0, 0, 400, 160))
	dev := graphics.NewSoftDevice(400, 160)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 400, 160))
	if !e.ToggleFold(0) {
		t.Fatal("fold region not found")
	}
	vis := e.visibleLines()
	if len(vis) >= 5 {
		t.Fatalf("fold did not hide lines: %v", vis)
	}
	if !e.IsFolded(0) {
		t.Fatal("fold state false")
	}
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 400, 160))
	if !e.ToggleFold(0) || e.IsFolded(0) {
		t.Fatal("unfold failed")
	}
}

func TestEditorUnicodeFindAndReplace(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("École école")
	e.OpenFind(false)
	e.SetFindQuery("école")
	if got := e.FindMatchCount(); got != 2 {
		t.Fatalf("unicode matches = %d", got)
	}
	if n := e.ReplaceAll("école", "school"); n != 2 {
		t.Fatalf("unicode replace = %d (%q)", n, e.Text())
	}
	if e.Text() != "school school" {
		t.Fatalf("unicode text = %q", e.Text())
	}
}

func TestEditorWrapSelectionFindAndFoldTogether(t *testing.T) {
	e := NewCodeEditor()
	e.WordWrap = true
	e.SetText("func main() {\n\talpha := \"a very long line that must wrap several times across the viewport\"\n\tprintln(alpha)\n}\n")
	e.SetFrameRect(graphics.NewRect(0, 0, 300, 180))
	e.SetCursor(1, 4)
	e.OnKeyDown(platform.KeyEnd, platform.ModShift)
	e.OpenFind(false)
	e.SetFindQuery("alpha")
	dev := graphics.NewSoftDevice(300, 180)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 300, 180))
	before := len(e.visibleLines())
	if !e.ToggleFold(0) {
		t.Fatal("fold unavailable with word wrap")
	}
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 300, 180))
	after := len(e.visibleLines())
	if after >= before {
		t.Fatalf("fold did not reduce wrapped rows: %d -> %d", before, after)
	}
}
