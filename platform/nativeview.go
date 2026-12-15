package platform

// NativeViewHost is the optional generic native-view service (PLUG-2):
// the backend instantiates a platform View by class name (e.g. an
// Android MapView when Play Services is linked into the app) and
// positions it over a widget rect. One native view at a time per
// process, mirroring the WebView/video-surface contract. Coordinates
// for SetRect are normalized fractions (0..1) of the window surface.
type NativeViewHost interface {
	// Open creates the native view of the given platform class
	// (fully-qualified class name, backend-specific semantics).
	Open(className string) error
	// SetRect positions the view. Zero size hides it.
	SetRect(x, y, w, h float32) error
	// Close destroys the view.
	Close() error
}

// NativeViewErrorHost is an optional extension: hosts whose Open is
// asynchronous (reflection instantiation posted to the UI thread)
// report failures here so widgets can fall back to placeholders.
type NativeViewErrorHost interface {
	Error() string
}

// CameraFacing selects a camera device.
type CameraFacing int

const (
	// CameraBack is the rear-facing camera (0).
	CameraBack CameraFacing = iota
	// CameraFront is the front-facing camera (1).
	CameraFront
)

// CameraHost is the optional camera-preview service (PLUG-2): the
// backend streams a live camera preview into a TextureView (or
// equivalent) positioned over a widget rect. One preview at a time
// per process. Coordinates for SetRect are normalized fractions.
type CameraHost interface {
	// Start opens the camera with the given facing and begins the
	// preview. The backend surfaces permission errors as errors.
	Start(facing CameraFacing) error
	// SetRect positions the preview surface. Zero size hides it
	// (preview continues; the surface is simply not shown).
	SetRect(x, y, w, h float32) error
	// Stop closes the camera and destroys the preview surface.
	Stop() error
}
