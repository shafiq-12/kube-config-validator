package main

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type ImageTestCase struct {
	Name          string
	Image         string
	ExpectedError bool
}

type PrivilegedTestCase struct {
	Name          string
	Container     map[string]any
	ExpectedError bool
}

type ReplicaTestCase struct {
	Name          string
	Resource      unstructured.Unstructured
	ExpectedError bool
}

type ResourceTestCase struct {
	Name               string
	Container          map[string]any
	ExpectedErrorCount int
}

type ExtractContainersTestCase struct {
	Name               string
	Resource           unstructured.Unstructured
	ExpectedContainers int
	ExpectedError      bool
}

func TestValidateImageTag(t *testing.T) {
	tests := []ImageTestCase{
		{
			Name:          "Valid tag",
			Image:         "nginx:1.28",
			ExpectedError: false,
		},
		{
			Name:          "Latest tag",
			Image:         "nginx:latest",
			ExpectedError: true,
		},
		{
			Name:          "Missing tag",
			Image:         "nginx:",
			ExpectedError: true,
		},
		{
			Name:          "Invalid reference",
			Image:         "nginx::1.28",
			ExpectedError: true,
		},
		{
			Name:          "Registry with port",
			Image:         "localhost:5000/nginx:1.28",
			ExpectedError: false,
		},
		{
			Name:          "Fully qualified image",
			Image:         "docker.io/library/nginx:1.28",
			ExpectedError: false,
		},
		{
			Name:          "Empty image",
			Image:         "",
			ExpectedError: true,
		},
		{
			Name:          "Valid digest",
			Image:         "nginx@sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
			ExpectedError: false,
		},
		{
			Name:          "Invalid digest",
			Image:         "nginx@sha256:123456",
			ExpectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validateImageTag(tt.Image)
			actualError := err != nil
			if actualError != tt.ExpectedError {
				t.Errorf("%s: Expected error=%t, got error=%v", tt.Name, tt.ExpectedError, err)
			}
		})
	}
}

func TestValidateSecurityContext(t *testing.T) {
	tests := []PrivilegedTestCase{
		{
			Name: "Privileged container",
			Container: map[string]any{
				"securityContext": map[string]any{
					"privileged": true,
				},
			},
			ExpectedError: true,
		},
		{
			Name: "Non-privileged container",
			Container: map[string]any{
				"securityContext": map[string]any{
					"privileged": false,
				},
			},
			ExpectedError: false,
		},
		{
			Name:          "Missing security context",
			Container:     map[string]any{},
			ExpectedError: false,
		},
		{
			Name: "Missing privileged field",
			Container: map[string]any{
				"securityContext": map[string]any{},
			},
			ExpectedError: false,
		},
		{
			Name: "Invalid security context type",
			Container: map[string]any{
				"securityContext": map[string]any{
					"privileged": "true",
				},
			},
			ExpectedError: true,
		},
		{
			Name: "Invalid security context type",
			Container: map[string]any{
				"securityContext": "invalid",
			},
			ExpectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validateSecurityContext(tt.Container)
			actualError := err != nil
			if actualError != tt.ExpectedError {
				t.Errorf("%s: Expected error=%t, got error=%v", tt.Name, tt.ExpectedError, err)
			}
		})
	}
}

func TestValidateReplicas(t *testing.T) {
	tests := []ReplicaTestCase{
		{
			Name: "Positive replicas",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{
						"replicas": int64(3),
					},
				},
			},
			ExpectedError: false,
		},
		{
			Name: "Zero replicas",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{
						"replicas": int64(0),
					},
				},
			},
			ExpectedError: false,
		},
		{
			Name: "Negative replicas",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{
						"replicas": int64(-2),
					},
				},
			},
			ExpectedError: true,
		},
		{
			Name: "Missing replicas",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{},
				},
			},
			ExpectedError: false,
		},
		{
			Name: "Invalid replicas type",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{
						"replicas": "3",
					},
				},
			},
			ExpectedError: true,
		},
		{
			Name: "Fractional replicas",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"spec": map[string]any{
						"replicas": 2.5,
					},
				},
			},
			ExpectedError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validateReplicas(tt.Resource)
			actualError := err != nil
			if actualError != tt.ExpectedError {
				t.Errorf("%s: Expected error=%t, got error=%v", tt.Name, tt.ExpectedError, err)
			}
		})
	}
}

