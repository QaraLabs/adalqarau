package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountContracts(ctx context.Context, arg db.CountContractsParams) (int64, error)
	GetContracts(ctx context.Context, arg db.GetContractsParams) ([]db.GetContractsRow, error)
	GetContractsAll(ctx context.Context, arg db.GetContractsAllParams) ([]db.GetContractsAllRow, error)
	GetLastSyncTime(ctx context.Context, entityType string) (pgtype.Timestamptz, error)
	ListContractPayments(ctx context.Context) ([]db.ListContractPaymentsRow, error)
	ListContractPaymentsExportBatch(ctx context.Context, arg db.ListContractPaymentsExportBatchParams) ([]db.ListContractPaymentsExportBatchRow, error)
	ListContractsExportBatch(ctx context.Context, arg db.ListContractsExportBatchParams) ([]db.ListContractsExportBatchRow, error)
	ListContractsWithoutRegion(ctx context.Context, arg db.ListContractsWithoutRegionParams) ([]db.ListContractsWithoutRegionRow, error)
	ListRegions(ctx context.Context) ([]db.Region, error)
	SetTransactionReadCommitted(ctx context.Context) error
	UpdateContractRegionIDs(ctx context.Context, arg db.UpdateContractRegionIDsParams) (int64, error)
	UpsertActsFromJSON(ctx context.Context, acts string) error
	UpsertCompaniesFromJSON(ctx context.Context, companies string) error
	UpsertContractPaymentsFromJSON(ctx context.Context, payments string) error
	UpsertContractPlansFromJSON(ctx context.Context, plans string) error
	UpsertContractsFromJSON(ctx context.Context, contracts string) error
	UpsertLastSyncTime(ctx context.Context, arg db.UpsertLastSyncTimeParams) error
	UpsertTenderParticipantsFromJSON(ctx context.Context, participants string) error
}
