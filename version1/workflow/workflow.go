package workflow

import (
	"go.temporal.io/sdk/workflow"
)

// GreetingWorkflow returns a simple greeting
func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	return "Hello, " + name, nil
}
