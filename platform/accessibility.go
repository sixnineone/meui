package platform

import "github.com/sixnineone/meui/graphics"

// AccessibilityNode is one virtual widget in the accessibility tree. Bounds are
// in window-local logical units; the backend applies the display density.
type AccessibilityNode struct {
	ID        string
	Label     string
	Role      string // heading, button, tab, static
	Bounds    graphics.Rect
	Clickable bool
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
