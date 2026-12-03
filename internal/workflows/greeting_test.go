package workflows

import (
	"errors"
	"testing"

	"github.com/pkgzx/pharma/internal/activities"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

func TestGreetingWorkflow(t *testing.T){
	t.Run("Run workflow with static greet", func(t *testing.T) {
		var ts testsuite.WorkflowTestSuite

		env := ts.NewTestWorkflowEnvironment()
		env.OnActivity(activities.Greeting, mock.Anything, "Ana").Return("Hola, Ana", nil)

		env.ExecuteWorkflow(GreetingWorkflow, "Ana")

		require.True(t, env.IsWorkflowCompleted())
		require.NoError(t, env.GetWorkflowError())
		
		var res string
		require.NoError(t, env.GetWorkflowResult(&res))
		require.Equal(t, "Hola, Ana", res)
	})

	t.Run("Testing workflow with error", func(t *testing.T) {
		var ts testsuite.WorkflowTestSuite

		env := ts.NewTestWorkflowEnvironment()
		env.OnActivity(activities.Greeting, mock.Anything, "Ana").Return("", errors.New("Network Error"))

		env.ExecuteWorkflow(GreetingWorkflow, "Ana")

		require.True(t, env.IsWorkflowCompleted())
		require.Error(t, env.GetWorkflowError())
		env.AssertNumberOfCalls(t, "Greeting", 5)
	})
}