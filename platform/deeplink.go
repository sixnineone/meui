package platform

// DeepLinks delivers app links / custom-scheme URLs from the OS. The backend
// only transports the URI; routing it (which page opens) belongs to the app.
type DeepLinks interface {
	// Initial returns the URI that launched the app, if any. It is empty when
	// the app was opened normally.
	Initial() string
	// OnLink subscribes to subsequent links. The stop function is idempotent.
	OnLink(fn func(string)) (stop func())
}
