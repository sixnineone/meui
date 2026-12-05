package widgets

import (
	"strings"
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestLeanMarkdownPaintsAndScrolls(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("# Title\n\nA paragraph with **bold** text.\n\n- one\n- two\n\n```go\nfunc main() {}\n```\n")
	v.SetFrameRect(graphics.NewRect(0, 0, 480, 260))
	dev := graphics.NewSoftDevice(480, 260)
	dev.Clear(0xFF000000)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 480, 260))
	drawn := 0
	for _, p := range dev.Pixels() {
		if p != 0 {
			drawn++
		}
	}
	if drawn < 100 {
		t.Fatalf("markdown painted only %d pixels", drawn)
	}
	if !v.OnMouseWheel(10, 10, 0, -1) {
		t.Fatal("wheel not accepted")
	}
}

func TestLeanMarkdownEditorSyncs(t *testing.T) {
	ed := NewMarkdownEditor()
	ed.SetFrameRect(graphics.NewRect(0, 0, 600, 300))
	ed.SetText("# hello")
	if ed.Text() != "# hello" || ed.Preview().Text() != "# hello" {
		t.Fatalf("source=%q preview=%q", ed.Text(), ed.Preview().Text())
	}
	ed.Source().SetFocused(true)
	ed.Source().SetCursor(0, 7)
	ed.Source().OnChar('!')
	if ed.Text() != "# hello!" || ed.Preview().Text() != "# hello!" {
		t.Fatalf("sync source=%q preview=%q", ed.Text(), ed.Preview().Text())
	}
	ed.SetMode(MarkdownPreviewOnly)
	if ed.Source().Visible() {
		t.Fatal("source pane still visible in preview mode")
	}
}

func BenchmarkLeanCodeEditorPaint(b *testing.B) {
	e := NewCodeEditor()
	e.SetText("func main() {\n\tprintln(\"hello\")\n}\n")
	e.SetFrameRect(graphics.NewRect(0, 0, 700, 300))
	dev := graphics.NewSoftDevice(700, 300)
	canvas := graphics.NewCanvas(dev)
	rect := graphics.NewRect(0, 0, 700, 300)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Paint(canvas, rect)
	}
}

func TestLeanEditorsStayIdleWithoutInput(t *testing.T) {
	w := meui.NewWindow()
	e := NewCodeEditor()
	e.SetText("func main() {}\n")
	m := NewMarkdownView()
	m.SetText("# idle\n\nno timers\n")
	w.AddChild(e)
	w.AddChild(m)
	w.MarkPainted()
	if w.NeedsPaint() {
		t.Fatal("window is dirty immediately after MarkPainted")
	}
	time.Sleep(650 * time.Millisecond)
	if w.NeedsPaint() {
		t.Fatal("lean editors requested a frame while idle")
	}
}

func BenchmarkLeanCodeEditorTyping(b *testing.B) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.OnChar('x')
	}
}

func TestMarkdownEditorUsesDesktopWidth(t *testing.T) {
	ed := NewMarkdownEditor()
	ed.SetFrameRect(graphics.NewRect(0, 0, 1024, 700))
	ed.layout()
	narrow := ed.Source().FrameRect().Width + ed.Preview().FrameRect().Width
	ed.SetFrameRect(graphics.NewRect(0, 0, 1440, 900))
	ed.layout()
	wide := ed.Source().FrameRect().Width + ed.Preview().FrameRect().Width
	if narrow <= 0 || wide <= narrow {
		t.Fatalf("editor panes did not grow: 1024=%v 1440=%v", narrow, wide)
	}
}

func TestCodeEditorScrollsToTheLastLine(t *testing.T) {
	e := NewCodeEditor()
	lines := make([]string, 200)
	for i := range lines {
		lines[i] = "line"
	}
	e.SetText(strings.Join(lines, "\n"))
	e.SetFrameRect(graphics.NewRect(0, 0, 500, 160))
	dev := graphics.NewSoftDevice(500, 160)
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 160))
	if !e.host.VisibleV() {
		t.Fatal("long editor has no vertical scrollbar")
	}
	for i := 0; i < 300; i++ {
		e.OnMouseWheel(10, 10, 0, -1)
	}
	e.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 160))
	_, maxY := e.host.Offsets()
	total := float32(len(lines)) * e.lineH
	if maxY <= 0 || maxY < total-160-2 {
		t.Fatalf("editor did not reach bottom: offset=%v total=%v", maxY, total)
	}
}

func TestMarkdownScrollsToTheBottom(t *testing.T) {
	v := NewMarkdownView()
	body := strings.Repeat("paragraph line\n\n", 100)
	v.SetText("# start\n\n" + body)
	v.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	if !v.host.VisibleV() {
		t.Fatal("long markdown has no vertical scrollbar")
	}
	for i := 0; i < 500; i++ {
		v.OnMouseWheel(10, 10, 0, -1)
	}
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	_, y := v.host.Offsets()
	if y <= 0 {
		t.Fatalf("markdown did not scroll: offset=%v", y)
	}
}
