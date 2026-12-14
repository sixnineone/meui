package meui

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

// ordProbe is a minimal focusable widget for traversal tests.
type ordProbe struct {
	BaseWidget
	name  string
	tabIx int
}

func newOrdProbe(name string, tabIx int) *ordProbe {
	p := &ordProbe{name: name, tabIx: tabIx}
	// A legitimate widget (visible/enabled), like the existing probes:
	// a zero-value BaseWidget is invisible and never focusable.
	p.BaseWidget = *NewBaseWidget()
	p.SetTabIndex(tabIx)
	return p
}

func (p *ordProbe) Focusable() bool { return true }

// AccessibilityNode gives the probe semantics (label+role) so the
// walker announces it — the a11y focus-action test needs a real node.
func (p *ordProbe) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Label: p.name, Role: "button", Clickable: true}
}

func TestFocusOrderDeterministic(t *testing.T) {
	win := NewWindow()
	a := newOrdProbe("a", 2)
	b := newOrdProbe("b", 0)
	c := newOrdProbe("c", 1)
	d := newOrdProbe("d", 2) // ties with a: tree order decides
	box := NewPanel()
	box.AddChild(c)
	box.AddChild(d)
	win.AddChild(a)
	win.AddChild(b)
	win.AddChild(box)

	order := win.FocusOrder()
	if len(order) != 4 {
		t.Fatalf("focus order len=%d, want 4", len(order))
	}
	want := []string{"b", "c", "a", "d"}
	for i, w := range order {
		if got := w.(*ordProbe).name; got != want[i] {
			t.Fatalf("order[%d]=%s, want %s (full: %v)", i, got, want[i], order)
		}
	}
}

func TestFocusOrderSkipsHidden(t *testing.T) {
	win := NewWindow()
	a := newOrdProbe("a", 0)
	b := newOrdProbe("b", 1)
	b.SetVisible(false)
	win.AddChild(a)
	win.AddChild(b)
	order := win.FocusOrder()
	if len(order) != 1 || order[0] != Widget(a) {
		t.Fatalf("hidden widget in focus order: %v", order)
	}
}

func TestCycleFocusWrapsAndReverses(t *testing.T) {
	win := NewWindow()
	a := newOrdProbe("a", 0)
	b := newOrdProbe("b", 1)
	c := newOrdProbe("c", 2)
	win.AddChild(a)
	win.AddChild(b)
	win.AddChild(c)

	win.setFocus(a)
	win.cycleFocus(win, false)
	if win.focusedChild != Widget(b) {
		t.Fatalf("forward from a = %T, want b", win.focusedChild)
	}
	win.cycleFocus(win, false)
	win.cycleFocus(win, false) // wraps to a
	if win.focusedChild != Widget(a) {
		t.Fatalf("wrap forward = %T, want a", win.focusedChild)
	}
	win.cycleFocus(win, true) // backwards wraps to c
	if win.focusedChild != Widget(c) {
		t.Fatalf("wrap backward = %T, want c", win.focusedChild)
	}
	// Nothing focused: backwards enters at last.
	win.setFocus(nil)
	win.cycleFocus(win, true)
	if win.focusedChild != Widget(c) {
		t.Fatalf("backward from none = %T, want c", win.focusedChild)
	}
}

func TestAccessibilityFocusActionBlursPrevious(t *testing.T) {
	win := NewWindow()
	a := newOrdProbe("a", 0)
	b := newOrdProbe("b", 1)
	win.AddChild(a)
	win.AddChild(b)
	win.setFocus(a)

	nodes := AccessibilityTree(win)
	var bNodeID string
	for _, n := range nodes {
		if n.TabIndex == 1 {
			bNodeID = n.ID
		}
	}
	if bNodeID == "" {
		t.Fatal("no a11y node for b")
	}
	if !PerformAccessibilityAction(win, bNodeID, platform.AccessibilityFocus) {
		t.Fatal("focus action refused")
	}
	if win.focusedChild != Widget(b) {
		t.Fatalf("a11y focus landed on %T, want b", win.focusedChild)
	}
}

// Ensure ordProbe satisfies the interfaces collectFocusable needs.
var (
	_ TabIndexSetter = (*ordProbe)(nil)
)
