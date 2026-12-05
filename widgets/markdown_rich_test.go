package widgets

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestMarkdownRichSpansTablesAndTasks(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("# Title\n\nA **bold** and *italic* line with `code` and [link](https://example.com).\n\n- [x] done\n- [ ] todo\n\n| Name | Value |\n|------|-------|\n| one  | 1     |\n| two  | 2     |\n\n```go\nfunc main() {}\n```\n")
	v.SetFrameRect(graphics.NewRect(0, 0, 700, 500))
	dev := graphics.NewSoftDevice(700, 500)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 700, 500))
	if len(v.lines) < 8 {
		t.Fatalf("layout produced %d lines", len(v.lines))
	}
	foundCode, foundLink, foundTask, foundTable := false, false, false, false
	for i := range v.lines {
		l := v.lines[i]
		if l.task >= 0 {
			foundTask = true
		}
		if l.table {
			foundTable = true
		}
		for _, s := range l.spans {
			if s.code {
				foundCode = true
			}
			if s.link != "" {
				foundLink = true
			}
		}
	}
	if !foundCode || !foundLink || !foundTask || !foundTable {
		t.Fatalf("rich layout missing: code=%v link=%v task=%v table=%v", foundCode, foundLink, foundTask, foundTable)
	}
	if len(v.linkRects) == 0 {
		t.Fatal("no link hit rects")
	}
}

func TestMarkdownPreviewSelectionCopies(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("first line\nsecond line\nthird line")
	v.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	v.SelectAll()
	got := v.SelectedText()
	if !strings.Contains(got, "first line") || !strings.Contains(got, "third line") {
		t.Fatalf("selected = %q", got)
	}
	if !v.HasSelection() {
		t.Fatal("selection flag false")
	}
	platform.GlobalClipboard.SetText("")
	v.OnKeyDown(platform.KeyC, platform.ModCtrl)
	if got := platform.GlobalClipboard.GetText(); !strings.Contains(got, "first line") {
		t.Fatalf("clipboard = %q", got)
	}
}
