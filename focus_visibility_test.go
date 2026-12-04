package meui

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

func TestFocusVisibilityFollowsInputModality(t *testing.T) {
	SetKeyboardFocusVisible(false)
	w := NewWindow()
	w.handleKeyDown(platform.KeyTab, 0)
	if !KeyboardFocusVisible() {
		t.Fatal("keyboard focus did not mark focus visible")
	}
	w.handleMouseDown(0, 0, 0)
	if KeyboardFocusVisible() {
		t.Fatal("mouse press left focus visible")
	}
}
