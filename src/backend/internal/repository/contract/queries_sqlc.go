package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	BumpIngestionGeneration(ctx context.Context) error
	ListAcceptedContractSnapshotIDs(ctx context.Context, contracts string) ([]int64, error)
	CountContracts(ctx context.Context, arg db.CountContractsParams) (int64, error)
	GetContracts(ctx context.Context, arg db.GetContractsParams) ([]db.GetContractsRow, error)
	GetContractsAll(ctx context.Context, arg db.GetContractsAllParams) ([]db.GetContractsAllRow, error)
	GetLastSyncTime(ctx context.Context, entityType string) (pgtype.Timestamptz, error)
	ListContractPayments(ctx context.Context) ([]db.ListContractPaymentsRow, error)
	ListContractPaymentsExportBatch(ctx context.Context, arg db.ListContractPaymentsExportBatchParams) ([]db.ListContractPaymentsExportBatchRow, error)
	ListContractsExportBatch(ctx context.Context, arg db.ListContractsExportBatchParams) ([]db.ListContractsExportBatchRow, error)
	ListContractsWithoutRegion(ctx context.Context, arg db.ListContractsWithoutRegionParams) ([]db.ListContractsWithoutRegionRow, error)
	ListRegions(ctx context.Context) ([]db.Region, error)
	ReconcileTenderParticipantsFromJSON(ctx context.Context, arg db.ReconcileTenderParticipantsFromJSONParams) error
	SetTransactionReadCommitted(ctx context.Context) error
	UpdateContractRegionIDs(ctx context.Context, arg db.UpdateContractRegionIDsParams) (int64, error)
	DeleteActsByContractIDs(ctx context.Context, contractIDs []int64) error
	DeleteContractPaymentsByContractIDs(ctx context.Context, contractIDs []int64) error
	DeleteStaleContractPlansFromJSON(ctx context.Context, arg db.DeleteStaleContractPlansFromJSONParams) error
	InsertActsFromJSON(ctx context.Context, acts string) error
	InsertContractPaymentsFromJSON(ctx context.Context, payments string) error
	UpsertCompaniesFromJSON(ctx context.Context, companies string) error
	UpsertContractPlansFromJSON(ctx context.Context, plans string) error
	UpsertContractsFromJSON(ctx context.Context, contracts string) error
	UpsertLastSyncTime(ctx context.Context, arg db.UpsertLastSyncTimeParams) error
}
