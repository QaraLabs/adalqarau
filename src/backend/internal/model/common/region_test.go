package common_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegion_JSONMarshaling(t *testing.T) {
	t.Parallel()

	region := common.Region{
		RegionID: 123,
		Values:   []string{"value1", "value2", "value3"},
	}

	data, err := json.Marshal(region)
	require.NoError(t, err)

	expectedJSON := `{"regionId":123,"values":["value1","value2","value3"]}`
	assert.JSONEq(t, expectedJSON, string(data))

	var unmarshaled common.Region
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, region, unmarshaled)
}

func TestRegion_JSONMarshalingEmptyValues(t *testing.T) {
	t.Parallel()

	region := common.Region{
		RegionID: 456,
		Values:   []string{},
	}

	data, err := json.Marshal(region)
	require.NoError(t, err)

	expectedJSON := `{"regionId":456,"values":[]}`
	assert.JSONEq(t, expectedJSON, string(data))

	var unmarshaled common.Region
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, region, unmarshaled)
}

func TestRegion_JSONMarshalingNilValues(t *testing.T) {
	t.Parallel()

	region := common.Region{
		RegionID: 789,
		Values:   nil,
	}

	data, err := json.Marshal(region)
	require.NoError(t, err)

	expectedJSON := `{"regionId":789,"values":null}`
	assert.JSONEq(t, expectedJSON, string(data))

	var unmarshaled common.Region
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, region, unmarshaled)
}

func TestRegion_JSONMarshalingZeroValues(t *testing.T) {
	t.Parallel()

	region := common.Region{}

	data, err := json.Marshal(region)
	require.NoError(t, err)

	expectedJSON := `{"regionId":0,"values":null}`
	assert.JSONEq(t, expectedJSON, string(data))

	var unmarshaled common.Region
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, region, unmarshaled)
}

func TestRegion_FieldValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		region   common.Region
		expected common.Region
	}{
		{
			name: "positive region ID",
			region: common.Region{
				RegionID: 1,
				Values:   []string{"test"},
			},
			expected: common.Region{
				RegionID: 1,
				Values:   []string{"test"},
			},
		},
		{
			name: "negative region ID",
			region: common.Region{
				RegionID: -1,
				Values:   []string{"test"},
			},
			expected: common.Region{
				RegionID: -1,
				Values:   []string{"test"},
			},
		},
		{
			name: "single value",
			region: common.Region{
				RegionID: 1,
				Values:   []string{"single"},
			},
			expected: common.Region{
				RegionID: 1,
				Values:   []string{"single"},
			},
		},
		{
			name: "multiple values",
			region: common.Region{
				RegionID: 1,
				Values:   []string{"first", "second", "third"},
			},
			expected: common.Region{
				RegionID: 1,
				Values:   []string{"first", "second", "third"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, tc.region)
		})
	}
}

func TestRegion_JSONUnmarshalingInvalidData(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		jsonData string
	}{
		{
			name:     "invalid JSON",
			jsonData: `{invalid json}`,
		},
		{
			name:     "invalid regionId type",
			jsonData: `{"regionId":"not_a_number","values":[]}`,
		},
		{
			name:     "invalid values type",
			jsonData: `{"regionId":1,"values":"not_an_array"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var region common.Region
			err := json.Unmarshal([]byte(tc.jsonData), &region)
			assert.Error(t, err)
		})
	}
}
