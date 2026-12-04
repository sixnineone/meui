package meui

// Stateful is the opt-in contract for widget state that survives a scene
// rebuild. It is intentionally small: widgets choose what user-visible state
// matters, and QML hot reload serializes it by stable widget-tree path.
type Stateful interface {
	SaveState() any
	RestoreState(any) bool
}
