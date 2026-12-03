package main

import (
	"log"

	"github.com/pkgzx/pharma/internal/activities"
	"github.com/pkgzx/pharma/internal/mocks"
	"github.com/pkgzx/pharma/internal/share"
	"github.com/pkgzx/pharma/internal/workflows"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)


func main(){
	c, err := client.Dial(client.Options{})

	if err != nil {
		log.Fatalln("Unable to create temporal client", err)
	}

	defer c.Close()

	worker_greeting := worker.New(c, share.TaskQueue, worker.Options{})

	worker_greeting.RegisterWorkflow(workflows.GreetingWorkflow)
	worker_greeting.RegisterActivity(activities.Greeting)
	worker_greeting.RegisterActivity(&activities.CaseActivities{
		Classifier: mocks.KeywordClassifier{},
	})

	err = worker_greeting.Run(worker.InterruptCh())

	if err != nil {
		log.Fatalln("unable to run worker", err)
	}
}