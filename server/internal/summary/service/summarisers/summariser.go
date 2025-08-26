package summarisers

import (
	"context"
)

type GenerateResult struct {
	SummaryText string                   `json:"summary_text"`
	KeyPoints   []string                 `json:"key_points"`
	Timestamps  []map[string]interface{} `json:"timestamps"`
}

type Summariser interface {
	Generate(ctx context.Context, text string) (*GenerateResult, error)
}
