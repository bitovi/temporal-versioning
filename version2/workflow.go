package main

import (
	"go.temporal.io/sdk/workflow"
)

// GreetingWorkflow returns a greeting with a custom prefix from an activity
func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	// Get the prefix from an activity
	var prefix string
	err := workflow.ExecuteActivity(ctx, GetGreetingPrefix).Get(ctx, &prefix)
	if err != nil {
		return "", err
	}
	return prefix + ", " + name, nil
}
