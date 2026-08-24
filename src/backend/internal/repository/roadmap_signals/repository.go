package roadmapsignals

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	years, err := r.queries.ListRoadmapSignalYears(ctx, indicator)
	if err != nil {
		return nil, fmt.Errorf("list %s years: %w", indicator, err)
	}
	return years, nil
}

func (r *Repository) List(
	ctx context.Context,
	indicator string,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapSignal, int64, error) {
	args := listArgs{
		yearIDs: f.Years, regionIDs: f.RegionIDs, tradeMethodNames: f.TradeMethods,
		truCode: f.TruCode, customerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		supplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), idSearch: f.IDSearch,
		contractIDSearch: f.ContractID, monthIDs: f.Months, tenderIDSearch: f.TenderID,
		sortField: f.SortField, sortAsc: f.SortAsc,
		limitCount: int64(f.Limit), offsetCount: int64(f.Offset),
	}
	row, err := r.list(ctx, indicator, args)
	if err != nil {
		return nil, 0, fmt.Errorf("list roadmap signals: %w", err)
	}
	var signals []indicatormodel.RoadmapSignal
	if decodeErr := json.Unmarshal([]byte(row.Signals), &signals); decodeErr != nil {
		return nil, 0, fmt.Errorf("decode roadmap signals: %w", decodeErr)
	}
	return signals, row.TotalCount, nil
}

func (r *Repository) ListExport(
	ctx context.Context,
	indicator string,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapExportRow, error) {
	rows, _, err := r.List(ctx, indicator, f)
	if err != nil {
		return nil, fmt.Errorf("list roadmap indicator export: %w", err)
	}
	items := make([]indicatormodel.RoadmapExportRow, 0, len(rows))
	for _, row := range rows {
		evidence, marshalErr := json.Marshal(row)
		if marshalErr != nil {
			return nil, fmt.Errorf("encode roadmap export row: %w", marshalErr)
		}
		var customerBIN string
		if row.Customer != nil {
			customerBIN = row.Customer.BIN
		}
		supplierBINs := make([]string, 0, len(row.Suppliers))
		for _, supplier := range row.Suppliers {
			supplierBINs = append(supplierBINs, supplier.BIN)
		}
		items = append(items, indicatormodel.RoadmapExportRow{
			ID: row.ID, EvidenceKey: fmt.Sprintf("%s:%d", indicator, row.ID),
			Evidence: string(evidence), CustomerBIN: customerBIN,
			SupplierBIN: strings.Join(supplierBINs, ", "), Year: row.Year,
			RegionID: row.RegionID,
		})
	}
	return items, nil
}

type listArgs struct {
	yearIDs, regionIDs, monthIDs               []int32
	tradeMethodNames                           []string
	truCode, customerSearch, supplierSearch    *string
	idSearch, contractIDSearch, tenderIDSearch *string
	sortField                                  *string
	sortAsc                                    *bool
	limitCount, offsetCount                    int64
}

type listRow struct {
	Signals    string
	TotalCount int64
}

func (r *Repository) list(
	ctx context.Context,
	indicator string,
	a listArgs,
) (listRow, error) {
	base := db.ListDirectAwardConcentrationSignalsParams{
		YearIds: a.yearIDs, RegionIds: a.regionIDs, TradeMethodNames: a.tradeMethodNames,
		TruCode: a.truCode, CustomerSearch: a.customerSearch, SupplierSearch: a.supplierSearch,
		IDSearch: a.idSearch, ContractIDSearch: a.contractIDSearch, MonthIds: a.monthIDs,
		TenderIDSearch: a.tenderIDSearch, SortField: a.sortField, SortAsc: a.sortAsc,
		LimitCount: a.limitCount, OffsetCount: a.offsetCount,
	}
	switch indicator {
	case indicatormodel.KeyDirectAwardConcentration:
		row, err := r.queries.ListDirectAwardConcentrationSignals(ctx, base)
		return listRow(row), err
	case indicatormodel.KeyRepeatedNeed:
		row, err := r.queries.ListRepeatedNeedSignals(ctx, db.ListRepeatedNeedSignalsParams(base))
		return listRow(row), err
	case indicatormodel.KeyPaymentWithoutAct:
		row, err := r.queries.ListPaymentWithoutActSignals(ctx, db.ListPaymentWithoutActSignalsParams(base))
		return listRow(row), err
	case indicatormodel.KeyAnomalousPrepayment:
		row, err := r.queries.ListAnomalousPrepaymentSignals(ctx, db.ListAnomalousPrepaymentSignalsParams(base))
		return listRow(row), err
	case indicatormodel.KeyMultiSupplierFragmentation:
		row, err := r.queries.ListMultiSupplierFragmentationSignals(
			ctx,
			db.ListMultiSupplierFragmentationSignalsParams{
				SupplierSearch: base.SupplierSearch, YearIds: base.YearIds,
				RegionIds: base.RegionIds, TradeMethodNames: base.TradeMethodNames,
				TruCode: base.TruCode, CustomerSearch: base.CustomerSearch,
				IDSearch: base.IDSearch, ContractIDSearch: base.ContractIDSearch,
				MonthIds: base.MonthIds, TenderIDSearch: base.TenderIDSearch,
				SortField: base.SortField, SortAsc: base.SortAsc,
				LimitCount: base.LimitCount, OffsetCount: base.OffsetCount,
			},
		)
		return listRow(row), err
	case indicatormodel.KeySharedSupplierContacts:
		row, err := r.queries.ListSharedSupplierContactSignals(
			ctx,
			db.ListSharedSupplierContactSignalsParams{
				YearIds: base.YearIds, RegionIds: base.RegionIds, TruCode: base.TruCode,
				CustomerSearch: base.CustomerSearch, SupplierSearch: base.SupplierSearch,
				IDSearch: base.IDSearch, ContractIDSearch: base.ContractIDSearch,
				TradeMethodNames: base.TradeMethodNames, MonthIds: base.MonthIds,
				TenderIDSearch: base.TenderIDSearch, SortField: base.SortField,
				SortAsc: base.SortAsc, LimitCount: base.LimitCount,
				OffsetCount: base.OffsetCount,
			},
		)
		return listRow(row), err
	default:
		return listRow{}, fmt.Errorf("unsupported roadmap indicator %q", indicator)
	}
}

