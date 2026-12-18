package main

import (
	"os"
)

func processManifest(path string) (Workload, []error, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return Workload{}, nil, err
	}
	workload, err := parseManifest(data)
	if err != nil {
		return Workload{}, nil, err
	}

	validationErrors := workload.validate()

	return workload, validationErrors, nil

}
