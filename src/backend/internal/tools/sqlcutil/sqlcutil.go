package sqlcutil

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

func SelectSort(criteria []string, supportedFields map[string]string) (*string, *bool) {
	for _, criterion := range criteria {
		parts := strings.Fields(criterion)
		if len(parts) < 2 || strings.EqualFold(parts[0], "CASE") {
			continue
		}

		field := parts[0]
		if dot := strings.LastIndex(field, "."); dot >= 0 {
			field = field[dot+1:]
		}

		mappedField, ok := supportedFields[field]
		if !ok {
			continue
		}

		asc := !strings.EqualFold(parts[1], "DESC")
		return lo.ToPtr(mappedField), lo.ToPtr(asc)
	}

	return nil, nil
}

func AnyStringOrNil(value any) *string {
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		return lo.EmptyableToPtr(v)
	case []byte:
		return lo.EmptyableToPtr(string(v))
	default:
		return lo.EmptyableToPtr(fmt.Sprint(v))
	}
}

func TimestamptzPtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return lo.ToPtr(value.Time)
}

func NumericPtr(value pgtype.Numeric) (*float64, error) {
	const op = "sqlcutil.NumericPtr"

	if !value.Valid {
		return nil, nil
	}

	floatValue, err := value.Float64Value()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if !floatValue.Valid {
		return nil, nil
	}

	result := floatValue.Float64
	return &result, nil
}
