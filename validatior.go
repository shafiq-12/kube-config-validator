package main

import "errors"

func (w Workload) validate() []error {
	validationErrors := make([]error, 0)

	if w.APIVersion == "" {
		validationErrors = append(validationErrors, errors.New("apiVersion is required"))
	}

	if w.Kind == "" {
		validationErrors = append(validationErrors, errors.New("kind is required"))
	}

	if w.Metadata.Name == "" {
		validationErrors = append(validationErrors, errors.New("metadata.name is required"))
	}

	if w.Metadata.Namespace == "" {
		validationErrors = append(validationErrors, errors.New("metadata.namespace is required"))
	}

	if w.Spec.Replicas != nil && *w.Spec.Replicas < 0 {
		validationErrors = append(validationErrors, errors.New("spec.replicas cannot be negative"))
	}

	return validationErrors
}
