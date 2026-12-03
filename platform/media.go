package platform

// Media picks visual media. It is intentionally a small surface: Android's
// photo picker and iOS's PHPicker are the right UI for "choose an image", and
// a camera preview/renderer belongs to the app or a separate media module.
type Media interface {
	// PickImage opens the system image picker and blocks until the user picks
	// or cancels. The returned ref is readable through ReadFile; backends that
	// can persist the grant do so.
	PickImage() (FileRef, error)
	// CaptureImage opens the system camera and blocks until the user takes a
	// photo or cancels. The returned ref is readable through ReadFile. The
	// backend chooses the output location; Android writes through its file
	// provider into the app cache so the caller can read/share it.
	CaptureImage() (FileRef, error)
}
