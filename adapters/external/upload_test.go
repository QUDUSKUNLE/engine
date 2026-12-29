package ex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diagnoxix/core/utils"
)

func TestMain(m *testing.M) {
	if err := utils.InitLogger(utils.LogConfig{Level: "error", OutputPath: "stdout"}); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestLocalFileServiceUploadFileRejectsEmptyData(t *testing.T) {
	service := NewLocalFileService()

	_, err := service.UploadFile(context.Background(), nil)
	if err == nil || err.Error() != "empty file data" {
		t.Fatalf("UploadFile() error = %v, want empty file data", err)
	}
}

func TestLocalFileServiceUploadFileRejectsOversizedData(t *testing.T) {
	originalMaxFileSize := maxFileSize
	maxFileSize = 8
	t.Cleanup(func() { maxFileSize = originalMaxFileSize })

	service := NewLocalFileService()
	_, err := service.UploadFile(context.Background(), []byte("123456789"))
	if err == nil || err.Error() != "file size exceeds maximum limit" {
		t.Fatalf("UploadFile() error = %v, want file size exceeds maximum limit", err)
	}
}

func TestLocalFileServiceSaveFile(t *testing.T) {
	service := NewLocalFileService()
	service.uploadDir = t.TempDir()

	if err := service.SaveFile(filepath.Join("reports", "result.PDF"), []byte("pdf data")); err != nil {
		t.Fatalf("SaveFile() error = %v", err)
	}

	saved, err := os.ReadFile(filepath.Join(service.uploadDir, "reports", "result.PDF"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got := string(saved); got != "pdf data" {
		t.Fatalf("saved content = %q, want %q", got, "pdf data")
	}
}

func TestLocalFileServiceSaveFileRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		data     []byte
	}{
		{name: "unsupported type", filePath: "image.txt", data: []byte("data")},
		{name: "oversized", filePath: "image.png", data: make([]byte, maxFileSize+1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewLocalFileService()
			service.uploadDir = t.TempDir()

			err := service.SaveFile(tt.filePath, tt.data)
			if err == nil || err.Error() != "invalid file type or size" {
				t.Fatalf("SaveFile() error = %v, want invalid file type or size", err)
			}
		})
	}
}

func TestLocalFileServiceDeleteFile(t *testing.T) {
	service := NewLocalFileService()
	service.uploadDir = t.TempDir()
	path := filepath.Join(service.uploadDir, "delete.png")
	if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := service.DeleteFile("delete.png"); err != nil {
		t.Fatalf("DeleteFile() error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("deleted file stat error = %v, want not exist", err)
	}
}

func TestLocalFileServiceDeleteMissingFile(t *testing.T) {
	service := NewLocalFileService()
	service.uploadDir = t.TempDir()

	err := service.DeleteFile("missing.png")
	if err == nil || err.Error() != "file not found" {
		t.Fatalf("DeleteFile() error = %v, want file not found", err)
	}
}

func TestLocalFileServiceExtractTextPlaceholders(t *testing.T) {
	service := NewLocalFileService()
	imagePath := filepath.Join(t.TempDir(), "scan.JPG")
	if err := os.WriteFile(imagePath, []byte("image"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := service.ExtractTextWithMonai(imagePath, "model")
	if err == nil || err.Error() != "MONAI integration not implemented" {
		t.Fatalf("ExtractTextWithMonai() error = %v", err)
	}

	result, err := service.ExtractTextFromImage(imagePath)
	if err == nil || err.Error() != "OCR integration not implemented" {
		t.Fatalf("ExtractTextFromImage() error = %v", err)
	}
	if result["status"] != "not_implemented" || result["path"] != imagePath {
		t.Fatalf("ExtractTextFromImage() result = %#v", result)
	}
}

func TestLocalFileServiceExtractTextRejectsInvalidPaths(t *testing.T) {
	service := NewLocalFileService()

	_, err := service.ExtractTextWithMonai(filepath.Join(t.TempDir(), "missing.png"), "model")
	if err == nil || err.Error() != "image file not found" {
		t.Fatalf("missing MONAI image error = %v", err)
	}

	textPath := filepath.Join(t.TempDir(), "document.txt")
	if err := os.WriteFile(textPath, []byte("text"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	_, err = service.ExtractTextFromImage(textPath)
	if err == nil || err.Error() != "invalid image file type" {
		t.Fatalf("invalid image type error = %v", err)
	}
}

func TestLocalFileServiceHelpers(t *testing.T) {
	service := NewLocalFileService()

	if service.isImageFile("scan.webp") != true {
		t.Fatal("isImageFile(scan.webp) = false, want true")
	}
	if service.isImageFile("scan.txt") {
		t.Fatal("isImageFile(scan.txt) = true, want false")
	}

	path := filepath.Join(t.TempDir(), "exists.png")
	if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if !service.fileExists(path) {
		t.Fatalf("fileExists(%q) = false, want true", path)
	}

	oversized := strings.Repeat("x", int(maxFileSize)+1)
	if service.isValidFile("image.png", []byte(oversized)) {
		t.Fatal("isValidFile() = true for oversized file")
	}
}
