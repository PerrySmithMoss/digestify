package media

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"
)

type MediaInspector interface {
	GetDuration(ctx context.Context, media string) (time.Duration, error)
}

// GenericInspector can handle local files and YouTube URLs (or other URLs)
type GenericInspector struct{}

func NewGenericInspector() *GenericInspector {
	return &GenericInspector{}
}

// GetDuration uses ffprobe (or yt-dlp + ffprobe) for URLs, or local files
func (i *GenericInspector) GetDuration(ctx context.Context, media string) (time.Duration, error) {
	if strings.HasPrefix(media, "http") {
		// Assume YouTube/video URL
		return i.getDurationFromURL(ctx, media)
	} else {
		// Assume local file
		return i.getDurationFromFile(ctx, media)
	}
}

func (i *GenericInspector) getDurationFromFile(ctx context.Context, path string) (time.Duration, error) {
	// Use ffprobe to get duration
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries",
		"format=duration", "-of", "default=noprint_wrappers=1:nokey=1", path).Output()
	if err != nil {
		return 0, err
	}
	sec, err := time.ParseDuration(strings.TrimSpace(string(out)) + "s")
	if err != nil {
		return 0, err
	}
	return sec, nil
}

func (i *GenericInspector) getDurationFromURL(ctx context.Context, url string) (time.Duration, error) {
	// Use yt-dlp to download metadata only
	out, err := exec.CommandContext(ctx, "yt-dlp", "-j", "--no-playlist", url).Output()
	if err != nil {
		return 0, err
	}
	// Parse JSON output to get duration in seconds
	type meta struct {
		Duration float64 `json:"duration"`
	}
	var m meta
	if err := json.Unmarshal(out, &m); err != nil {
		return 0, err
	}
	if m.Duration == 0 {
		return 0, errors.New("unable to determine duration from URL")
	}
	return time.Duration(m.Duration) * time.Second, nil
}
