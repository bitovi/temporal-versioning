package worker

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"temporal-worker-versioning-demo/version2/activity"
	lwf "temporal-worker-versioning-demo/version2/workflow"
)

func StartWorker(c client.Client) {
	// Create a new worker
	w := worker.New(c, "greet-queue", worker.Options{
		DeploymentOptions: worker.DeploymentOptions{
			UseVersioning:             true,
			Version:                   "demo.2.0",
			DefaultVersioningBehavior: workflow.VersioningBehaviorAutoUpgrade,
		},
	})

	// Register workflow and activity
	w.RegisterWorkflow(lwf.GreetingWorkflow)
	w.RegisterActivity(activity.GetGreetingPrefix)

	// Start worker
	err := w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalf("Unable to start worker: %v", err)
	}
}
