package domain

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCase(t *testing.T) {
	t.Run("A case with full data", func(t *testing.T) {
		data, err := os.ReadFile("./testdata/grave.json")

		if err != nil {
			t.Errorf("Failed to read file: %v\n", err)
		}

		var caseData Case

		err = json.NewDecoder(bytes.NewBuffer(data)).Decode(&caseData)
		
		if err != nil {
			t.Errorf("Invalid json format %v", err)
		}

		err = caseData.Validate()

		assert.NoError(t, err)
	})
}
