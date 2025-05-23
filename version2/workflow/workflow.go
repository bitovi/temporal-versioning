package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"temporal-worker-versioning-demo/version2/activity"
)

// GreetingWorkflow returns a greeting with a custom prefix from an activity
func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("GreetingWorkflow started")

	actx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	// Get the prefix from an activity
	var prefix string
	err := workflow.ExecuteActivity(actx, activity.GetGreetingPrefix).Get(ctx, &prefix)
	if err != nil {
		return "", err
	}
	return prefix + ", " + name, nil
}
