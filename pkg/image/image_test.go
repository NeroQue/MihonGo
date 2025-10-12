package image

import (
	"archive/zip"
	"bytes"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestGetFirstArchiveImage(t *testing.T) {
	tempDir, err := ioutil.TempDir("", "test-archive")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a subdirectory to ensure recursive search
	subDir := filepath.Join(tempDir, "sub")
	os.Mkdir(subDir, 0755)

	// Create dummy image files and a non-image file
	expectedImageContent := []byte("this is image a")
	files := map[string][]byte{
		"b.jpg":                []byte("this is image b"),
		filepath.Join("sub", "a.jpg"): expectedImageContent, // Expected image is in a subdirectory
		"c.jpg":                []byte("this is image c"),
		"d.txt":                []byte("this is not an image"),
	}

	for name, content := range files {
		// Ensure the directory exists before writing the file
		dir := filepath.Dir(filepath.Join(tempDir, name))
		os.MkdirAll(dir, 0755)
		err := ioutil.WriteFile(filepath.Join(tempDir, name), content, 0644)
		if err != nil {
			t.Fatalf("Failed to write dummy file: %v", err)
		}
	}

	// Create a zip archive
	zipFile, err := os.Create(filepath.Join(tempDir, "test.zip"))
	if err != nil {
		t.Fatalf("Failed to create zip file: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	for name := range files {
		w, err := zipWriter.Create(name)
		if err != nil {
			t.Fatalf("Failed to create zip entry: %v", err)
		}
		_, err = w.Write(files[name])
		if err != nil {
			t.Fatalf("Failed to write to zip entry: %v", err)
		}
	}
	zipWriter.Close()

	// Test getFirstArchiveImage
	imageBytes, err := getFirstArchiveImage(zipFile.Name())
	if err != nil {
		t.Fatalf("getFirstArchiveImage failed: %v", err)
	}

	if !bytes.Equal(imageBytes, expectedImageContent) {
		t.Errorf("Expected image content for 'a.jpg', but got different content")
	}
}