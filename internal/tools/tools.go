package tools

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
)

func Float64Value(f *float64) float64 {
	if f != nil {
		return float64(*f)
	}
	return 0
}

func GetInt64FromNull(v sql.NullInt64) int64 {
	if v.Valid {
		return v.Int64
	}
	return 0
}

func GetIntFromNull(v sql.NullInt64) int {
	if v.Valid {
		return int(v.Int64)
	}
	return 0
}

func GetFloat64FromNull(v sql.NullFloat64) *float64 {
	if v.Valid {
		return &v.Float64
	}
	return nil
}

func GetFloat64FromNullFloat(v sql.NullFloat64) float64 {
	if v.Valid {
		return v.Float64
	}
	return 0
}

func GetStringFromNull(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func GetTimeFromNull(v sql.NullTime) string {
	if v.Valid {
		return v.Time.Format(time.RFC3339)
	}
	return ""
}

func FloatValueOrDash(f *float64) string {
	if f != nil {
		return fmt.Sprintf("%.2f", *f)
	}
	return "-"
}

func RepackGetIndicatorFilter(
	page int32,
	limit int32,
	sortFields []int32,
	sortOrders []pb_shared.SortOrder,
	sortFieldNameMap map[int32]string,
	searchText string,
	regions []int32,
	year int32,
) (models.GetIndicatorFilter, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 20
	}

	offset := (page - 1) * limit

	if len(sortFields) != len(sortOrders) {
		return models.GetIndicatorFilter{}, fmt.Errorf("sort fields and orders must have the same length")
	}

	var sortCriteria []string
	for i, field := range sortFields {
		order := "ASC NULLS LAST"
		if sortOrders[i] == pb_shared.SortOrder_DESCENDING {
			order = "DESC NULLS LAST"
		}

		fieldName, ok := sortFieldNameMap[field]
		if !ok {
			return models.GetIndicatorFilter{}, fmt.Errorf("invalid sort field: %v", field)
		}

		sortCriteria = append(sortCriteria, fmt.Sprintf("%s %s", fieldName, order))
	}

	return models.GetIndicatorFilter{
		Page:         page,
		Limit:        limit,
		Offset:       offset,
		SortCriteria: sortCriteria,
		IsFetchAll:   false,
		SearchText:   searchText,
		Regions:      regions,
		Year:         year,
	}, nil
}

func GetPasswordHash(password, secretKey string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	if secretKey == "" {
		return "", errors.New("secret key cannot be empty")
	}

	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(password))
	hash := h.Sum(nil)

	return hex.EncodeToString(hash), nil
}
