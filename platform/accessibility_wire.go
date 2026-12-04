package platform

import (
	"fmt"
	"strings"
)

// EncodeAccessibilityNodes is the compact wire format consumed by the Android
// virtual-node provider. One node per line, tab-separated:
//
//	id label role x y w h clickable value hint disabled focused selected checked expanded actions
//
// Strings are flattened (tabs/newlines become spaces); action names are
// comma-separated. Missing trailing fields are treated as zero by the reader.
func EncodeAccessibilityNodes(nodes []AccessibilityNode) string {
	var b strings.Builder
	for _, n := range nodes {
		actions := make([]string, len(n.Actions))
		for i, a := range n.Actions {
			actions[i] = string(a)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%.0f\t%.0f\t%.0f\t%.0f\t%d\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\n",
			wireField(n.ID), wireField(n.Label), wireField(n.Role),
			n.Bounds.X, n.Bounds.Y, n.Bounds.Width, n.Bounds.Height,
			boolInt(n.Clickable), wireField(n.Value), wireField(n.Hint),
			boolInt(n.Disabled), boolInt(n.Focused), boolInt(n.Selected),
			n.Checked, n.Expanded, strings.Join(actions, ","))
	}
	return b.String()
}

func wireField(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "\r", " ")
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
