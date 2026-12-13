package platform

// MediaKind is the presentation kind of a media item.
type MediaKind int

const (
	MediaAudio MediaKind = iota
	MediaVideo
)

// MediaPlayer is a backend-owned streaming player. The toolkit does not decode
// media itself: the backend hands the URI to the platform player (Android
// MediaPlayer today), which owns buffering, decoding, audio routing and video
// surfaces.
//
// Open is asynchronous. While the item is preparing, Duration is zero and
// Playing is false; callers poll Prepared/Error. Play before Prepared requests
// autoplay.
type MediaPlayer interface {
	Open(uri string, kind MediaKind) error
	Play() error
	Pause() error
	Stop() error
	Seek(ms int64) error
	Position() int64
	Duration() int64
	Playing() bool
	Prepared() bool
	Completed() bool
	Error() string
	SetVolume(v float32) error
	// SetVideoRect positions the native video surface. Coordinates are
	// normalised to the window (0..1, origin top-left), so the backend does not
	// need the toolkit's scale factor.
	SetVideoRect(x, y, w, h float32) error
	Close() error
}

// MediaPlayerFactory is implemented by backends that can create a streaming
// media player. Media() remains the picker/camera service; a backend that also
// plays media returns a value implementing this interface.
type MediaPlayerFactory interface {
	NewMediaPlayer() (MediaPlayer, error)
}
