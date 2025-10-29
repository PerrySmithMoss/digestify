package media

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func IsLocalFile(path string) bool {
	return strings.HasPrefix(path, os.TempDir())
}

func CleanupTempFile(path string) error {
	if !IsLocalFile(path) {
		return nil
	}

	// Retry a few times to handle transient file locks
	for range 3 {
		err := os.Remove(path)
		if err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("failed to remove temp file %q after retries", path)
}

func SaveTempFile(file multipart.File, header *multipart.FileHeader) (string, error) {
	tmpPath := filepath.Join(os.TempDir(), header.Filename)

	out, err := os.Create(tmpPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}
	return tmpPath, nil
}

func CleanupTempDir(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}

	// Retry removal a few times
	for range 3 {
		if err := os.RemoveAll(dir); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("failed to remove temp dir %q", dir)
}
