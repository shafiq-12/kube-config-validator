package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	kyaml "k8s.io/apimachinery/pkg/util/yaml"
)

func parseResources(data []byte) ([]unstructured.Unstructured, error) {
	resources := make([]unstructured.Unstructured, 0)
	reader := bytes.NewReader(data)

	decoder := kyaml.NewYAMLOrJSONDecoder(reader, 4096)

	for {
		var resource unstructured.Unstructured
		err := decoder.Decode(&resource)

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to decode resource: %w", err)
		}
		if resource.Object == nil {
			continue
		}
		resources = append(resources, resource)
	}
	if len(resources) == 0 {
		return nil, errors.New("no Kubernetes resources found in file")
	}
	return resources, nil
}
