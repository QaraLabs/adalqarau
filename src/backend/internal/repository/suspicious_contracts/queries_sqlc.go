package suspiciouscontracts

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	GetContractExecutionDetails(ctx context.Context, arg db.GetContractExecutionDetailsParams) (db.GetContractExecutionDetailsRow, error)
	ListContractExecutionAmendments(ctx context.Context, arg db.ListContractExecutionAmendmentsParams) ([]db.ListContractExecutionAmendmentsRow, error)
	ListContractExecutionEvents(ctx context.Context, arg db.ListContractExecutionEventsParams) ([]db.ListContractExecutionEventsRow, error)
}
