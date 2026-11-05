package syncing

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CompleteArchivalContractSyncYear(context.Context, int32) error
	EnsureArchivalContractSyncYears(context.Context, db.EnsureArchivalContractSyncYearsParams) error
	GetArchivalContractSyncProgress(context.Context, int32) (db.GetArchivalContractSyncProgressRow, error)
	ListIncompleteArchivalContractSyncYears(context.Context) ([]int32, error)
	SaveArchivalContractSyncProgress(context.Context, db.SaveArchivalContractSyncProgressParams) error
}
