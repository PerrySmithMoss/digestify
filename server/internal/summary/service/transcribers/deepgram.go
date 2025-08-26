package transcribers

import (
	"context"
	"fmt"

	api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v1/rest"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"
	client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
)

type DeepgramTranscriber struct {
	Client *api.Client
	Model  string
}

func NewDeepgramTranscriber(apiKey string, model string) *DeepgramTranscriber {
	c := client.NewRESTWithDefaults()
	apiClient := api.New(c)
	return &DeepgramTranscriber{Client: apiClient, Model: model}
}

func (d *DeepgramTranscriber) Transcribe(ctx context.Context, mediaURL string) (string, error) {
	options := &interfaces.PreRecordedTranscriptionOptions{
		Punctuate: true,
		Language:  "en-GB",
		Model:     d.Model,
	}

	res, err := d.Client.FromURL(ctx, mediaURL, options)
	if err != nil {
		return "", fmt.Errorf("deepgram FromURL error: %w", err)
	}

	// Grab the primary transcript alternative
	if len(res.Results.Channels) > 0 &&
		len(res.Results.Channels[0].Alternatives) > 0 {
		return res.Results.Channels[0].Alternatives[0].Transcript, nil
	}
	return "", fmt.Errorf("no transcript found")
}
