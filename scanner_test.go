package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestScanManifests(t *testing.T) {
	files := []string{
		"deployment.yaml",
		"service.yml",
		"README.md",
		"config.json",
		"notes.txt",
	}

	expectedFiles := map[string]bool{
		"deployment.yaml": true,
		"service.yml":     true,
	}
	dir := t.TempDir()

	for _, file := range files {
		path := filepath.Join(dir, file)
		err := os.WriteFile(path, []byte("sample content"), 0644)
		if err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}

	}
	manifests, err := scanManifests(dir)
	expectedManifest := len(expectedFiles)
	actualManifest := len(manifests)

	if err != nil {
		t.Fatalf("unexpected scanning error: %v", err)
	}

	if actualManifest != expectedManifest {
		t.Errorf("Expected manifest=%d, got manifest=%d", expectedManifest, actualManifest)
	}

	for _, manifest := range manifests {
		file := filepath.Base(manifest)
		_, ok := expectedFiles[file]

		if !ok {
			t.Errorf("unexpected file: %v", manifest)
		}
	}
}

func TestScanEmptyDirectory(t *testing.T) {
	dir := t.TempDir()
	manifests, err := scanManifests(dir)

	if err != nil {
		t.Fatalf("unexpected scanning error: %v", err)
	}

	if len(manifests) != 0 {
		t.Errorf("Expected 0 manifest, got %d", len(manifests))
	}
}

func TestScanMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent")

	manifests, err := scanManifests(path)

	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected error, got nil error")
	}

	if len(manifests) != 0 {
		t.Errorf("expected directory not found error, got %v", err)
	}
}
