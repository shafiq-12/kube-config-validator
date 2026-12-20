package main

import (
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func printManifestReport(resource unstructured.Unstructured, validationErrors []error) {
	fmt.Printf("API Version: %s\n", resource.GetAPIVersion())
	fmt.Printf("Kind: %s\n", resource.GetKind())
	if resource.GetName() != "" {
		fmt.Printf("Name: %s\n", resource.GetName())
	} else if resource.GetGenerateName() != "" {
		fmt.Printf("Generate Name: %s\n", resource.GetGenerateName())
	}
	if resource.GetNamespace() != "" {
		fmt.Printf("Namespace: %s\n", resource.GetNamespace())
	}

	fmt.Println("\n=== Manifest Validation ===")
	if len(validationErrors) > 0 {
		fmt.Println("Validation failed:")
		for _, err := range validationErrors {
			fmt.Printf("- %v\n", err)
		}
	} else {
		fmt.Println("Validation successful")
	}
}

func printSummary(totalFiles, totalResources, validCount, invalidCount, failedCount int) {
	fmt.Printf("\n=== Validation Summary ===\n\n")
	fmt.Printf("Total files: %d\n", totalFiles)
	fmt.Printf("Total resources: %d\n", totalResources)
	fmt.Printf("Valid manifests: %d\n", validCount)
	fmt.Printf("Invalid manifests: %d\n", invalidCount)
	fmt.Printf("Processing failures: %d\n", failedCount)
}
