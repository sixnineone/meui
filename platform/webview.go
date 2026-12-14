package platform

// WebViewHost is the optional native-webview service (PLUG-2).
// Backends that can host a platform web view (Android WebView)
// implement it; the toolkit queries it optionally (type assertion),
// so desktop/headless builds simply have no web views. Coordinates
// for SetRect are normalized fractions (0..1) of the window surface,
// matching the video-surface contract (MediaPlayer.SetVideoRect).
//
// One web view at a time per process (mirrors the single native
// video surface). All calls are UI-thread safe to invoke; the
// backend marshals to its UI thread.
type WebViewHost interface {
	// Open loads url into a newly created native web view.
	Open(url string) error
	// SetRect positions the web view. Zero size hides it.
	SetRect(x, y, w, h float32) error
	// Eval evaluates JavaScript in the page (fire-and-forget).
	Eval(js string) error
	// Loaded reports whether the initial page finished loading.
	Loaded() bool
	// CanGoBack/GoBack navigate the web view history.
	CanGoBack() bool
	GoBack() error
	// Close destroys the web view.
	Close() error
}
