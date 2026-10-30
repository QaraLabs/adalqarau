package jointbidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountJointBidderContracts(ctx context.Context, arg db.CountJointBidderContractsParams) (int64, error)
	ListJointBidderContracts(ctx context.Context, arg db.ListJointBidderContractsParams) ([]db.ListJointBidderContractsRow, error)
}
