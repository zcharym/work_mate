package storage

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"ollama-ocr/internal/logger"
)

// ImageStore manages image file storage
type ImageStore struct {
	baseDir string
}

// NewImageStore creates a new image store
func NewImageStore(baseDir string) (*ImageStore, error) {
	// Ensure directory exists
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create image store directory: %w", err)
	}

	logger.Printf("Image store initialized at: %s", baseDir)
	return &ImageStore{baseDir: baseDir}, nil
}

// SaveImage saves an image to disk and returns the file path
func (s *ImageStore) SaveImage(img image.Image) (string, error) {
	// Generate unique filename
	id := uuid.New().String()
	filename := fmt.Sprintf("%s.png", id)
	filePath := filepath.Join(s.baseDir, filename)

	// Create file
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create image file: %w", err)
	}
	defer file.Close()

	// Encode image as PNG
	if err := png.Encode(file, img); err != nil {
		os.Remove(filePath) // Clean up on error
		return "", fmt.Errorf("failed to encode image: %w", err)
	}

	logger.Printf("Saved image to: %s", filePath)
	return filePath, nil
}

// DeleteImage deletes an image file
func (s *ImageStore) DeleteImage(imagePath string) error {
	// Only delete files within the base directory for safety
	absPath, err := filepath.Abs(imagePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	absBase, err := filepath.Abs(s.baseDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute base path: %w", err)
	}

	relPath, err := filepath.Rel(absBase, absPath)
	if err != nil {
		return fmt.Errorf("image path is outside base directory: %w", err)
	}

	// Check for path traversal
	if relPath == ".." || len(relPath) >= 3 && relPath[:3] == "../" {
		return fmt.Errorf("invalid image path: %s", imagePath)
	}

	if err := os.Remove(imagePath); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to delete image: %w", err)
		}
		// File doesn't exist, that's okay
	}

	logger.Printf("Deleted image: %s", imagePath)
	return nil
}

// GetImagePath returns the full path for a given image filename
func (s *ImageStore) GetImagePath(filename string) string {
	return filepath.Join(s.baseDir, filename)
}
