package repository

import (
	"database/sql"
	"time"
)

func getInt64FromNull(v sql.NullInt64) int64 {
	if v.Valid {
		return v.Int64
	}
	return 0
}

func getIntFromNull(v sql.NullInt64) int {
	if v.Valid {
		return int(v.Int64)
	}
	return 0
}

func getFloat64FromNull(v sql.NullFloat64) *float64 {
	if v.Valid {
		return &v.Float64
	}
	return nil
}

func getFloat64FromNullFloat(v sql.NullFloat64) float64 {
	if v.Valid {
		return v.Float64
	}
	return 0
}

func getStringFromNull(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func getTimeFromNull(v sql.NullTime) string {
	if v.Valid {
		return v.Time.Format(time.RFC3339)
	}
	return ""
}
