package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type ProcessingTestCase struct {
	Name                         string
	Data                         []byte
	ExpectedValidationErrorCount []int
	ExpectedProcessingError      bool
}

func TestProcessing(t *testing.T) {
	tests := []ProcessingTestCase{
		{
			Name: "Valid Deployment",
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  namespace: production
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: nginx
          image: nginx:1.28
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"`),
			ExpectedValidationErrorCount: []int{0},
			ExpectedProcessingError:      false,
		},
		{
			Name: "Deployment with latest image tag",
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  namespace: production
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: nginx
          image: nginx:latest
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"`),
			ExpectedValidationErrorCount: []int{1},
			ExpectedProcessingError:      false,
		},
		{
			Name: "Mixed valid and invalid deployments",
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  namespace: production
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: nginx
          image: nginx:1.28
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backend
  namespace: production
spec:
  replicas: 2
  template:
    spec:
      containers:
        - name: backend
          image: nginx:latest
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
`),
			ExpectedValidationErrorCount: []int{0, 1},
			ExpectedProcessingError:      false,
		},
		{
			Name: "Invalid YAML syntax",
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  namespace: production
spec[invalid
`),
			ExpectedValidationErrorCount: nil,
			ExpectedProcessingError:      true,
		},
		{
			Name: "Missing resource name",
			Data: []byte(`apiVersion: v1
kind: ConfigMap
metadata: {}
`),
			ExpectedValidationErrorCount: []int{1},
			ExpectedProcessingError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			expectedResourceCount := len(tt.ExpectedValidationErrorCount)
			dir := t.TempDir()
			path := filepath.Join(dir, "test.yaml")

			if err := os.WriteFile(path, tt.Data, 0644); err != nil {
				t.Fatalf("failed to create test file: %v", err)
			}
			resources, err := processManifest(path)

			if (err != nil) != tt.ExpectedProcessingError {
				t.Fatalf("expected processing error=%t, got error=%v",
					tt.ExpectedProcessingError, err)
			}

			if len(resources) != expectedResourceCount {
				t.Fatalf("expected %d resources, got %d", expectedResourceCount, len(resources))
			}

			for i, result := range resources {
				actualCount := len(result.ValidationErrors)
				expectedCount := tt.ExpectedValidationErrorCount[i]
				if actualCount != expectedCount {
					t.Errorf("resource %s: expected %d validation errors, got %d: %v",
						result.Resource.GetName(),
						expectedCount,
						actualCount,
						result.ValidationErrors)
				}
			}

		})
	}
}

func TestProcessMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.yaml")
	resources, err := processManifest(path)

	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected file not found error, got %v", err)
	}

	if len(resources) != 0 {
		t.Errorf("expected 0 resources, got %d", len(resources))
	}
}
