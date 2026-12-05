package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestLeanCodeEditorEditsLines(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("alpha\nbeta")
	if e.LineCount() != 2 || e.Text() != "alpha\nbeta" {
		t.Fatalf("text = %q, lines=%d", e.Text(), e.LineCount())
	}
	e.SetFocused(true)
	e.SetCursor(1, 4)
	e.OnKeyDown(platform.KeyReturn, 0)
	e.OnChar('X')
	if e.Text() != "alpha\nbeta\nX" {
		t.Fatalf("after enter+char = %q", e.Text())
	}
	e.OnKeyDown(platform.KeyBackspace, 0)
	e.OnKeyDown(platform.KeyBackspace, 0)
	if e.Text() != "alpha\nbeta" {
		t.Fatalf("after backspace = %q", e.Text())
	}
}

func TestLeanCodeEditorPaintsViewport(t *testing.T) {
	e := NewCodeEditor()
	e.SetText("func main() {\n\tprintln(\"hi\")\n}\n")
	e.SetFrameRect(graphics.NewRect(0, 0, 400, 200))
	dev := graphics.NewSoftDevice(400, 200)
	dev.Clear(0xFF000000)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 400, 200))
	if got := dev.Pixels(); got[0] == 0 {
		t.Fatal("editor painted nothing")
	}
}

func TestScrollbarUnchangedValueDoesNotDirtyWindow(t *testing.T) {
	w := meui.NewWindow()
	sb := NewScrollBar()
	sb.SetMin(0)
	sb.SetMax(100)
	sb.SetValue(25)
	w.AddChild(sb)
	w.MarkPainted()
	if w.NeedsPaint() {
		t.Fatal("window is dirty after MarkPainted")
	}
	sb.SetValue(25)
	if w.NeedsPaint() {
		t.Fatal("setting the same scrollbar value requested a repaint")
	}
}
