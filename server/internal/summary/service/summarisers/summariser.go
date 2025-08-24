package summarisers

import "context"

type Summariser interface {
	Generate(ctx context.Context, text string) (summaryText string, keyPoints map[string]interface{}, timestamps map[string]interface{}, err error)
}
