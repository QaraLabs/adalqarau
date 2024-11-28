package tools

import (
	"database/sql"
	"fmt"
	"time"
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
