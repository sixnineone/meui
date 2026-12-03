package platform

// Audio is raw PCM audio. The seam deliberately does not decode files or mix
// streams: an app that needs an MP3 decoder or a mixer puts one above this and
// hands the backend PCM. Samples are signed 16-bit little-endian, interleaved.
//
// Record callbacks run on the audio thread and must not block. They are the one
// documented exception to the UI-thread callback rule; copying the chunk into a
// queue owned by the app is the expected use.
type Audio interface {
	// PlayPCM starts playback and returns a stop function. Playback may end
	// naturally; stop is still safe and idempotent.
	PlayPCM(rate, channels int, data []byte) (stop func(), err error)
	// RecordPCM starts microphone capture. fn receives successive chunks until
	// stop is called. The backend must have microphone permission already; this
	// call never prompts.
	RecordPCM(rate, channels int, fn func([]byte)) (stop func(), err error)
}
