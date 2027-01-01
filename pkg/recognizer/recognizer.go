// Package recognizer recognizes text from speech.
package recognizer

import "context"

// Recognizer recognizes text from speech.
type Recognizer interface {
	// Recognize takes PCMF32LE audio data and returns any recognized text. The speaker is the name of the player who is
	// talking, or empty if it is unknown. It helps to understand their callsign.
	Recognize(ctx context.Context, pcm []float32, speaker string, enableTranscriptionLogging bool) (string, error)
}
