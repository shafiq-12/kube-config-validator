package main

import (
	"errors"
	"fmt"

	_ "crypto/sha256"

	"github.com/distribution/reference"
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

func extractContainers(resource unstructured.Unstructured) ([]any, error) {
	var path []string
	switch resource.GetKind() {
	case "Deployment", "StatefulSet", "DaemonSet", "Job":
		path = []string{"spec", "template", "spec", "containers"}
	case "Pod":
		path = []string{"spec", "containers"}

	case "CronJob":
		path = []string{"spec", "jobTemplate", "spec", "template", "spec", "containers"}

	default:
		return nil, nil
	}
	containers, found, err := unstructured.NestedSlice(resource.Object, path...)
	if err != nil {
		return nil, fmt.Errorf("invalid conatiner  image: %w", err)
	}
	if !found || len(containers) == 0 {
		return nil, errors.New("Containers are required")
	}
	return containers, nil
}

func validateResourceRequests(containerMap map[string]any) []error {
	resourceRequestErr := make([]error, 0)
	requests, _, err := unstructured.NestedMap(
		containerMap, "resources", "requests",
	)
	if err != nil {
		resourceRequestErr = append(resourceRequestErr, fmt.Errorf("invalid resource request format: %w", err))
		return resourceRequestErr
	}

	cpuRequest, ok := requests["cpu"]
	if !ok || cpuRequest == nil {
		resourceRequestErr = append(resourceRequestErr, errors.New("CPU Request is required"))
	}
	memoryRequest, ok := requests["memory"]
	if !ok || memoryRequest == nil {
		resourceRequestErr = append(resourceRequestErr, errors.New("Memory Request is required"))
	}
	return resourceRequestErr
}

func validateImageTag(image string) error {
	imageVersion, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return fmt.Errorf("invalid image reference: %w", err)
	}
	_, hasDigest := imageVersion.(reference.Digested)
	if hasDigest {
		return nil
	}

	tagged, hasTag := imageVersion.(reference.Tagged)

	if !hasTag {
		return fmt.Errorf("image must have an explicit tag or digest")
	}

	if tagged.Tag() == "latest" {
		return fmt.Errorf("latest image tag is not allowed")
	}
	return nil
}

func validateSecurityContext(containerMap map[string]any) error {
	privileged, _, err := unstructured.NestedBool(containerMap, "securityContext", "privileged")

	if err != nil {
		return fmt.Errorf("invalid security context reference: %w", err)
	}

	if privileged {
		return errors.New("privileged containers are not allowed")
	}
	return nil
}

func validateContainers(containers []any) []error {
	validationError := make([]error, 0)
	for i, container := range containers {
		containerMap, ok := container.(map[string]any)
		if !ok {
			validationError = append(validationError, fmt.Errorf("container at index %d: invalid definition", i))
			continue
		}
		name, ok := containerMap["name"].(string)
		if !ok || name == "" {
			name = fmt.Sprintf("index %d", i)
		}

		requestErrors := validateResourceRequests(containerMap)

		for _, err := range requestErrors {
			validationError = append(validationError, fmt.Errorf("container %s: %w", name, err))
		}

		image, ok := containerMap["image"].(string)
		if !ok || image == "" {
			validationError = append(validationError,
				fmt.Errorf("container %s: image must be a non-empty string", name))
		} else if err := validateImageTag(image); err != nil {
			validationError = append(validationError, fmt.Errorf("container %s: %w", name, err))
		}

		if err := validateSecurityContext(containerMap); err != nil {
			validationError = append(validationError,
				fmt.Errorf("container %s: %w", name, err))
		}

	}
	return validationError
}

func validateResource(resource unstructured.Unstructured) []error {
	validationErrors := make([]error, 0)

	// Generic validation
	if resource.GetAPIVersion() == "" {
		validationErrors = append(validationErrors, errors.New("apiVersion is required"))
	}
	if resource.GetKind() == "" {
		validationErrors = append(validationErrors, errors.New("kind is required"))
	}
	if resource.GetName() == "" && resource.GetGenerateName() == "" {
		validationErrors = append(validationErrors, errors.New("metadata.name is required"))
	}

	// Replica validation
	kind := resource.GetKind()
	if resource.GetAPIVersion() == "apps/v1" &&
		(kind == "Deployment" || kind == "StatefulSet") {

		if err := validateReplicas(resource); err != nil {
			validationErrors = append(validationErrors, err)
		}
	}

	// Continaer validation
	containers, err := extractContainers(resource)

	if err != nil {
		validationErrors = append(validationErrors, err)
	} else {
		containerErrors := validateContainers(containers)
		validationErrors = append(validationErrors, containerErrors...)
	}

	return validationErrors
}
