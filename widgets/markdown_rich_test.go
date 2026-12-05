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

func TestMarkdownFrontMatterFootnotesTOCAndOutline(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("---\ntitle: demo\n---\n# Intro\n\nText with note[^1].\n\n[TOC]\n\n## Section\n\n[^1]: The footnote body.\n")
	v.SetFrameRect(graphics.NewRect(0, 0, 600, 500))
	dev := graphics.NewSoftDevice(600, 500)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 600, 500))
	if strings.Contains(v.Text(), "title: demo") && strings.Contains(strings.Join(v.plainLines(), "\n"), "title: demo") {
		t.Fatal("front matter leaked into the layout")
	}
	lines := strings.Join(v.plainLines(), "\n")
	if !strings.Contains(lines, "The footnote body.") || !strings.Contains(lines, "Contents") {
		t.Fatalf("footnotes/TOC missing: %q", lines)
	}
	headings := v.Headings()
	if len(headings) < 2 || headings[0].Text != "Intro" {
		t.Fatalf("outline = %+v", headings)
	}
	if v.WordCount() == 0 {
		t.Fatal("word count is zero")
	}
}

func TestMarkdownImageLineRendersPlaceholderWhenMissing(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("![alt text](missing-image.png)\n")
	v.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	if len(v.lines) == 0 {
		t.Fatal("image line produced no layout")
	}
}

func TestMarkdownEditorFormattingToolbar(t *testing.T) {
	m := NewMarkdownEditor()
	m.SetText("word")
	m.Source().SelectAll()
	if !m.Bold() {
		t.Fatal("bold failed")
	}
	if m.Text() != "**word**" {
		t.Fatalf("bold text = %q", m.Text())
	}
	if m.Preview().Text() != "**word**" {
		t.Fatalf("preview not synced: %q", m.Preview().Text())
	}
	if m.WordCount() != 1 {
		t.Fatalf("word count = %d", m.WordCount())
	}
	m.Source().SetCursor(0, 0)
	if !m.Heading(2) || !strings.HasPrefix(m.Text(), "## ") {
		t.Fatalf("heading = %q", m.Text())
	}
}

func TestMarkdownPreviewFind(t *testing.T) {
	v := NewMarkdownView()
	v.SetText("one\ntwo\nthree two")
	v.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	dev := graphics.NewSoftDevice(500, 200)
	v.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 500, 200))
	v.OpenFind()
	v.OnCharacter('t')
	v.SetFindQuery("two")
	if got := v.PreviewFindMatchCount(); got != 2 {
		t.Fatalf("preview matches = %d", got)
	}
	if !v.FindNext() {
		t.Fatal("preview find next failed")
	}
	v.OnKeyDown(platform.KeyEscape, 0)
	if v.findActive {
		t.Fatal("preview find did not close")
	}
}

func TestMarkdownEditorScrollSyncAndTaskToggle(t *testing.T) {
	m := NewMarkdownEditor()
	m.SetText(strings.Repeat("paragraph line\n\n", 80) + "- [ ] task one\n")
	m.SetFrameRect(graphics.NewRect(0, 0, 720, 300))
	dev := graphics.NewSoftDevice(720, 300)
	m.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 720, 300))
	m.Source().SetScrollProgress(0.5)
	if _, y := m.Preview().host.Offsets(); y <= 0 {
		t.Fatalf("preview did not follow source scroll: %v", y)
	}
	m.Preview().SetScrollProgress(0.2)
	if m.Source().ScrollOffset() <= 0 {
		t.Fatalf("source did not follow preview scroll: %v", m.Source().ScrollOffset())
	}
	// Toggle the task from the preview.
	m.SetText("- [ ] task one\n")
	m.Preview().SetScrollProgress(0)
	m.Source().SetScrollProgress(0)
	m.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 720, 300))
	for _, l := range m.Preview().lines {
		if l.task > 0 {
			y := l.y + l.h/2
			m.Preview().OnMouseDown(20, y, 0)
			break
		}
	}
	if !strings.Contains(m.Text(), "[x] task one") {
		t.Fatalf("task did not update source: %q", m.Text())
	}
}

func TestMarkdownEditorOutlinePanel(t *testing.T) {
	m := NewMarkdownEditor()
	m.SetText("# One\n\nbody\n\n## Two\n\nbody\n")
	m.SetFrameRect(graphics.NewRect(0, 0, 720, 320))
	m.SetOutlineVisible(true)
	m.layout()
	if !m.OutlineVisible() || m.Outline() == nil {
		t.Fatal("outline not visible")
	}
	if len(m.Outline().Headings()) < 2 {
		t.Fatalf("outline headings = %+v", m.Outline().Headings())
	}
	if m.PanelAt(40, 60) != m.Outline() {
		t.Fatal("outline panel did not win hit testing")
	}
	m.Outline().OnMouseDown(40, 10, 0)
	if m.Source().cursorLine != 0 {
		t.Fatalf("outline selection cursor = %d", m.Source().cursorLine)
	}
}
