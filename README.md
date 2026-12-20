# Kubernetes Config Validator

A lightweight CLI tool written in Go for validating Kubernetes manifests
against selected configuration and security policies.

## Features

- YAML file and directory validation
- Multi-document YAML support
- Required metadata validation
- Replica count validation
- Container image tag and digest validation
- CPU and memory request checks
- Privileged container detection
- Validation summary and CI-friendly exit codes

Supports container validation for Deployments, StatefulSets,
DaemonSets, Pods, Jobs and CronJobs.

## Usage

Validate a single manifest:

```bash
go run . -file deployment.yaml
```

Validate a directory:

```bash
go run . -dir manifests/
```

## Build

```bash
go build -o kube-config-validator .
```

## Testing

```bash
go test -cover ./...
```

## Scope

This tool validates selected configuration policies. It is not a
replacement for full Kubernetes API schema validation.
