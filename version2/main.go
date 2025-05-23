package main

import (
	"context"
	"log"
	"time"

	"go.temporal.io/sdk/client"

	"temporal-worker-versioning-demo/version2/worker"
	"temporal-worker-versioning-demo/version2/workflow"
)

func main() {
	// Create the client object just once per process
	c, err := client.NewClient(client.Options{
		HostPort: client.DefaultHostPort,
	})
	if err != nil {
		log.Fatalf("Unable to create client: %v", err)
	}
	defer c.Close()

	// Start worker in a separate goroutine
	go worker.StartWorker(c)

	// Give the worker time to start
	time.Sleep(time.Second)

	// Start a workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        "greeting-workflow-v2",
		TaskQueue: "greet-queue",
	}

	we, err := c.ExecuteWorkflow(context.Background(), workflowOptions, workflow.GreetingWorkflow, "World")
	if err != nil {
		log.Fatalf("Unable to execute workflow: %v", err)
	}

	// Get workflow result
	var result string
	err = we.Get(context.Background(), &result)
	if err != nil {
		log.Fatalf("Unable to get workflow result: %v", err)
	}

	log.Printf("Workflow result: %s", result)
}
