package acceleratedpayments

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

type Queries interface {
	CountProblematicContracts(context.Context, db.CountProblematicContractsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(context.Context, string) error
	GetAcceleratedPaymentsLastUpdatedAt(context.Context) (pgtype.Timestamptz, error)
	GetAvailableTradeMethodsAcceleratedPayments(context.Context) ([]string, error)
	GetAvailableYearsAcceleratedPayments(context.Context) ([]int32, error)
	GetIndicatorAnalyticsLastUpdatedAt(context.Context, string) (pgtype.Timestamptz, error)
	GetProblematicContracts(context.Context, db.GetProblematicContractsParams) ([]db.GetProblematicContractsRow, error)
	GetProblematicContractsAll(context.Context, db.GetProblematicContractsAllParams) ([]db.GetProblematicContractsAllRow, error)
	ListProblematicContractsExportBatch(context.Context, db.ListProblematicContractsExportBatchParams) ([]db.ListProblematicContractsExportBatchRow, error)
	ProcessProblematicContracts(context.Context, db.ProcessProblematicContractsParams) (db.ProcessProblematicContractsRow, error)
	UpdateProblematicContract(context.Context, db.UpdateProblematicContractParams) error
}

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) List(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error) {
	params := buildParams(filter)
	if filter.IsFetchAll {
		rows, err := r.queries.GetProblematicContractsAll(ctx, db.GetProblematicContractsAllParams{
			Status: params.Status, Year: params.Year, RegionIds: params.RegionIds, TradeMethodName: params.TradeMethodName,
			CustomerSearch: params.CustomerSearch, SupplierSearch: params.SupplierSearch, IDSearch: params.IDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("list all problematic contracts: %w", err)
		}
		result := make([]analysis.ProblematicContract, 0, len(rows))
		for _, row := range rows {
			result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.Status, row.Reason, row.AssignedTo, row.AssignedToName, row.LastContractDate))
		}
		return result, nil
	}
	rows, err := r.queries.GetProblematicContracts(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list problematic contracts: %w", err)
	}
	result := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.Status, row.Reason, row.AssignedTo, row.AssignedToName, row.LastContractDate))
	}
	return result, nil
}

func (r *Repository) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error) {
	p := buildParams(filter)
	rows, err := r.queries.ListProblematicContractsExportBatch(ctx, db.ListProblematicContractsExportBatchParams{AfterID: afterID, Status: p.Status, Year: p.Year, RegionIds: p.RegionIds, TradeMethodName: p.TradeMethodName, CustomerSearch: p.CustomerSearch, SupplierSearch: p.SupplierSearch, IDSearch: p.IDSearch, LimitCount: limit})
	if err != nil {
		return nil, fmt.Errorf("list problematic contracts export batch: %w", err)
	}
	result := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.Status, row.Reason, row.AssignedTo, row.AssignedToName, row.LastContractDate))
	}
	return result, nil
}

func (r *Repository) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	p := buildParams(filter)
	n, err := r.queries.CountProblematicContracts(ctx, db.CountProblematicContractsParams{Status: p.Status, Year: p.Year, RegionIds: p.RegionIds, TradeMethodName: p.TradeMethodName, CustomerSearch: p.CustomerSearch, SupplierSearch: p.SupplierSearch, IDSearch: p.IDSearch})
	if err != nil {
		return 0, fmt.Errorf("count problematic contracts: %w", err)
	}
	return n, nil
}
func (r *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	v, e := r.queries.GetAvailableYearsAcceleratedPayments(ctx)
	if e != nil {
		return nil, fmt.Errorf("list available years: %w", e)
	}
	return v, nil
}
func (r *Repository) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	v, e := r.queries.GetAvailableTradeMethodsAcceleratedPayments(ctx)
	if e != nil {
		return nil, fmt.Errorf("list trade methods: %w", e)
	}
	return v, nil
}
func (r *Repository) DeleteResponseCache(ctx context.Context) error {
	return r.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "accelerated_payments")
}
func (r *Repository) Process(ctx context.Context, paymentDays int, sumThreshold float64) (int64, int64, error) {
	row, e := r.queries.ProcessProblematicContracts(ctx, db.ProcessProblematicContractsParams{ContractStatusID: 390, ContractYearTypeID: 1, ContractTypeID: 1, SubjectTypeCustomer: 2, SubjectTypeSupplier: 3, PaymentDays: int32(paymentDays), SumThreshold: sumThreshold})
	if e != nil {
		return 0, 0, fmt.Errorf("process problematic contracts: %w", e)
	}
	return row.DeletedCount, row.UpsertedCount, nil
}
func (r *Repository) Update(ctx context.Context, u common.UpdateRequest) error {
	e := r.queries.UpdateProblematicContract(ctx, db.UpdateProblematicContractParams{Status: int32(u.Status), IndicatorID: u.IndicatorID, Indicator: int32(u.Indicator), Login: u.Login, CreatedAt: pgtype.Timestamptz{Time: u.CreatedAt, Valid: true}, Reason: u.Reason, InProgressStatus: int32(common.InProgress), AssignedTo: u.AssignedTo, InReviewStatus: int32(common.InReview), E2eRunID: contextinfo.E2ERunIDPtr(ctx)})
	if e != nil {
		return fmt.Errorf("update problematic contract: %w", e)
	}
	return nil
}
func (r *Repository) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	v, e := r.queries.GetIndicatorAnalyticsLastUpdatedAt(ctx, "ACCELERATED_PAYMENTS")
	if e != nil {
		return nil, fmt.Errorf("get analytics last updated: %w", e)
	}
	if value := sqlcutil.TimestamptzPtr(v); value != nil {
		return value, nil
	}
	v, e = r.queries.GetAcceleratedPaymentsLastUpdatedAt(ctx)
	if e != nil {
		return nil, fmt.Errorf("get accelerated payments last updated: %w", e)
	}
	return sqlcutil.TimestamptzPtr(v), nil
}

func buildParams(filter export.GetIndicatorFilter) db.GetProblematicContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{"id": "id", "pay_sum": "pay_sum", "customer_bin": "customer_bin", "supplier_bin": "supplier_bin", "status": "status"})
	return db.GetProblematicContractsParams{Status: lo.EmptyableToPtr(filter.Status), Year: lo.EmptyableToPtr(filter.Year), RegionIds: filter.Regions.ToInt32s(), TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod), CustomerSearch: lo.EmptyableToPtr(filter.SearchText.Customer), SupplierSearch: lo.EmptyableToPtr(filter.SearchText.Supplier), IDSearch: lo.EmptyableToPtr(filter.SearchText.ID), SortField: sortField, SortAsc: sortAsc, OffsetCount: filter.Offset, LimitCount: filter.Limit}
}
func mapContract(id int64, number, created, payDate string, paySum float64, actTypes []string, customerBIN, supplierBIN, trade string, status int32, reason, assignedTo, assignedToName *string, last any) analysis.ProblematicContract {
	return analysis.ProblematicContract{ID: id, ContractNumberSys: number, CrDate: created, PayDate: payDate, PaySum: paySum, ActTypes: actTypes, CustomerBIN: customerBIN, SupplierBIN: supplierBIN, FaktTradeName: trade, Status: common.IndicatorStatus(status), Reason: reason, AssignedTo: assignedTo, AssignedToName: assignedToName, LastContractDate: sqlcutil.AnyStringOrNil(last)}
}
