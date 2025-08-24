package transcribers

import "context"

// Transcriber defines the interface for any transcription service
type Transcriber interface {
	Transcribe(ctx context.Context, mediaURL string) (string, error)
}
