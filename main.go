package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	file := flag.String("file", "", "Path to manifest")
	dir := flag.String("dir", "", "Path to Directory")
	flag.Parse()

	var files []string
	var err error
	validCount := 0
	invalidCount := 0
	failedCount := 0
	totalResources := 0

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
		results, err := processManifest(file)
		if err != nil {
			fmt.Printf("\n%s: %v\n", file, err)
			failedCount++
			continue
		}
		totalResources += len(results)
		fmt.Printf("\n=== %s ===\n", file)
		for _, result := range results {

			if len(result.ValidationErrors) > 0 {
				invalidCount++
			} else {
				validCount++
			}
			printManifestReport(result.Resource, result.ValidationErrors)
		}
	}
	printSummary(len(files), totalResources, validCount, invalidCount, failedCount)
	if len(files) == 0 {
		fmt.Println("No YAML manifests found")
		os.Exit(1)
	}
	if invalidCount > 0 || failedCount > 0 {
		os.Exit(1)
	}

}
