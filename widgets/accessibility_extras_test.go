package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestRadioAndComboAccessibility(t *testing.T) {
	root := meui.NewWindow()
	radio := NewRadioButton().SetText("Express")
	radio.SetFrameRect(graphics.NewRect(0, 0, 120, 30))
	combo := NewComboBox()
	combo.SetOptions([]string{"One", "Two"})
	combo.SetSelectedIndex(0)
	combo.SetFrameRect(graphics.NewRect(0, 40, 120, 30))
	root.AddChild(radio)
	root.AddChild(combo)

	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	find := func(label, role string) string {
		for _, n := range nodes {
			if n.Label == label && n.Role == role {
				return n.ID
			}
		}
		t.Fatalf("no %s %q in %#v", role, label, nodes)
		return ""
	}
	radioID := find("Express", "radio")
	if !meui.PerformAccessibilityAction(root, radioID, platform.AccessibilityActivate) || !radio.Selected {
		t.Fatal("radio activation failed")
	}
	comboID := find("One", "combobox")
	if !meui.PerformAccessibilityAction(root, comboID, platform.AccessibilityActivate) || !combo.Expanded {
		t.Fatal("combobox expand failed")
	}
}
