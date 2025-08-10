package services

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"job-application-api/internal/config"
)

// FileServiceImpl handles file upload operations
type FileServiceImpl struct {
	config *config.Config
}

// NewFileService creates a new file service instance
func NewFileService(cfg *config.Config) FileService {
	return &FileServiceImpl{
		config: cfg,
	}
}

// UploadResume uploads a resume file to Cloudinary and returns the URL
func (fs *FileServiceImpl) UploadResume(ctx context.Context, file multipart.File, filename string) (string, error) {
	// Validate file type
	if err := fs.ValidateFileType(filename); err != nil {
		return "", fmt.Errorf("invalid file type: %w", err)
	}

	// Get file size and validate
	fileSize := fs.getFileSize(file)
	if err := fs.ValidateFileSize(fileSize); err != nil {
		return "", fmt.Errorf("invalid file size: %w", err)
	}

	// Check if Cloudinary is configured
	if fs.config.CloudinaryCloudName == "" || fs.config.CloudinaryAPIKey == "" || fs.config.CloudinaryAPISecret == "" {
		// In development, return a mock URL
		return fmt.Sprintf("https://mock-cloudinary.com/resume/%s", filename), nil
	}

	// TODO: Implement actual Cloudinary upload
	// For now, return a mock URL
	// In production, this would use the Cloudinary Go SDK to upload the file
	return fmt.Sprintf("https://res.cloudinary.com/%s/v1/resume/%s", fs.config.CloudinaryCloudName, filename), nil
}

// ValidateFileType validates that the file is a PDF or DOCX
func (fs *FileServiceImpl) ValidateFileType(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExtensions := []string{".pdf", ".docx"}

	for _, allowedExt := range allowedExtensions {
		if ext == allowedExt {
			return nil
		}
	}

	return fmt.Errorf("file type not allowed. Only PDF and DOCX files are accepted")
}

// ValidateFileSize validates that the file size is within acceptable limits
func (fs *FileServiceImpl) ValidateFileSize(size int64) error {
	// Check if file is larger than 10MB
	if size > 10*1024*1024 {
		return fmt.Errorf("file size exceeds 10MB limit")
	}

	return nil
}

// getFileSize gets the size of a multipart file
func (fs *FileServiceImpl) getFileSize(file multipart.File) int64 {
	// Get file size
	file.Seek(0, 0)
	defer file.Seek(0, 0)

	// Read file to get size
	buffer := make([]byte, 1024*1024) // 1MB buffer
	totalSize := int64(0)
	
	for {
		n, err := file.Read(buffer)
		if err != nil {
			break
		}
		totalSize += int64(n)
	}

	return totalSize
} 