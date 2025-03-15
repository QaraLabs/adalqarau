package tools

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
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
	sortCriteria []models.SortCriteria,
	searchText models.SortOption,
	regions []int32,
	year int32,
	indicator pb_shared.SortIndicator,
	faktTradeMethod string,
) (models.GetIndicatorFilter, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 20
	}

	offset := (page - 1) * limit

	if len(sortCriteria) == 0 {
		defaultSort := SelectDefaultSortCriteria(indicator)
		if defaultSort.SortField != "" {
			sortCriteria = []models.SortCriteria{defaultSort}
		}
	}

	var sortQueries []string
	for _, sort := range sortCriteria {
		order := "ASC NULLS LAST"
		if sort.SortOrder == pb_shared.SortOrder_DESC {
			order = "DESC NULLS LAST"
		}

		sortQueries = append(sortQueries, fmt.Sprintf("%s %s", sort.SortField, order))
	}

	return models.GetIndicatorFilter{
		Page:            page,
		Limit:           limit,
		Offset:          offset,
		SortCriteria:    sortQueries,
		IsFetchAll:      false,
		SearchText:      searchText,
		Regions:         regions,
		Year:            year,
		FaktTradeMethod: faktTradeMethod,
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

func ExtractSortCriteria(criteria []*pb_shared.SortCriteria) ([]models.SortCriteria, error) {
	var extractedCriteria []models.SortCriteria

	for _, crit := range criteria {
		indicator := crit.Indicator
		sortField := crit.SortField

		if sortField == "" {
			return nil, fmt.Errorf("sort field cannot be empty")
		}

		extractedCriteria = append(extractedCriteria, models.SortCriteria{
			SortField: sortField,
			SortOrder: crit.SortOrder,
			Indicator: indicator,
		})
	}

	return extractedCriteria, nil
}

func GetTotalPages(totalCount int, limit int32) int {
	return int(math.Ceil(float64(totalCount) / float64(limit)))
}

func SelectDefaultSortCriteria(indicator pb_shared.SortIndicator) models.SortCriteria {
	switch indicator {
	case pb_shared.SortIndicator_CONTRACT_DIFF:
		return models.SortCriteria{
			SortField: "c_last.contract_sum",
			SortOrder: pb_shared.SortOrder_DESC,
			Indicator: pb_shared.SortIndicator_CONTRACT_DIFF,
		}
	case pb_shared.SortIndicator_CUSTOMER_SUPPLIER_PAIR:
		return models.SortCriteria{
			SortField: "customer_percentage",
			SortOrder: pb_shared.SortOrder_DESC,
			Indicator: pb_shared.SortIndicator_CUSTOMER_SUPPLIER_PAIR,
		}
	case pb_shared.SortIndicator_PROBLEMATIC_CONTRACT:
		return models.SortCriteria{
			SortField: "pay_date",
			SortOrder: pb_shared.SortOrder_DESC,
			Indicator: pb_shared.SortIndicator_PROBLEMATIC_CONTRACT,
		}
	default:
		return models.SortCriteria{}
	}
}
