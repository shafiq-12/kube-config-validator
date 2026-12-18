package main

import "fmt"

func printManifestReport(workload Workload, validationErrors []error) {
	fmt.Printf("API Version: %v\n", workload.APIVersion)
	fmt.Printf("Kind: %v\n", workload.Kind)
	fmt.Printf("Name: %v\n", workload.Metadata.Name)
	fmt.Printf("Namespace: %v\n", workload.Metadata.Namespace)
	if workload.Spec.Replicas != nil {
		fmt.Printf("Replicas: %d\n", *workload.Spec.Replicas)
	} else {
		fmt.Println("Replicas: Not specified")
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

func printSummary(totalManifest, validCount, invalidCount, failedCount int) {
	fmt.Println("\n=== Validation Summary ===\n\n")
	fmt.Printf("Total manifests: %d\n", totalManifest)
	fmt.Printf("Valid manifests: %d\n", validCount)
	fmt.Printf("Invalid manifests: %d\n", invalidCount)
	fmt.Printf("Processing failures: %d\n", failedCount)
}
