package meui

import (
	"strconv"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// AccessibilityTree flattens the widget tree into platform accessibility
// nodes. It is deliberately backend-neutral: the Android/iOS/desktop bridges
// decide how to publish the nodes to the OS.
//
// Stable IDs are derived from the traversal path, not pointer values, so a
// screen-reader action can be routed back to the same node across frames.
// Bounds are absolute window-local logical coordinates.
func AccessibilityTree(root Widget) []platform.AccessibilityNode {
	nodes, _ := AccessibilityTreeWithIndex(root)
	return nodes
}

// AccessibilityTreeWithIndex also returns the widget that produced each node,
// so a backend action (activate, increment) can be routed back to it.
func AccessibilityTreeWithIndex(root Widget) ([]platform.AccessibilityNode, map[string]Widget) {
	nodes, targets := accessibilityTreeTargets(root)
	index := make(map[string]Widget, len(targets))
	for id, t := range targets {
		index[id] = t.widget
	}
	return nodes, index
}

type accessibilityTarget struct {
	widget  Widget
	perform func(platform.AccessibilityAction) bool
}

// AccessibilityVirtualChild is a semantic node backed by data rather than a
// widget (a tab, a list row, a menu item). The walker assigns a stable ID when
// Node.ID is empty.
type AccessibilityVirtualChild struct {
	Node    platform.AccessibilityNode
	Perform func(platform.AccessibilityAction) bool
}

// AccessibilityVirtualizer lets a widget publish virtual semantic children.
type AccessibilityVirtualizer interface {
	AccessibilityVirtualChildren() []AccessibilityVirtualChild
}

func accessibilityTreeTargets(root Widget) ([]platform.AccessibilityNode, map[string]accessibilityTarget) {
	if root == nil {
		return nil, nil
	}
	var out []platform.AccessibilityNode
	targets := make(map[string]accessibilityTarget)
	walkAccessibility(root, "0", &out, targets)
	return out, targets
}

// AccessibilityActionPerformer is the optional widget side of action dispatch.
// Backends that report actions route the node ID back to the widget that
// produced it; a widget that cannot perform the action returns false.
type AccessibilityActionPerformer interface {
	PerformAccessibilityAction(platform.AccessibilityAction) bool
}

// PerformAccessibilityAction finds the node's widget and asks it to perform
// action. It is the backend-neutral half of screen-reader input.
func PerformAccessibilityAction(root Widget, id string, action platform.AccessibilityAction) bool {
	_, targets := accessibilityTreeTargets(root)
	t, ok := targets[id]
	if !ok {
		return false
	}
	if t.perform != nil {
		return t.perform(action)
	}
	w := t.widget
	if w == nil {
		return false
	}
	if action == platform.AccessibilityFocus {
		// Screen-reader focus is generic: any focusable widget can be handed
		// window focus without a widget-specific implementation.
		if f, ok := w.(interface{ Focusable() bool }); ok && f.Focusable() {
			if ww, ok := w.(interface{ Window() *Window }); ok {
				if win := ww.Window(); win != nil {
					win.SetFocusedChild(w)
				}
			}
			if s, ok := w.(interface{ SetFocused(bool) *BaseWidget }); ok {
				s.SetFocused(true)
			}
			return true
		}
	}
	p, ok := w.(AccessibilityActionPerformer)
	return ok && p.PerformAccessibilityAction(action)
}

func walkAccessibility(w Widget, path string, out *[]platform.AccessibilityNode, targets map[string]accessibilityTarget) {
	if w == nil {
		return
	}
	if v, ok := w.(interface{ Visible() bool }); ok && !v.Visible() {
		return
	}

	node := platform.AccessibilityNode{}
	if p, ok := w.(interface {
		AccessibilityNode() platform.AccessibilityNode
	}); ok {
		node = p.AccessibilityNode()
	}
	if node.ID == "" {
		node.ID = "node-" + path
	}
	if node.Label == "" && node.Role == "" && node.Value == "" {
		// A pure layout container with no semantic content is not announced;
		// its children are still traversed below.
		node.ID = ""
	} else {
		pt := graphics.NewPoint(0, 0)
		if p, ok := w.(interface {
			PointToRoot(x, y float32) graphics.Point
		}); ok {
			pt = p.PointToRoot(0, 0)
		} else {
			fr := w.FrameRect()
			pt = graphics.NewPoint(fr.X, fr.Y)
		}
		fr := w.FrameRect()
		node.Bounds = graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height)
		if a, ok := w.(interface{ Enabled() bool }); ok && !a.Enabled() {
			node.Disabled = true
		}
		if f, ok := w.(interface{ Focused() bool }); ok {
			node.Focused = f.Focused()
		}
		if f, ok := w.(interface{ Focusable() bool }); ok {
			node.Focusable = f.Focusable()
		}
		if t, ok := w.(interface{ TabIndex() int }); ok {
			node.TabIndex = t.TabIndex()
		}
		if node.Clickable && len(node.Actions) == 0 {
			node.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
		}
		*out = append(*out, node)
		targets[node.ID] = accessibilityTarget{widget: w}
		if v, ok := w.(AccessibilityVirtualizer); ok {
			for i, child := range v.AccessibilityVirtualChildren() {
				vn := child.Node
				if vn.ID == "" {
					vn.ID = node.ID + "-v" + strconv.Itoa(i)
				}
				if vn.Bounds.Width == 0 && vn.Bounds.Height == 0 {
					vn.Bounds = node.Bounds
				}
				if vn.Clickable && len(vn.Actions) == 0 {
					vn.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
				}
				*out = append(*out, vn)
				targets[vn.ID] = accessibilityTarget{widget: w, perform: child.Perform}
			}
		}
	}

	children := []Widget(nil)
	if c, ok := w.(interface{ Children() []Widget }); ok {
		children = c.Children()
	}
	for i, child := range children {
		walkAccessibility(child, path+"."+strconv.Itoa(i), out, targets)
	}
}
