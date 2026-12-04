package platform

import (
	"strings"
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestEncodeAccessibilityNodes(t *testing.T) {
	nodes := []AccessibilityNode{{
		ID: "id", Label: "Label\tX", Role: "button", Bounds: graphics.NewRect(1, 2, 3, 4),
		Clickable: true, Value: "v", Hint: "h", Disabled: true, Focused: true,
		Selected: true, Checked: 1, Expanded: -1,
		Actions: []AccessibilityAction{AccessibilityActivate, AccessibilityFocus},
	}}
	line := strings.TrimSuffix(EncodeAccessibilityNodes(nodes), "\n")
	fields := strings.Split(line, "\t")
	if len(fields) != 16 {
		t.Fatalf("fields = %d: %q", len(fields), line)
	}
	if fields[0] != "id" || fields[1] != "Label X" || fields[7] != "1" || fields[8] != "v" {
		t.Fatalf("fields = %#v", fields)
	}
	if fields[15] != "activate,focus" {
		t.Fatalf("actions = %q", fields[15])
	}
}
