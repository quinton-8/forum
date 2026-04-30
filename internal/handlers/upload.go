package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const MaxUploadSize = 20 * 1024 * 1024 // 20MB

func (h *Handler) saveUpload(r *http.Request, fieldName, subDir string) (string, error) {
	file, header, err := r.FormFile(fieldName)
	if err != nil {
		if err == http.ErrMissingFile {
			return "", nil
		}
		return "", err
	}
	defer file.Close()

	if header.Size > MaxUploadSize {
		return "", fmt.Errorf("file size exceeds 20MB limit")
	}

	// Read first 512 bytes to detect content type
	buff := make([]byte, 512)
	_, err = file.Read(buff)
	if err != nil {
		return "", err
	}

	fileType := http.DetectContentType(buff)
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
	}

	if !allowedTypes[fileType] {
		return "", fmt.Errorf("invalid file type: %s. Only JPEG, PNG, and GIF are allowed", fileType)
	}

	// Seek back to start
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return "", err
	}

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		// Fallback for some browsers or types
		parts := strings.Split(fileType, "/")
		if len(parts) == 2 {
			ext = "." + parts[1]
		}
	}
	fileName := uuid.NewString() + ext
	relPath := filepath.Join("static", "uploads", subDir, fileName)
	fullPath := filepath.Join("ui", relPath)

	out, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		return "", err
	}

	// Return web-accessible path
	return "/" + relPath, nil
}
