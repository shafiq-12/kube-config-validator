package main

import "testing"

type ParserTestCase struct {
	Name                  string
	Data                  []byte
	ExpectedResourceCount int
	ExpectedError         bool
}

func TestParser(t *testing.T) {
	tests := []ParserTestCase{
		{
			Name: "Valid single document",
			Data: []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
`),
			ExpectedResourceCount: 1,
			ExpectedError:         false,
		},
		{
			Name: "Valid multi document",
			Data: []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
---
apiVersion: v1
kind: Service
metadata:
  name: nginx
`),
			ExpectedResourceCount: 2,
			ExpectedError:         false,
		},
		{
			Name: "Empty documents between resources",
			Data: []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
---
---
apiVersion: v1
kind: Service
metadata:
  name: nginx
`),
			ExpectedResourceCount: 2,
			ExpectedError:         false,
		},
		{
			Name:                  "Empty input",
			Data:                  []byte(``),
			ExpectedResourceCount: 0,
			ExpectedError:         true,
		},
		{
			Name: "Comments-only input",
			Data: []byte(`##Test Commmetns
###Testcomment1`),
			ExpectedResourceCount: 0,
			ExpectedError:         true,
		},
		{
			Name: "Invalid YAML syntax",
			Data: []byte(`apiVersion: v1
kind: ConfigMap
metadata: [invalid`),
			ExpectedResourceCount: 0,
			ExpectedError:         true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			data, err := parseResources(tt.Data)
			actualDataCount := len(data)
			actualError := err != nil
			if actualError != tt.ExpectedError {
				t.Fatalf("%s: Expected error=%t, got error=%v", tt.Name, tt.ExpectedError, err)
			}
			if actualDataCount != tt.ExpectedResourceCount {
				t.Errorf("%s: Expected resource count=%d, got actual resource count=%d", tt.Name, tt.ExpectedResourceCount, actualDataCount)
			}
		})
	}
}
