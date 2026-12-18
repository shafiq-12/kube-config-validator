package main

import (
	"os"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func processManifest(path string) (unstructured.Unstructured, []error, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return unstructured.Unstructured{}, nil, err
	}
	resource, err := parseResource(data)
	if err != nil {
		return unstructured.Unstructured{}, nil, err
	}

	validationErrors := validateResource(resource)
	return resource, validationErrors, nil

}
