package platform

// PaintStateSetter is an optional backend capability: the toolkit supplies a
// predicate that is true when a frame would change pixels, and a callback to
// run after a frame has been presented. Backends that do not implement it keep
// repainting on every loop iteration.
type PaintStateSetter interface {
	SetPaintState(needs func() bool, painted func())
}
