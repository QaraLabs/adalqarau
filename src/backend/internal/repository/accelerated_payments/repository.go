package acceleratedpayments

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/jackc/pgx/v5/pgtype"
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
}

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) List(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error) {
	params := buildParams(filter)
	if filter.IsFetchAll {
		rows, err := r.queries.GetProblematicContractsAll(ctx, db.GetProblematicContractsAllParams{
			YearIds: params.YearIds, MonthIds: params.MonthIds, RegionIds: params.RegionIds, TradeMethodNames: params.TradeMethodNames,
			CustomerSearch: params.CustomerSearch, CustomerBinSearch: params.CustomerBinSearch,
			SupplierSearch: params.SupplierSearch, SupplierBinSearch: params.SupplierBinSearch, IDSearch: params.IDSearch,
			TenderIDSearch: params.TenderIDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("list all problematic contracts: %w", err)
		}
		result := make([]analysis.ProblematicContract, 0, len(rows))
		for _, row := range rows {
			result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.LastContractDate))
		}
		return result, nil
	}
	rows, err := r.queries.GetProblematicContracts(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list problematic contracts: %w", err)
	}
	result := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.LastContractDate))
	}
	return result, nil
}

func (r *Repository) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error) {
	p := buildParams(filter)
	rows, err := r.queries.ListProblematicContractsExportBatch(ctx, db.ListProblematicContractsExportBatchParams{AfterID: afterID, YearIds: p.YearIds, MonthIds: p.MonthIds, RegionIds: p.RegionIds, TradeMethodNames: p.TradeMethodNames, CustomerSearch: p.CustomerSearch, CustomerBinSearch: p.CustomerBinSearch, SupplierSearch: p.SupplierSearch, SupplierBinSearch: p.SupplierBinSearch, IDSearch: p.IDSearch, TenderIDSearch: p.TenderIDSearch, LimitCount: limit})
	if err != nil {
		return nil, fmt.Errorf("list problematic contracts export batch: %w", err)
	}
	result := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapContract(row.ID, row.ContractNumberSys, row.PcCrdate, row.PcPayDate, row.PaySum, row.ActTypes, row.CustomerBin, row.SupplierBin, row.FaktTradeName, row.LastContractDate))
	}
	return result, nil
}

func (r *Repository) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	p := buildParams(filter)
	n, err := r.queries.CountProblematicContracts(ctx, db.CountProblematicContractsParams{YearIds: p.YearIds, MonthIds: p.MonthIds, RegionIds: p.RegionIds, TradeMethodNames: p.TradeMethodNames, CustomerSearch: p.CustomerSearch, CustomerBinSearch: p.CustomerBinSearch, SupplierSearch: p.SupplierSearch, SupplierBinSearch: p.SupplierBinSearch, IDSearch: p.IDSearch, TenderIDSearch: p.TenderIDSearch})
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
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id": "id", "contract_number_sys": "contract_number_sys", "crdate": "crdate",
		"pay_date": "pay_date", "pay_sum": "pay_sum", "customer_bin": "customer_bin", "supplier_bin": "supplier_bin",
	})
	years := append([]int32{}, filter.Years...)
	tradeMethods := append([]string{}, filter.TradeMethods...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	return db.GetProblematicContractsParams{YearIds: years, MonthIds: append([]int32{}, filter.Months...), RegionIds: append([]int32{}, filter.Regions.ToInt32s()...), TradeMethodNames: tradeMethods, CustomerSearch: optionalSearch(filter.SearchText.Customer), CustomerBinSearch: optionalSearch(filter.SearchText.CustomerBIN), SupplierSearch: optionalSearch(filter.SearchText.Supplier), SupplierBinSearch: optionalSearch(filter.SearchText.SupplierBIN), IDSearch: optionalSearch(filter.SearchText.ContractID, filter.SearchText.ID), TenderIDSearch: optionalSearch(filter.SearchText.TenderID), SortField: sortField, SortAsc: sortAsc, OffsetCount: filter.Offset, LimitCount: filter.Limit}
}
func optionalSearch(values ...string) *string {
	for _, value := range values {
		if value != "" {
			return &value
		}
	}
	return nil
}
func mapContract(id int64, number, created, payDate string, paySum float64, actTypes []string, customerBIN, supplierBIN, trade string, last any) analysis.ProblematicContract {
	return analysis.ProblematicContract{ID: id, ContractNumberSys: number, CrDate: created, PayDate: payDate, PaySum: paySum, ActTypes: actTypes, CustomerBIN: customerBIN, SupplierBIN: supplierBIN, FaktTradeName: trade, LastContractDate: sqlcutil.AnyStringOrNil(last)}
}
