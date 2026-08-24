package riskindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CanAccessIndicator(ctx context.Context, arg db.CanAccessIndicatorParams) (bool, error)
	CheckIndicatorAccessFlags(ctx context.Context, roleIDs []int32) ([]db.CheckIndicatorAccessFlagsRow, error)
	CountDuplicatePlanCosts(ctx context.Context, arg db.CountDuplicatePlanCostsParams) (int64, error)
	CountSeasonalYearEndSpikes(ctx context.Context, arg db.CountSeasonalYearEndSpikesParams) (int64, error)
	CountUnitQuantityAnomalies(ctx context.Context, arg db.CountUnitQuantityAnomaliesParams) (int64, error)
	CountUnitQuantityAnomalyComparison(ctx context.Context, arg db.CountUnitQuantityAnomalyComparisonParams) (int64, error)
	GetDuplicatePlanCostsLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetAnomalousPrepaymentLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetDirectAwardConcentrationLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetMultiSupplierFragmentationLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetRepeatedNeedLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetPaymentWithoutActLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetSharedSupplierContactsLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetSeasonalYearEndSpikeLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetUnitQuantityAnomaliesLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetUnitQuantityAnomalyForComparison(ctx context.Context, arg db.GetUnitQuantityAnomalyForComparisonParams) (db.GetUnitQuantityAnomalyForComparisonRow, error)
	ListDuplicatePlanCostYears(ctx context.Context) ([]int32, error)
	ListDuplicatePlanCosts(ctx context.Context, arg db.ListDuplicatePlanCostsParams) ([]db.ListDuplicatePlanCostsRow, error)
	ListIndicatorAccessFlags(ctx context.Context) ([]db.IndicatorAccessFlag, error)
	ListAnomalousPrepaymentSignals(ctx context.Context, arg db.ListAnomalousPrepaymentSignalsParams) (db.ListAnomalousPrepaymentSignalsRow, error)
	ListDirectAwardConcentrationSignals(ctx context.Context, arg db.ListDirectAwardConcentrationSignalsParams) (db.ListDirectAwardConcentrationSignalsRow, error)
	ListMultiSupplierFragmentationSignals(ctx context.Context, arg db.ListMultiSupplierFragmentationSignalsParams) (db.ListMultiSupplierFragmentationSignalsRow, error)
	ListPaymentWithoutActSignals(ctx context.Context, arg db.ListPaymentWithoutActSignalsParams) (db.ListPaymentWithoutActSignalsRow, error)
	ListRepeatedNeedSignals(ctx context.Context, arg db.ListRepeatedNeedSignalsParams) (db.ListRepeatedNeedSignalsRow, error)
	ListRiskIndicatorTradeMethods(ctx context.Context, indicator string) ([]string, error)
	ListRoadmapSignalYears(ctx context.Context, indicator string) ([]int32, error)
	ListSharedSupplierContactSignals(ctx context.Context, arg db.ListSharedSupplierContactSignalsParams) (db.ListSharedSupplierContactSignalsRow, error)
	ListSeasonalYearEndSpikeYears(ctx context.Context) ([]int32, error)
	ListSeasonalYearEndSpikes(ctx context.Context, arg db.ListSeasonalYearEndSpikesParams) ([]db.ListSeasonalYearEndSpikesRow, error)
	ListUnitQuantityAnomalies(ctx context.Context, arg db.ListUnitQuantityAnomaliesParams) ([]db.ListUnitQuantityAnomaliesRow, error)
	ListUnitQuantityAnomalyComparison(ctx context.Context, arg db.ListUnitQuantityAnomalyComparisonParams) ([]db.ListUnitQuantityAnomalyComparisonRow, error)
	ListUnitQuantityAnomalyYears(ctx context.Context) ([]int32, error)
	ProcessDuplicatePlanCosts(ctx context.Context, minDuplicateCount int32) (db.ProcessDuplicatePlanCostsRow, error)
	ProcessAnomalousPrepayments(ctx context.Context, arg db.ProcessAnomalousPrepaymentsParams) (db.ProcessAnomalousPrepaymentsRow, error)
	ProcessDirectAwardConcentration(ctx context.Context, directAwardMethods []string) (db.ProcessDirectAwardConcentrationRow, error)
	ProcessMultiSupplierFragmentation(ctx context.Context, arg db.ProcessMultiSupplierFragmentationParams) (db.ProcessMultiSupplierFragmentationRow, error)
	ProcessPaymentWithoutAct(ctx context.Context, arg db.ProcessPaymentWithoutActParams) (db.ProcessPaymentWithoutActRow, error)
	ProcessRepeatedNeeds(ctx context.Context) (db.ProcessRepeatedNeedsRow, error)
	ProcessSeasonalYearEndSpike(ctx context.Context, arg db.ProcessSeasonalYearEndSpikeParams) (db.ProcessSeasonalYearEndSpikeRow, error)
	ProcessSharedSupplierContacts(ctx context.Context) (db.ProcessSharedSupplierContactsRow, error)
	ProcessUnitQuantityAnomalies(ctx context.Context, arg db.ProcessUnitQuantityAnomaliesParams) (db.ProcessUnitQuantityAnomaliesRow, error)
}
