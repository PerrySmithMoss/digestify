package summarisers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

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
You are a concise and structured summarisation model.

Summarise the following transcript into **strict JSON** using exactly this schema:
{
    "summary_text": "string",
    "key_points": ["string", "string", "string"],
    "timestamps": [{"time": "00:00:15", "point": "Introduction"}]
}

Guidelines:
- Respond ONLY with valid JSON.
- Do NOT include markdown formatting or code fences.
- Do NOT include any commentary before or after the JSON.
- Keep it concise but accurate.

Transcript:
%s
`, transcript)

	// --- Generate ---
	res, err := g.client.Models.GenerateContent(ctx, g.model, genai.Text(prompt), nil)
	if err != nil {
		return nil, fmt.Errorf("gemini API call failed: %w", err)
	}

	raw := res.Text()

	// --- Sanitize common formatting noise ---
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	// --- Parse JSON output ---
	var parsed GenerateResult
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		// Log full text for debugging and return raw fallback
		return &GenerateResult{
			SummaryText: cleaned,
			KeyPoints:   []string{},
			Timestamps:  []map[string]interface{}{},
		}, fmt.Errorf("failed to parse Gemini JSON: %w\nRaw output:\n%s", err, cleaned)
	}

	return &parsed, nil
}
