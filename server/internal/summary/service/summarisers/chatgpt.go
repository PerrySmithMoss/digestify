package summarisers

import (
	"context"
	"fmt"
)

type ChatGPTSummariser struct {
	APIKey string
}

func NewChatGPTSummariser(apiKey string) *ChatGPTSummariser {
	return &ChatGPTSummariser{APIKey: apiKey}
}

func (c *ChatGPTSummariser) Generate(ctx context.Context, text string) (string, map[string]interface{}, map[string]interface{}, error) {
	// TODO: replace with actual OpenAI ChatGPT API call
	summaryText := fmt.Sprintf("Summary of: %s", text)
	keyPoints := map[string]interface{}{"example": "key point"}
	timestamps := map[string]interface{}{"00:00": "start"}
	return summaryText, keyPoints, timestamps, nil
}
