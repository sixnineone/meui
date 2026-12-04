package platform

import "github.com/sixnineone/meui/graphics"

// AccessibilityAction is an action a screen reader can ask a node to perform.
type AccessibilityAction string

const (
	AccessibilityActivate  AccessibilityAction = "activate"
	AccessibilityFocus     AccessibilityAction = "focus"
	AccessibilityIncrement AccessibilityAction = "increment"
	AccessibilityDecrement AccessibilityAction = "decrement"
	AccessibilityScroll    AccessibilityAction = "scroll"
)

// AccessibilityNode is one virtual widget in the accessibility tree. Bounds are
// in window-local logical units; the backend applies the display density.
//
// The zero value is a non-interactive static node. Backends should ignore nodes
// with neither a label nor a role.
type AccessibilityNode struct {
	ID        string
	Label     string
	Role      string // heading, button, textbox, tab, static, …
	Bounds    graphics.Rect
	Clickable bool

	// State. These are additive to the original node shape; old backends can
	// ignore them, new ones should expose them through the platform semantics
	// API.
	Value     string
	Hint      string
	Disabled  bool
	Focused   bool
	Focusable bool
	TabIndex  int
	Selected  bool
	Checked   int8 // -1 unchecked, 0 mixed/unknown, 1 checked
	Expanded  int8 // -1 collapsed, 0 unknown, 1 expanded

	// Actions the node supports. An empty list means activation only when
	// Clickable is true.
	Actions []AccessibilityAction
}

// Accessibility is the screen-reader bridge. Announce sends a live-region
// message; it is not a substitute for exposing a widget tree with roles and
// labels, which the GL toolkit still needs.
type Accessibility interface {
	// Enabled reports whether a screen reader or touch exploration is active.
	Enabled() bool
	// Announce speaks a short status message through the platform's screen
	// reader. It is a no-op when no accessibility service is active.
	Announce(message string) error
	// SetNodes replaces the virtual accessibility tree. Backends without a
	// virtual-node provider return ErrUnsupportedRef.
	SetNodes(nodes []AccessibilityNode) error
	// OnAction subscribes to activation of a node ID. The stop function is
	// idempotent.
	OnAction(fn func(id string)) (stop func())
}

// AccessibilityActionHandler is the optional richer bridge: backends that can
// report which action fired implement this in addition to Accessibility.
type AccessibilityActionHandler interface {
	OnAccessibilityAction(fn func(id string, action AccessibilityAction)) (stop func())
}
