package main

import (
	"os"
)

func processManifest(path string) ([]ValidationResult, error) {
	results := make([]ValidationResult, 0)
	data, err := os.ReadFile(path)

	if err != nil {
		return []ValidationResult{}, err
	}
	resources, err := parseResources(data)
	if err != nil {
		return []ValidationResult{}, err
	}
	for _, resource := range resources {
		result := ValidationResult{
			Resource:         resource,
			ValidationErrors: validateResource(resource),
		}
		results = append(results, result)
	}
	return results, nil

}
