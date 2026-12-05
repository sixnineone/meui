package widgets

import (
	"strings"
	"testing"
)

func TestCodeEditorExpandsTabsForTheViewport(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("func main() {\n\tprintln(\"hi\")\n}")
	if strings.ContainsRune(e.Text(), '\t') {
		t.Fatal("tabs survived SetText")
	}
	if got := e.GetLine(1); got != "    println(\"hi\")" {
		t.Fatalf("line = %q", got)
	}
	e.SetCursor(1, 4)
	if e.CursorOffset() != len("func main() {\n")+4 {
		t.Fatalf("cursor offset = %d", e.CursorOffset())
	}
}

func TestCodeEditorReceivesPrintableKeystrokes(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("ab")
	e.SetFocused(true)
	e.SetCursor(0, 1)
	ti, ok := interface{}(e).(interface{ OnCharacter(rune) })
	if !ok {
		t.Fatal("CodeEditor does not implement OnCharacter")
	}
	ti.OnCharacter('X')
	if e.Text() != "aXb" {
		t.Fatalf("text = %q", e.Text())
	}
}
