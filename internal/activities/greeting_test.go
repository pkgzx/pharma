package activities

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

func TestGreetActivity(t *testing.T){
	t.Run("Actvity return a success value", func(t *testing.T) {
		var ts testsuite.WorkflowTestSuite

		env := ts.NewTestActivityEnvironment()

		env.RegisterActivity(Greeting)

		msg, err := env.ExecuteActivity(Greeting, "Ana")

		require.NoError(t, err)
		var res string
		require.NoError(t, msg.Get(&res))
		require.Equal(t, "Hola Ana", res)
	})
}