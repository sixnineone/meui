package qml

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/widgets"
)

func TestAccessibilityPropertiesApply(t *testing.T) {
	src := `Window {
		width: 400; height: 300
		Button {
			id: close
			text: "×"
			accessibilityLabel: "Close dialog"
			accessibilityRole: "button"
			accessibilityHint: "Closes without saving"
			accessibilityClickable: true
		}
	}`
	widget, err := Convert(src)
	if err != nil {
		t.Fatal(err)
	}
	btn, ok := findWidget[*widgets.Button](widget)
	if !ok {
		t.Fatal("no Button in the tree")
	}
	node := btn.AccessibilityNode()
	if node.Label != "Close dialog" || node.Role != "button" || node.Hint != "Closes without saving" || !node.Clickable {
		t.Fatalf("node = %#v", node)
	}
	nodes := meui.AccessibilityTree(widget)
	if len(nodes) != 1 || nodes[0].Label != "Close dialog" {
		t.Fatalf("tree = %#v", nodes)
	}
}
