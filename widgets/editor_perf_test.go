package widgets

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func largeGoSource(lines int) string {
	var b strings.Builder
	for i := 0; i < lines; i++ {
		switch i % 10 {
		case 0:
			b.WriteString("func section() {\n")
		case 9:
			b.WriteString("}\n")
		default:
			b.WriteString("\tvalue := 42 // line\n")
		}
	}
	return b.String()
}

func BenchmarkCodeEditorLargeFileOpen(b *testing.B) {
	src := largeGoSource(20000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e := NewCodeEditor()
		e.SetText(src)
	}
}

func BenchmarkCodeEditorLargeFilePaintAndFold(b *testing.B) {
	e := NewCodeEditor()
	e.SetText(largeGoSource(20000))
	e.SetFrameRect(graphics.NewRect(0, 0, 900, 600))
	dev := graphics.NewSoftDevice(900, 600)
	canvas := graphics.NewCanvas(dev)
	rect := graphics.NewRect(0, 0, 900, 600)
	e.Paint(canvas, rect)
	e.ToggleFold(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.foldDirty = true
		e.Paint(canvas, rect)
	}
}

func BenchmarkMarkdownLargeTyping(b *testing.B) {
	var src strings.Builder
	for i := 0; i < 400; i++ {
		src.WriteString("## Section\n\nParagraph with **bold** and `code`.\n\n- item\n- item\n\n")
	}
	base := src.String()
	v := NewMarkdownView()
	v.SetFrameRect(graphics.NewRect(0, 0, 900, 600))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.SetText(base + "x")
		v.dirty = true
	}
}

func BenchmarkMarkdownLargePaint(b *testing.B) {
	var src strings.Builder
	for i := 0; i < 400; i++ {
		src.WriteString("## Section\n\nParagraph with **bold** and `code`.\n\n- item\n- item\n\n")
	}
	v := NewMarkdownView()
	v.SetText(src.String())
	v.SetFrameRect(graphics.NewRect(0, 0, 900, 600))
	dev := graphics.NewSoftDevice(900, 600)
	canvas := graphics.NewCanvas(dev)
	rect := graphics.NewRect(0, 0, 900, 600)
	v.Paint(canvas, rect)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.dirty = true
		v.Paint(canvas, rect)
	}
}
