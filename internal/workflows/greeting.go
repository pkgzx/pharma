package workflows

import (
	"errors"
	"time"

	"github.com/pkgzx/pharma/internal/activities"
	"github.com/pkgzx/pharma/internal/domain"
	"github.com/pkgzx/pharma/internal/share"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:    time.Second,
		MaximumInterval:    time.Minute,
		BackoffCoefficient: 2.0,
		MaximumAttempts:    5,
	}

	w := workflow.ActivityOptions{
		TaskQueue:              share.TaskQueue,
		StartToCloseTimeout:    time.Second * 60,
		ScheduleToCloseTimeout: time.Second * 60,
		ScheduleToStartTimeout: time.Second * 60,
		HeartbeatTimeout:       time.Second * 10,
		RetryPolicy:            retryPolicy,
	}

	ctx = workflow.WithActivityOptions(ctx, w)

	var result string

	err := workflow.ExecuteActivity(ctx, activities.Greeting, name).Get(ctx, &result)

	if err != nil {
		return "", errors.New("Cant't greet to you")
	}

	var a *activities.CaseActivities
	var severity domain.Severity

	err = workflow.ExecuteActivity(ctx, a.ClassifyCase, domain.Case{Reaction: "hospitalizacion"}).Get(ctx, &severity)

	return result, nil
}
