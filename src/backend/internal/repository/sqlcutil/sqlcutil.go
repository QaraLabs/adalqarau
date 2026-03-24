package sqlcutil

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func Int32Ptr(value int32) *int32 {
	if value == 0 {
		return nil
	}
	return &value
}

func StringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func BoolPtr(value bool) *bool {
	return &value
}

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
		return StringPtr(mappedField), BoolPtr(asc)
	}

	return nil, nil
}

func StringOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func AnyStringOrNil(value any) *string {
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		return StringOrNil(v)
	case []byte:
		return StringOrNil(string(v))
	default:
		return StringOrNil(fmt.Sprint(v))
	}
}

func TimestamptzPtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time
	return &t
}

func NumericPtr(value pgtype.Numeric) (*float64, error) {
	if !value.Valid {
		return nil, nil
	}

	floatValue, err := value.Float64Value()
	if err != nil {
		return nil, err
	}
	if !floatValue.Valid {
		return nil, nil
	}

	result := floatValue.Float64
	return &result, nil
}
