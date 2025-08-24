package transcribers

import (
	"context"
	"fmt"
)

type DeepgramTranscriber struct {
	APIKey string
}

func NewDeepgramTranscriber(apiKey string) *DeepgramTranscriber {
	return &DeepgramTranscriber{APIKey: apiKey}
}

// Transcribe calls Deepgram API to transcribe media
func (d *DeepgramTranscriber) Transcribe(ctx context.Context, mediaURL string) (string, error) {
	// TODO: replace with actual Deepgram API call
	transcript := fmt.Sprintf("Transcribed text of %s using Deepgram", mediaURL)
	return transcript, nil
}
