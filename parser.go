package main

import (
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

func parseResource(data []byte) (unstructured.Unstructured, error) {
	var resource unstructured.Unstructured
	err := yaml.Unmarshal(data, &resource)
	if err != nil {
		return unstructured.Unstructured{}, fmt.Errorf("failed to parse manifest: %w", err)
	}
	return resource, nil
}
