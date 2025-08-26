package summarisers

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/genai"
)

type GeminiSummariser struct {
	client *genai.Client
	model  string
}

func NewGeminiSummariser(ctx context.Context, apiKey string) (*GeminiSummariser, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiSummariser{
		client: client,
		model:  "gemini-2.5-flash",
	}, nil
}

type GeminiSummaryResponse struct {
	SummaryText string                   `json:"summary_text"`
	KeyPoints   []string                 `json:"key_points"`
	Timestamps  []map[string]interface{} `json:"timestamps"`
}

func (g *GeminiSummariser) Generate(ctx context.Context, transcript string) (*GenerateResult, error) {
	prompt := fmt.Sprintf(`
    Summarize the following transcript into JSON with this schema:
    {
        "summary_text": "string",
        "key_points": ["string", "string", "string"],
        "timestamps": [{"time": "00:00:15", "point": "Introduction"}]
    }
    Transcript:
    %s
    Respond ONLY with valid JSON.
    `, transcript)

	res, err := g.client.Models.GenerateContent(ctx, g.model, genai.Text(prompt), nil)
	if err != nil {
		return nil, err
	}

	raw := res.Text()
	var parsed GenerateResult
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		// fallback if JSON parsing fails
		return &GenerateResult{
			SummaryText: raw,
			KeyPoints:   []string{},
			Timestamps:  []map[string]interface{}{},
		}, fmt.Errorf("failed to parse Gemini JSON: %w", err)
	}

	return &parsed, nil
}
