package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlan_JSONUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"id": 123,
		"contractId": 456,
		"rootrecordId": 789,
		"refTradeMethodsId": 1,
		"refUnitsCode": "PCE",
		"codeGu": "12345",
		"count": 100.5,
		"price": 1500.75,
		"amount": 150825.375,
		"refMonthsId": 6,
		"refPlnPointStatusId": 2,
		"refSubjectTypeId": 3,
		"refEnstruCode": "ENSTRU001",
		"refEnstruId": 10,
		"dateCreate": "2023-06-15",
		"timestamp": "2023-06-15T10:30:00Z",
		"refPointTypeId": 1,
		"descRu": "Test product description",
		"extraDescRu": "Additional description",
		"sum1": 150825.375,
		"supplyDateRu": "2023-12-31",
		"prepayment": 30000.0,
		"refJustificationId": 5,
		"refAmendmentAgreemTypeId": 2,
		"createdinActId": 100,
		"isActive": 1,
		"activeActId": 200,
		"isDeleted": 0,
		"plnPointYear": 2023,
		"refAmendmAgreemJustifId": 7
	}`

	var plan contract.Plan
	err := json.Unmarshal([]byte(jsonData), &plan)
	require.NoError(t, err)

	expected := contract.Plan{
		ID:                       123,
		ContractID:               456,
		RootrecordID:             789,
		RefTradeMethodsID:        1,
		RefUnitsCode:             "PCE",
		CodeGu:                   "12345",
		Count:                    100.5,
		Price:                    1500.75,
		Amount:                   150825.375,
		RefMonthsID:              6,
		RefPlnPointStatusID:      2,
		RefSubjectTypeID:         3,
		RefEnstruCode:            "ENSTRU001",
		RefEnstruID:              10,
		DateCreate:               "2023-06-15",
		Timestamp:                "2023-06-15T10:30:00Z",
		RefPointTypeID:           1,
		DescRu:                   "Test product description",
		ExtraDescRu:              "Additional description",
		Sum1:                     150825.375,
		SupplyDateRu:             "2023-12-31",
		Prepayment:               30000.0,
		RefJustificationID:       5,
		RefAmendmentAgreemTypeID: 2,
		CreatedinActID:           100,
		IsActive:                 1,
		ActiveActID:              200,
		IsDeleted:                0,
		PlnPointYear:             2023,
		RefAmendmAgreemJustifID:  7,
	}

	assert.Equal(t, expected, plan)
}

func TestPlan_JSONMarshal(t *testing.T) {
	t.Parallel()

	plan := contract.Plan{
		ID:                       123,
		ContractID:               456,
		RootrecordID:             789,
		RefTradeMethodsID:        1,
		RefUnitsCode:             "PCE",
		CodeGu:                   "12345",
		Count:                    100.5,
		Price:                    1500.75,
		Amount:                   150825.375,
		RefMonthsID:              6,
		RefPlnPointStatusID:      2,
		RefSubjectTypeID:         3,
		RefEnstruCode:            "ENSTRU001",
		RefEnstruID:              10,
		DateCreate:               "2023-06-15",
		Timestamp:                "2023-06-15T10:30:00Z",
		RefPointTypeID:           1,
		DescRu:                   "Test product description",
		ExtraDescRu:              "Additional description",
		Sum1:                     150825.375,
		SupplyDateRu:             "2023-12-31",
		Prepayment:               30000.0,
		RefJustificationID:       5,
		RefAmendmentAgreemTypeID: 2,
		CreatedinActID:           100,
		IsActive:                 1,
		ActiveActID:              200,
		IsDeleted:                0,
		PlnPointYear:             2023,
		RefAmendmAgreemJustifID:  7,
	}

	jsonData, err := json.Marshal(plan)
	require.NoError(t, err)

	var unmarshaled contract.Plan
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, plan, unmarshaled)
}

func TestPlan_ZeroValues(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"id": 0,
		"contractId": 0,
		"count": 0.0,
		"price": 0.0,
		"amount": 0.0,
		"isActive": 0,
		"isDeleted": 0,
		"plnPointYear": 0
	}`

	var plan contract.Plan
	err := json.Unmarshal([]byte(jsonData), &plan)
	require.NoError(t, err)

	expected := contract.Plan{
		ID:           0,
		ContractID:   0,
		Count:        0.0,
		Price:        0.0,
		Amount:       0.0,
		IsActive:     0,
		IsDeleted:    0,
		PlnPointYear: 0,
	}

	assert.Equal(t, expected, plan)
}
