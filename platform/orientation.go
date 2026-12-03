package platform

// OrientationService reports and publishes display orientation. Window resize
// already triggers layout, but an app also needs the semantic orientation for
// camera previews, media, and landscape-only screens.
type OrientationService interface {
	Current() Orientation
	// OnChange delivers the current orientation immediately and then every
	// change. The returned stop function is idempotent.
	OnChange(fn func(Orientation)) (stop func())
}
