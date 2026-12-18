package main

import (
	"flag"
	"fmt"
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

func main() {
	file := flag.String("file", "", "Path to manifest")
	dir := flag.String("dir", "", "Path to Directory")
	flag.Parse()

	var files []string
	var err error
	validCount := 0
	invalidCount := 0
	failedCount := 0

	if *file != "" && *dir != "" {
		fmt.Println("Please specify either -file or -dir, not both")
		os.Exit(1)
	}

	if *file == "" && *dir == "" {
		*file = "deployment.yaml"
	}

	if *file != "" {
		files = []string{*file}
	}

	if *dir != "" {
		files, err = scanManifests(*dir)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}

	for _, file := range files {
		workload, validationErrors, err := processManifest(file)
		if err != nil {
			fmt.Printf("\n%s: %v\n", file, err)
			failedCount++
			continue
		}
		if len(validationErrors) > 0 {
			invalidCount++
		} else {
			validCount++
		}
		fmt.Printf("\n=== %s ===\n", file)
		printManifestReport(workload, validationErrors)
	}
	totalManifest := len(files)
	printSummary(totalManifest, validCount, invalidCount, failedCount)
	if len(files) == 0 {
		fmt.Println("No YAML manifests found")
		os.Exit(1)
	}
	if invalidCount > 0 || failedCount > 0 {
		os.Exit(1)
	}

}
