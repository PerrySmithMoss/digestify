package media

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

func IsLocalFile(path string) bool {
	return strings.HasPrefix(path, os.TempDir())
}

func CleanupTempFile(path string) {
	if IsLocalFile(path) {
		_ = os.Remove(path) // ignore error, nothing else we can do
	}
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
