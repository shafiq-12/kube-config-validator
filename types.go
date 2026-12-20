package main

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

type ValidationResult struct {
	Resource         unstructured.Unstructured
	ValidationErrors []error
}
