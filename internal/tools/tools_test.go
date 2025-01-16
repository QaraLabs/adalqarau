package tools

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
)

func TestFloat64Value(t *testing.T) {
	val := 42.0
	assert.Equal(t, 42.0, Float64Value(&val))
	assert.Equal(t, 0.0, Float64Value(nil))
}

func TestGetInt64FromNull(t *testing.T) {
	assert.Equal(t, int64(42), GetInt64FromNull(sql.NullInt64{Int64: 42, Valid: true}))
	assert.Equal(t, int64(0), GetInt64FromNull(sql.NullInt64{Valid: false}))
}

func TestGetIntFromNull(t *testing.T) {
	assert.Equal(t, 42, GetIntFromNull(sql.NullInt64{Int64: 42, Valid: true}))
	assert.Equal(t, 0, GetIntFromNull(sql.NullInt64{Valid: false}))
}

func TestGetFloat64FromNull(t *testing.T) {
	val := 42.0
	assert.Equal(t, &val, GetFloat64FromNull(sql.NullFloat64{Float64: 42.0, Valid: true}))
	assert.Nil(t, GetFloat64FromNull(sql.NullFloat64{Valid: false}))
}

func TestGetFloat64FromNullFloat(t *testing.T) {
	assert.Equal(t, 42.0, GetFloat64FromNullFloat(sql.NullFloat64{Float64: 42.0, Valid: true}))
	assert.Equal(t, 0.0, GetFloat64FromNullFloat(sql.NullFloat64{Valid: false}))
}

func TestGetStringFromNull(t *testing.T) {
	assert.Equal(t, "test", GetStringFromNull(sql.NullString{String: "test", Valid: true}))
	assert.Equal(t, "", GetStringFromNull(sql.NullString{Valid: false}))
}

func TestGetTimeFromNull(t *testing.T) {
	timeVal := time.Date(2024, 12, 14, 12, 0, 0, 0, time.UTC)
	assert.Equal(t, timeVal.Format(time.RFC3339), GetTimeFromNull(sql.NullTime{Time: timeVal, Valid: true}))
	assert.Equal(t, "", GetTimeFromNull(sql.NullTime{Valid: false}))
}

func TestFloatValueOrDash(t *testing.T) {
	val := 42.0
	assert.Equal(t, "42.00", FloatValueOrDash(&val))
	assert.Equal(t, "-", FloatValueOrDash(nil))
}

func TestRepackGetIndicatorFilter(t *testing.T) {
	sortFieldNameMap := map[int32]string{
		1: "name",
		2: "date",
	}
	sortFields := []int32{1, 2}
	sortOrders := []pb_shared.SortOrder{pb_shared.SortOrder_ASCENDING, pb_shared.SortOrder_DESCENDING}

	filter, err := RepackGetIndicatorFilter(2, 10, sortFields, sortOrders, sortFieldNameMap, "", nil, 2024)
	require.NoError(t, err)
	assert.Equal(t, models.GetIndicatorFilter{
		Page:         2,
		Limit:        10,
		Offset:       10,
		SortCriteria: []string{"name ASC NULLS LAST", "date DESC NULLS LAST"},
		IsFetchAll:   false,
	}, filter)

	_, err = RepackGetIndicatorFilter(2, 10, []int32{1}, sortOrders, sortFieldNameMap, "", nil, 2024)
	assert.Error(t, err)

	_, err = RepackGetIndicatorFilter(2, 10, []int32{3}, sortOrders[:1], sortFieldNameMap, "", nil, 2024)
	assert.Error(t, err)
}

func TestGetPasswordHash(t *testing.T) {
	password := "mypassword"
	secretKey := "mysecretkey"

	hash, err := GetPasswordHash(password, secretKey)
	require.NoError(t, err)

	expectedHash := "97b23d184290a2ee8aa7e6b8cb08bb75a37fbc673df10124b479d8d89140da84"
	assert.Equal(t, expectedHash, hash)

	_, err = GetPasswordHash("", secretKey)
	assert.EqualError(t, err, "password cannot be empty")

	_, err = GetPasswordHash(password, "")
	assert.EqualError(t, err, "secret key cannot be empty")
}
