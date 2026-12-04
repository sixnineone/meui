package meui

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

type stubAccessibility struct {
	enabled bool
	nodes   []platform.AccessibilityNode
	action  func(string)
	rich    func(string, platform.AccessibilityAction)
}

func (a *stubAccessibility) Enabled() bool         { return a.enabled }
func (a *stubAccessibility) Announce(string) error { return nil }
func (a *stubAccessibility) SetNodes(n []platform.AccessibilityNode) error {
	a.nodes = n
	return nil
}
func (a *stubAccessibility) OnAction(fn func(string)) func() {
	a.action = fn
	return func() { a.action = nil }
}
func (a *stubAccessibility) OnAccessibilityAction(fn func(string, platform.AccessibilityAction)) func() {
	a.rich = fn
	return func() { a.rich = nil }
}

type actionWidget struct {
	BaseWidget
	acted bool
}

func (w *actionWidget) PerformAccessibilityAction(platform.AccessibilityAction) bool {
	w.acted = true
	return true
}

func TestAppPublishesAndDispatchesAccessibility(t *testing.T) {
	acc := &stubAccessibility{enabled: true}
	app := NewApp(&stubApp{a11y: acc}, AppOptions{})
	root := NewWindow()
	root.SetVisible(true)
	w := &actionWidget{}
	w.SetVisible(true)
	w.SetAccessibilityLabel("Run")
	w.SetAccessibilityRole("button")
	w.SetAccessibilityClickable(true)
	w.SetFrameRect(root.FrameRect())
	root.AddChild(w)
	if _, err := app.AddWindow(root, WindowOptions{Title: "a11y"}); err != nil {
		t.Fatal(err)
	}
	if len(acc.nodes) == 0 {
		t.Fatal("app did not publish the accessibility tree")
	}
	id := ""
	for _, n := range acc.nodes {
		if n.Label == "Run" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("Run node missing from %#v", acc.nodes)
	}
	if acc.action == nil {
		t.Fatal("app did not subscribe to activation")
	}
	acc.action(id)
	if !w.acted {
		t.Fatal("activation was not routed to the widget")
	}
}
