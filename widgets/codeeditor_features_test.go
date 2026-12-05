package widgets

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestEditorSelectionClipboardUndo(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("abc\ndef")
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeyRight, platform.ModShift)
	e.OnKeyDown(platform.KeyRight, platform.ModShift)
	if got := e.SelectedText(); got != "ab" {
		t.Fatalf("selected = %q", got)
	}
	if !e.Copy() {
		t.Fatal("copy failed")
	}
	if got := platform.GlobalClipboard.GetText(); got != "ab" {
		t.Fatalf("clipboard = %q", got)
	}
	if !e.Cut() || e.Text() != "c\ndef" {
		t.Fatalf("cut text = %q", e.Text())
	}
	if !e.Undo() || e.Text() != "abc\ndef" {
		t.Fatalf("undo text = %q", e.Text())
	}
	if !e.Redo() || e.Text() != "c\ndef" {
		t.Fatalf("redo text = %q", e.Text())
	}
}

func TestEditorTypingUndoAndAutoIndent(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("func main() {")
	e.SetCursor(0, len("func main() {"))
	e.OnKeyDown(platform.KeyReturn, 0)
	if got := e.GetLine(1); got != "    " {
		t.Fatalf("auto-indent line = %q", got)
	}
	e.OnKeyDown(platform.KeyReturn, 0)
	e.OnCharacter('x')
	if !strings.Contains(e.Text(), "    x") {
		t.Fatalf("typed text = %q", e.Text())
	}
	if !e.Undo() {
		t.Fatal("undo returned false")
	}
	if strings.Contains(e.Text(), "x") {
		t.Fatalf("undo left x: %q", e.Text())
	}
	if !e.Redo() || !strings.Contains(e.Text(), "x") {
		t.Fatalf("redo = %q", e.Text())
	}
}

func TestEditorTabIndentAndShiftTab(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("a\nb\nc")
	e.SetCursor(0, 1)
	e.OnKeyDown(platform.KeyDown, platform.ModShift)
	e.OnKeyDown(platform.KeyDown, platform.ModShift)
	e.OnKeyDown(platform.KeyTab, 0)
	if e.GetLine(0) != "    a" || e.GetLine(1) != "    b" {
		t.Fatalf("indent: %q / %q", e.GetLine(0), e.GetLine(1))
	}
	e.OnKeyDown(platform.KeyTab, platform.ModShift)
	if e.GetLine(0) != "a" || e.GetLine(1) != "b" {
		t.Fatalf("unindent: %q / %q", e.GetLine(0), e.GetLine(1))
	}
}

func TestEditorFindReplaceAndGoTo(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("alpha beta alpha\nsecond alpha")
	e.OpenFind(false)
	e.SetFindQuery("alpha")
	if got := e.FindMatchCount(); got != 3 {
		t.Fatalf("matches = %d", got)
	}
	if !e.FindNext() {
		t.Fatal("find next failed")
	}
	if got := e.SelectedText(); got != "alpha" {
		t.Fatalf("selected match = %q", got)
	}
	if n := e.ReplaceAll("alpha", "gamma"); n != 3 {
		t.Fatalf("replaced %d", n)
	}
	if strings.Contains(e.Text(), "alpha") || !strings.Contains(e.Text(), "gamma") {
		t.Fatalf("replace-all text = %q", e.Text())
	}
	if !e.GoToLine(2) {
		t.Fatal("goto failed")
	}
	if e.cursorLine != 1 {
		t.Fatalf("cursor line = %d", e.cursorLine)
	}
}

func TestEditorSelectionDragAndBracketMatch(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("func f(x int) {\n\treturn x\n}")
	e.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	f, lh, _ := e.metrics()
	e.OnMouseDown(e.FrameRect().X+60, lh*0, 0)
	if e.cursorLine != 0 {
		t.Fatalf("click line = %d", e.cursorLine)
	}
	e.OnMouseMove(e.FrameRect().X+60, lh*2+2)
	if !e.selActive || e.SelectedText() == "" {
		t.Fatal("drag made no selection")
	}
	_ = f
	e.SetCursor(0, 7)
	if _, _, _, _, ok := e.bracketPair(); !ok {
		t.Fatal("bracket pair not found for '('")
	}
}

func TestEditorCurrentWord(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("alpha beta alpha")
	e.SetCursor(0, 8)
	if got := e.CurrentWord(); got != "beta" {
		t.Fatalf("current word = %q", got)
	}
}

func TestEditorFindBarTypingAndGotoPrompt(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("one\nalpha two\nalpha three")
	e.OpenFind(false)
	e.OnCharacter('a')
	e.OnCharacter('l')
	e.OnCharacter('p')
	e.OnCharacter('h')
	e.OnCharacter('a')
	if e.FindMatchCount() != 2 {
		t.Fatalf("typed query matches = %d", e.FindMatchCount())
	}
	e.OnKeyDown(platform.KeyReturn, 0)
	if e.SelectedText() != "alpha" {
		t.Fatalf("next match = %q", e.SelectedText())
	}
	e.CloseFind()
	e.OpenGoto()
	e.OnCharacter('3')
	e.OnKeyDown(platform.KeyReturn, 0)
	if e.cursorLine != 2 {
		t.Fatalf("goto line = %d", e.cursorLine)
	}
}

func TestEditorSaveShortcut(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("saved")
	got := ""
	e.OnSave = func(text string) { got = text }
	if !e.OnKeyDown(platform.KeyS, platform.ModCtrl) || got != "saved" {
		t.Fatalf("save = %q (handled=%v)", got, got != "")
	}
}
