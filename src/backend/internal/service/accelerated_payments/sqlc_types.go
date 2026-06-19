package acceleratedpayments

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
