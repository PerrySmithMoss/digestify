package media

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// DownloadYouTube downloads the best audio to a job-specific temp folder and returns the path
//
// TODO: In future, this can be refactored to upload the file to S3 or Cloudinary instead of
// storing it locally (so you can transcribe via URL instead of file upload).
func DownloadYouTube(url string) (string, string, error) {
	jobTmpDir := filepath.Join(os.TempDir(), fmt.Sprintf("digestify-%d", time.Now().UnixNano()))
	if err := os.Mkdir(jobTmpDir, 0700); err != nil {
		return "", "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	tmpPath := filepath.Join(jobTmpDir, "video.webm")
	log.Printf("Downloading YouTube video to %s", tmpPath)

	cmd := exec.CommandContext(context.Background(),
		"yt-dlp",
		"-f", "bestaudio/best",
		"-o", tmpPath,
		"--no-playlist",
		"--no-part",
		"--no-continue",
		url,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		os.RemoveAll(jobTmpDir)
		log.Printf("yt-dlp output: %s", string(out))
		return "", "", fmt.Errorf("yt-dlp failed: %w", err)
	}

	info, err := os.Stat(tmpPath)
	if err != nil || info.Size() == 0 {
		os.RemoveAll(jobTmpDir)
		return "", "", fmt.Errorf("downloaded file missing or empty")
	}

	log.Printf("YouTube video downloaded successfully (%d bytes)", info.Size())
	return tmpPath, jobTmpDir, nil
}
