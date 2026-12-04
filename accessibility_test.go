package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestAccessibilityTreeBoundsAndState(t *testing.T) {
	root := &BaseContainer{}
	root.BaseWidget = *NewBaseWidget()
	root.SetFrameRect(graphics.NewRect(10, 20, 400, 300))

	label := NewBaseWidget()
	label.SetAccessibilityRole("heading")
	label.SetAccessibilityLabel("Account settings")
	label.SetFrameRect(graphics.NewRect(5, 7, 120, 24))
	root.AddChild(label)

	button := NewBaseWidget()
	button.SetAccessibilityRole("button")
	button.SetAccessibilityLabel("Save")
	button.SetAccessibilityClickable(true)
	button.SetFrameRect(graphics.NewRect(5, 50, 80, 30))
	root.AddChild(button)

	hidden := NewBaseWidget()
	hidden.SetAccessibilityRole("button")
	hidden.SetAccessibilityLabel("Hidden")
	hidden.SetVisible(false)
	hidden.SetFrameRect(graphics.NewRect(0, 0, 10, 10))
	root.AddChild(hidden)

	disabled := NewBaseWidget()
	disabled.SetAccessibilityRole("button")
	disabled.SetAccessibilityLabel("Disabled")
	disabled.SetEnabled(false)
	disabled.SetFrameRect(graphics.NewRect(100, 50, 80, 30))
	root.AddChild(disabled)

	nodes := AccessibilityTree(root)
	if len(nodes) != 3 {
		t.Fatalf("nodes = %d, want 3 (%#v)", len(nodes), nodes)
	}
	if nodes[0].Label != "Account settings" || nodes[0].Role != "heading" {
		t.Fatalf("first node = %#v", nodes[0])
	}
	if nodes[0].Bounds.X != 15 || nodes[0].Bounds.Y != 27 {
		t.Fatalf("heading bounds = %#v, want absolute 15,27", nodes[0].Bounds)
	}
	if nodes[1].Label != "Save" || !nodes[1].Clickable {
		t.Fatalf("button node = %#v", nodes[1])
	}
	if len(nodes[1].Actions) != 1 || nodes[1].Actions[0] != platform.AccessibilityActivate {
		t.Fatalf("button actions = %#v", nodes[1].Actions)
	}
	if nodes[2].Label != "Disabled" || !nodes[2].Disabled {
		t.Fatalf("disabled node = %#v", nodes[2])
	}
	if nodes[0].ID == nodes[1].ID {
		t.Fatalf("ids collide: %q", nodes[0].ID)
	}
}

func TestAccessibilityTreeSkipsBareContainers(t *testing.T) {
	root := &BaseContainer{}
	root.BaseWidget = *NewBaseWidget()
	child := NewBaseWidget()
	child.SetAccessibilityLabel("Only child")
	child.SetFrameRect(graphics.NewRect(0, 0, 10, 10))
	root.AddChild(child)
	nodes := AccessibilityTree(root)
	if len(nodes) != 1 || nodes[0].Label != "Only child" {
		t.Fatalf("nodes = %#v", nodes)
	}
}
