package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_UnmarshalJSON_UnsupportedNumberTypes(t *testing.T) {
	t.Parallel()

	// contractSum as boolean should cause parse error
	jsonData := `{
        "id": 1,
        "contractSum": true,
        "faktSum": 100.5,
        "rootId": 2
    }`

	var c contract.Contract
	err := json.Unmarshal([]byte(jsonData), &c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse contractSum")
	assert.Contains(t, err.Error(), "unsupported type bool")
}

func TestContract_UnmarshalJSON_UnsupportedFaktSumType(t *testing.T) {
	t.Parallel()

	// faktSum as object should cause parse error
	jsonData := `{
        "id": 1,
        "contractSum": 100.5,
        "faktSum": {"x": 1},
        "rootId": 2
    }`

	var c contract.Contract
	err := json.Unmarshal([]byte(jsonData), &c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse faktSum")
	assert.Contains(t, err.Error(), "unsupported type")
}
