package media

import (
	"context"
	"time"
)

type MediaInspector interface {
	GetDuration(ctx context.Context, mediaURL string) (time.Duration, error)
}
