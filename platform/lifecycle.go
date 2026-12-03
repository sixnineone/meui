package platform

// LifecycleState is the application's coarse foreground/background state. It is
// deliberately smaller than the OS enums: a screen that needs to pause work only
// has to distinguish "interactive", "visible but not interactive", "in the
// background" and "terminating".
type LifecycleState int

const (
	LifecycleActive LifecycleState = iota
	LifecycleInactive
	LifecycleBackground
	LifecycleTerminating
)

func (s LifecycleState) String() string {
	switch s {
	case LifecycleActive:
		return "active"
	case LifecycleInactive:
		return "inactive"
	case LifecycleBackground:
		return "background"
	case LifecycleTerminating:
		return "terminating"
	default:
		return "unknown"
	}
}

// Lifecycle publishes application state changes. OnChange delivers the current
// state immediately and then every change; the returned stop function is
// idempotent. Callbacks run on the UI thread, like every other capability.
//
// The interface is optional because a backend may not have a meaningful
// lifecycle (a desktop window that never backgrounds). Callers must keep
// working when App.Lifecycle returns false.
type Lifecycle interface {
	State() LifecycleState
	OnChange(fn func(LifecycleState)) (stop func())
}
