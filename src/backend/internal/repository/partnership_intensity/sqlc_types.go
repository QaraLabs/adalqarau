package partnershipintensity

import (
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

func numeric(value float64) pgtype.Numeric {
	var result pgtype.Numeric
	_ = result.Scan(strconv.FormatFloat(value, 'f', -1, 64))
	return result
}
