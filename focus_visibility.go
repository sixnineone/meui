package meui

import "sync/atomic"

// keyboardFocusVisible tracks the last input modality. Desktop conventions
// draw focus rings for keyboard navigation but not after a mouse click; the
// ring is still available to widgets through DrawFocusRing, which consults
// this flag. Applications and hosts that inject input can set it explicitly.
var keyboardFocusVisible atomic.Bool

// SetKeyboardFocusVisible records whether focus came from the keyboard.
func SetKeyboardFocusVisible(visible bool) { keyboardFocusVisible.Store(visible) }

// KeyboardFocusVisible reports whether focus rings should be drawn.
func KeyboardFocusVisible() bool { return keyboardFocusVisible.Load() }
