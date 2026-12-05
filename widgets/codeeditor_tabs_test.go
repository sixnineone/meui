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