func TestValidateResource(t *testing.T) {
	tests := []ResourceTestCase{
		{
			Name: "Valid requests",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{
						"cpu":    "100m",
						"memory": "128Mi",
					},
				},
			},
			ExpectedErrorCount: 0,
		},
		{
			Name: "Missing CPU",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{
						"memory": "128Mi",
					},
				},
			},
			ExpectedErrorCount: 1,
		},
		{
			Name: "Missing Memory",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{
						"cpu": "100m",
					},
				},
			},
			ExpectedErrorCount: 1,
		},
		{
			Name: "Missing Memory",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{},
				},
			},
			ExpectedErrorCount: 2,
		},
		{
			Name: "Empty requests map",
			Container: map[string]any{
				"resources": map[string]any{},
			},
			ExpectedErrorCount: 2,
		},
		{
			Name: "Nil CPU request",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{
						"cpu":    nil,
						"memory": "128Mi",
					},
				},
			},
			ExpectedErrorCount: 1,
		},
		{
			Name: "Invalid requests map",
			Container: map[string]any{
				"resources": map[string]any{
					"requests": "invalid",
				},
			},
			ExpectedErrorCount: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			errs := validateResourceRequests(tt.Container)
			actualError := len(errs)
			if actualError != tt.ExpectedErrorCount {
				t.Errorf("%s: Expected errorcount=%d, got errorcount=%d", tt.Name, tt.ExpectedErrorCount, actualError)
			}
		})
	}
}

func TestExtractContainers(t *testing.T) {
	tests := []ExtractContainersTestCase{
		{
			Name: "Pod with two containers",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"kind": "Pod",
					"spec": map[string]any{
						"containers": []any{
							map[string]any{
								"name":  "nginx",
								"image": "nginx:1.28",
							},
							map[string]any{
								"name":  "redis",
								"image": "redis:7.2",
							},
						},
					},
				},
			},
			ExpectedContainers: 2,
			ExpectedError:      false,
		},
		{
			Name: "CronJob",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"kind": "CronJob",
					"spec": map[string]any{
						"jobTemplate": map[string]any{
							"spec": map[string]any{
								"template": map[string]any{
									"spec": map[string]any{
										"containers": []any{
											map[string]any{
												"name":  "nginx",
												"image": "nginx:1.28",
											},
										},
									},
								},
							},
						},
					},
				},
			},
			ExpectedContainers: 1,
			ExpectedError:      false,
		},
		{
			Name: "Service",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"kind": "Service",
					"spec": map[string]any{},
				},
			},
			ExpectedContainers: 0,
			ExpectedError:      false,
		},
		{
			Name: "Deployment with missing containers",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"kind": "Deployment",
					"spec": map[string]any{
						"template": map[string]any{
							"spec": map[string]any{},
						},
					},
				},
			},
			ExpectedContainers: 0,
			ExpectedError:      true,
		},
		{
			Name: "Deployment with invalid container list",
			Resource: unstructured.Unstructured{
				Object: map[string]any{
					"kind": "Deployment",
					"spec": map[string]any{
						"template": map[string]any{
							"spec": map[string]any{
								"containers": "invalid",
							},
						},
					},
				},
			},
			ExpectedContainers: 0,
			ExpectedError:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			containers, err := extractContainers(tt.Resource)
			if (err != nil) != tt.ExpectedError {
				t.Errorf("%s: Expected error=%t, got error=%v", tt.Name, tt.ExpectedError, (err != nil))
			}

			if len(containers) != tt.ExpectedContainers {
				t.Errorf("%s: Expected cotainter count=%d, got container count=%d", tt.Name, tt.ExpectedContainers, len(containers))
			}
		})
	}
}
