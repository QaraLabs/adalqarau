package jointbidders

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func stringFromAny(value any) string {
	result := sqlcutil.AnyStringOrNil(value)
	if result == nil {
		return ""
	}

	return *result
}
