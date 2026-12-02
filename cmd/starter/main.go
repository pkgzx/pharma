package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pkgzx/pharma/internal/share"
	"github.com/pkgzx/pharma/internal/workflows"
	"go.temporal.io/sdk/client"
)

func main(){
	c, err := client.Dial(client.Options{})

	if err != nil {
		log.Fatalln("Unable to create temporal client", err)
	}

	defer c.Close()

	options := client.StartWorkflowOptions{
		ID: "greeting-workflow",
		TaskQueue: share.TaskQueue,
	}

	name := "Olvadis"

	we, err := c.ExecuteWorkflow(context.Background(), options, workflows.GreetingWorkflow, name)

	if err != nil {
		log.Fatalln("Unable to complete workflow", err)
	}

	var greeting string

	err = we.Get(context.Background(), &greeting)

	if err != nil {
		log.Fatalln("Unable to get workflow result", err)
	}

	fmt.Println("result: ", greeting)
}