package main

import (
	"fmt"

	"sigs.k8s.io/yaml"
)

func parseManifest(data []byte) (Workload, error) {
	var workload Workload
	err := yaml.Unmarshal(data, &workload)
	if err != nil {
		return Workload{}, fmt.Errorf("failed to parse manifest: %w", err)
	}
	return workload, nil
}