func (r *Repository) ProcessDirectAwardConcentration(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessDirectAwardConcentration(ctx, indicatormodel.DirectAwardTradeMethods())
	if err != nil {
		return 0, fmt.Errorf("process direct-award concentration: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessRepeatedNeeds(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessRepeatedNeeds(ctx)
	if err != nil {
		return 0, fmt.Errorf("process repeated needs: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessMultiSupplierFragmentation(
	ctx context.Context,
	input indicatormodel.MultiSupplierFragmentationProcessInput,
) (int32, error) {
	row, err := r.queries.ProcessMultiSupplierFragmentation(
		ctx,
		db.ProcessMultiSupplierFragmentationParams{
			TradeNames: indicatormodel.DirectAwardTradeMethods(), MinSum: input.MinSum,
			MaxSum: input.MaxSum,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("process multi-supplier fragmentation: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessPaymentWithoutAct(
	ctx context.Context,
	input indicatormodel.PaymentWithoutActProcessInput,
) (int32, error) {
	row, err := r.queries.ProcessPaymentWithoutAct(ctx, db.ProcessPaymentWithoutActParams{
		MinCellContracts: input.MinCellContracts, ActCoverageThreshold: input.ActCoverageThreshold,
		MinimumContractSum: input.MinimumContractSum, EarlyPaymentDays: input.EarlyPaymentDays,
		PaidShareThreshold: input.PaidShareThreshold,
	})
	if err != nil {
		return 0, fmt.Errorf("process payments without acts: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessSharedSupplierContacts(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessSharedSupplierContacts(ctx)
	if err != nil {
		return 0, fmt.Errorf("process shared supplier contacts: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessAnomalousPrepayments(
	ctx context.Context,
	input indicatormodel.AnomalousPrepaymentProcessInput,
) (int32, error) {
	row, err := r.queries.ProcessAnomalousPrepayments(ctx, db.ProcessAnomalousPrepaymentsParams{
		MinGroupSize: input.MinGroupSize, MinimumPrepayment: input.MinimumPrepayment,
		EarlyPaymentDays:       input.EarlyPaymentDays,
		MinimumRobustDeviation: input.MinimumRobustDeviation,
	})
	if err != nil {
		return 0, fmt.Errorf("process anomalous prepayments: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	var value pgtype.Timestamptz
	var err error
	switch indicator {
	case indicatormodel.KeyDirectAwardConcentration:
		value, err = r.queries.GetDirectAwardConcentrationLastUpdated(ctx)
	case indicatormodel.KeyRepeatedNeed:
		value, err = r.queries.GetRepeatedNeedLastUpdated(ctx)
	case indicatormodel.KeyMultiSupplierFragmentation:
		value, err = r.queries.GetMultiSupplierFragmentationLastUpdated(ctx)
	case indicatormodel.KeyPaymentWithoutAct:
		value, err = r.queries.GetPaymentWithoutActLastUpdated(ctx)
	case indicatormodel.KeySharedSupplierContacts:
		value, err = r.queries.GetSharedSupplierContactsLastUpdated(ctx)
	case indicatormodel.KeyAnomalousPrepayment:
		value, err = r.queries.GetAnomalousPrepaymentLastUpdated(ctx)
	default:
		return nil, fmt.Errorf("unsupported roadmap indicator %q", indicator)
	}
	if err != nil {
		return nil, fmt.Errorf("get %s last updated: %w", indicator, err)
	}
	return sqlcutil.TimestamptzPtr(value), nil
}

func riskSearch(bin, name *string) *string {
	if bin != nil && *bin != "" {
		return bin
	}
	return name
}
