package sqlcutil

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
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
		return new(mappedField), new(asc)
	}

	return nil, nil
}

func TimestamptzPtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return new(value.Time)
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
