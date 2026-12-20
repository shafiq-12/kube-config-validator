package main

import (
	"os"
	"path/filepath"
)

func scanManifests(path string) ([]string, error) {
	files := make([]string, 0)
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext == ".yaml" || ext == ".yml" {
			files = append(files, filepath.Join(path, entry.Name()))
		}
	}
	return files, nil

}
