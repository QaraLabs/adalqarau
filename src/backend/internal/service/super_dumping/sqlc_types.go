package superdumping

import (
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func numeric(value float64) pgtype.Numeric {
	var result pgtype.Numeric
	_ = result.Scan(strconv.FormatFloat(value, 'f', -1, 64))
	return result
}
