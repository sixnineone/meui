package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestClickablePanelIsAnAccessibleButton(t *testing.T) {
	p := NewPanel()
	p.SetFrameRect(graphics.NewRect(0, 0, 200, 60))
	p.SetClickable(true)
	clicks := 0
	p.SetOnClick(func() { clicks++ })
	label := NewBaseWidget()
	label.SetAccessibilityLabel("Buy")
	label.SetFrameRect(graphics.NewRect(10, 10, 80, 30))
	p.AddChild(label)

	nodes := AccessibilityTree(p)
	var id string
	for _, n := range nodes {
		if n.Role == "button" && n.Label == "Buy" {
			id = n.ID
			if !n.Clickable {
				t.Fatalf("button not clickable: %#v", n)
			}
			if len(n.Actions) != 1 || n.Actions[0] != platform.AccessibilityActivate {
				t.Fatalf("actions = %#v", n.Actions)
			}
		}
	}
	if id == "" {
		t.Fatalf("no accessible Buy button in %#v", nodes)
	}
	if !PerformAccessibilityAction(p, id, platform.AccessibilityActivate) {
		t.Fatal("activation was not accepted")
	}
	if clicks != 1 {
		t.Fatalf("click count = %d, want 1", clicks)
	}
}
