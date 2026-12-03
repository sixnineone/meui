package platform

// Accessibility is the screen-reader bridge. Announce sends a live-region
// message; it is not a substitute for exposing a widget tree with roles and
// labels, which the GL toolkit still needs.
type Accessibility interface {
	// Enabled reports whether a screen reader or touch exploration is active.
	Enabled() bool
	// Announce speaks a short status message through the platform's screen
	// reader. It is a no-op when no accessibility service is active.
	Announce(message string) error
}
