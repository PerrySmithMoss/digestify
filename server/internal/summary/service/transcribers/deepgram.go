package transcribers

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v1/rest"
	interfacesv1 "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v1/rest/interfaces"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"
	client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
)

// DeepgramTranscriber handles transcription of media via Deepgram (local file or URL)
type DeepgramTranscriber struct {
	Client *api.Client
	Model  string
}

func NewDeepgramTranscriber(apiKey string, model string) *DeepgramTranscriber {
	client.Init(client.InitLib{
		LogLevel: client.LogLevelStandard,
	})

	opts := &interfaces.ClientOptions{
		Host: "https://api.deepgram.com",
	}

	c := client.NewREST(apiKey, opts)
	apiClient := api.New(c)

	return &DeepgramTranscriber{
		Client: apiClient,
		Model:  model,
	}
}

// Transcribe takes either a local file path (in /tmp) or a remote URL.
// It chooses FromFile for local files, FromURL for remote URLs.
//
// TODO: Future improvement: if you upload files to S3/Cloudinary, you'd pass the S3/Cloudinary URL
// and always call FromURL here.
func (d *DeepgramTranscriber) Transcribe(ctx context.Context, mediaPath string) (string, error) {
	log.Printf("Transcribe media: %s", mediaPath)

	opts := &interfaces.PreRecordedTranscriptionOptions{
		Model:       d.Model,
		Punctuate:   true,
		Language:    "en-GB",
		SmartFormat: true,
		Paragraphs:  true,
		Utterances:  true,
	}

	var resp *interfacesv1.PreRecordedResponse
	var err error

	if strings.HasPrefix(mediaPath, "http://") || strings.HasPrefix(mediaPath, "https://") {
		// remote URL
		resp, err = d.Client.FromURL(ctx, mediaPath, opts)
	} else {
		// local file
		file, err := os.Open(mediaPath)
		if err != nil {
			return "", fmt.Errorf("failed to open media file %q: %w", mediaPath, err)
		}
		defer file.Close()

		resp, err = d.Client.FromFile(ctx, mediaPath, opts)
		if err != nil {
			return "", fmt.Errorf("deepgram FromFile error: %w", err)
		}
	}

	if err != nil {
		return "", fmt.Errorf("deepgram transcription error: %w", err)
	}

	if resp == nil {
		return "", fmt.Errorf("deepgram FromFile returned nil response for media %q", mediaPath)
	}

	if len(resp.Results.Channels) == 0 ||
		len(resp.Results.Channels[0].Alternatives) == 0 {
		return "", fmt.Errorf("no transcript found in Deepgram response for %q", mediaPath)
	}

	transcript := resp.Results.Channels[0].Alternatives[0].Transcript
	log.Printf("Transcription done, %d characters", len(transcript))

	return transcript, nil
}
