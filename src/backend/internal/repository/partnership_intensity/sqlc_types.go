package partnershipintensity

import (
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func numeric(value float64) pgtype.Numeric {
	var result pgtype.Numeric
	_ = result.Scan(strconv.FormatFloat(value, 'f', -1, 64))
	return result
}

func stringFromAny(value any) string {
	result := sqlcutil.AnyStringOrNil(value)
	if result == nil {
		return ""
	}

	return *result
}
