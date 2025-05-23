# Temporal Worker Versioning Demo

This repository demonstrates how to use Temporal's Worker Versioning feature in Go. It shows how to safely make breaking changes to your workflows without causing non-determinism errors.

## Prerequisites

- Go 1.21 or later
- Temporal Server v1.27.1+
- Temporal CLI v1.3.0+
- Temporal UI v2.36.0+

## Setting Up Temporal Server

1. Start the Temporal server with versioning enabled:

```bash
temporal server start-dev \
  --dynamic-config-value frontend.workerVersioningWorkflowAPIs=true \
  --dynamic-config-value system.enableDeploymentVersions=true
```

2. Verify the server is running:
```bash
temporal operator cluster health
```

## Project Structure

```
.
├── README.md
├── version1/
│   ├── main.go
│   ├── workflow/
│   │   └── workflow.go
│   └── worker/
│       └── worker.go
└── version2/
    ├── main.go
    ├── workflow/
    │   └── workflow.go
    ├── activity/
    │   └── activity.go
    └── worker/
        └── worker.go
```

## How to Run

1. First, download dependencies:
```bash
go mod tidy
```

2. Run version 1:
```bash
go run version1/main.go
```
This will start a worker and execute a workflow using version 1 of the code.

3. Run version 2:
```bash
go run version2/main.go
```
This will start a worker with the updated workflow code and demonstrate how to handle versioning.

> At this point two workflows will have been created but neither will actually be processed. We need to create a deployment version

## Managing Worker Versions

### View Available Versions
```bash
temporal worker deployment list
```

### Set Active Version
To make a specific version active for polling:
```bash
temporal worker deployment set-current-version --version="demo.1.0"
```

> At this point you should see your first workflow run and complete

### Check Version Status
```bash
temporal worker deployment describe-version -v demo.1.0
```

You will notice the second workflow is not doing anything. We need to bump the deployment version

### Set new Active Version

```bash
temporal worker deployment set-current-version --version="demo.2.0"
```

### Check Version Status
```bash
temporal worker deployment describe-version -v demo.2.0
```