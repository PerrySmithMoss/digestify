package media

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

// DownloadYouTube downloads a YouTube video’s best audio to /tmp and returns its path.
//
// TODO: In future, this can be refactored to upload the file to S3 or Cloudinary instead of
// storing it locally (so you can transcribe via URL instead of file upload).

func DownloadYouTube(url string) (string, error) {
	ctx := context.Background()

	tmpPath := fmt.Sprintf("/tmp/yt-%d.webm", time.Now().UnixNano())

	log.Printf("Downloading YouTube video to %s", tmpPath)

	cmd := exec.CommandContext(ctx,
		"yt-dlp",
		"-f", "bestaudio/best",
		"-o", tmpPath, "--no-playlist",
		"--no-part",     // no partial fragments left behind
		"--no-continue", // don't reuse empty or partial file
		url)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w", err)
	}

	info, statErr := os.Stat(tmpPath)
	if statErr != nil {
		return "", fmt.Errorf("downloaded file missing: %w", statErr)
	}
	if info.Size() == 0 {
		return "", fmt.Errorf("yt-dlp produced empty file (%s)", tmpPath)
	}

	log.Printf("YouTube video downloaded successfully (%d bytes)", info.Size())
	return tmpPath, nil
}
