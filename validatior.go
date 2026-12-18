package main

import (
	"errors"
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func validateReplicas(resource unstructured.Unstructured) error {
	replica, _, err := unstructured.NestedInt64(resource.Object, "spec", "replicas")
	if err != nil {
		return fmt.Errorf("invalid spec.replicas: %w", err)
	}
	if replica < 0 {
		return errors.New("Replicas should be greater 0")
	}
	return nil
}

func validateResource(resource unstructured.Unstructured) []error {
	validationErrors := make([]error, 0)
	kind := resource.GetKind()
	if resource.GetAPIVersion() == "" {
		validationErrors = append(validationErrors, errors.New("apiVersion is required"))
	}
	if resource.GetKind() == "" {
		validationErrors = append(validationErrors, errors.New("kind is required"))
	}
	if resource.GetName() == "" && resource.GetGenerateName() == "" {
		validationErrors = append(validationErrors, errors.New("metadata.name is required"))
	}
	if resource.GetAPIVersion() == "apps/v1" &&
		(kind == "Deployment" || kind == "StatefulSet") {

		if err := validateReplicas(resource); err != nil {
			validationErrors = append(validationErrors, err)
		}
	}
	return validationErrors
}
