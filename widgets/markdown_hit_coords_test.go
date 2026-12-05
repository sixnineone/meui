package widgets

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestMarkdownSourceClickUsesLocalCoordinates(t *testing.T) {
	w := meui.NewWindow()
	w.SetFrameRect(graphics.NewRect(0, 0, 800, 600))
	m := NewMarkdownEditor()
	m.SetFrameRect(graphics.NewRect(30, 120, 720, 400))
	m.SetText(strings.Repeat("line\n", 30))
	w.AddChild(m)
	w.ValidateLayout()
	m.SetFrameRect(graphics.NewRect(30, 120, 720, 400))
	m.ValidateLayout()

	dev := graphics.NewSoftDevice(720, 400)
	m.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 720, 400))

	src := m.Source()
	if src.lineH <= 0 {
		src.metrics()
	}
	localY := src.lineH*8 + 2
	rootX := m.FrameRect().X + src.FrameRect().X + 100
	rootY := m.FrameRect().Y + src.FrameRect().Y + localY
	hit := w.PanelAt(rootX, rootY)
	ce, ok := hit.(*CodeEditor)
	if !ok {
		t.Fatalf("hit = %T, want *CodeEditor", hit)
	}
	pt := ce.PointFromRoot(rootX, rootY)
	ce.OnMouseDown(pt.X, pt.Y, 0)
	if ce.cursorLine != 8 {
		t.Fatalf("cursor line = %d, want 8 (localY=%v, point=%v, frame=%v)", ce.cursorLine, localY, pt, src.FrameRect())
	}
}
