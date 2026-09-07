package companyindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

// Keep national searches on indexed projections. Mixing them with regional
// aggregates in UNION CTEs hides their ordering and uniqueness from the planner.
func (r *Repository) searchQueries(ctx context.Context) Queries {
	if companyHasAllRegions(ctx) {
		return globalCompanySearchQueries{r.queries}
	}
	return r.queries
}

type globalCompanySearchQueries struct{ Queries }

func (q globalCompanySearchQueries) SearchCompaniesByExactBin(ctx context.Context, arg db.SearchCompaniesByExactBinParams) ([]db.SearchCompaniesByExactBinRow, error) {
	rows, err := q.SearchCompaniesByExactBinGlobal(ctx, db.SearchCompaniesByExactBinGlobalParams{
		LowRiskLabel:                      arg.LowRiskLabel,
		HighRiskThreshold:                 arg.HighRiskThreshold,
		HighRiskLabel:                     arg.HighRiskLabel,
		MediumRiskThreshold:               arg.MediumRiskThreshold,
		MediumRiskLabel:                   arg.MediumRiskLabel,
		ExcludeContractSumIncrease:        arg.ExcludeContractSumIncrease,
		ExcludePartnershipIntensity:       arg.ExcludePartnershipIntensity,
		ExcludeAcceleratedPayments:        arg.ExcludeAcceleratedPayments,
		ExcludeSuperDumping:               arg.ExcludeSuperDumping,
		ExcludeMinimalDumping:             arg.ExcludeMinimalDumping,
		ExcludeJointBidders:               arg.ExcludeJointBidders,
		ExcludeAnomalousPrices:            arg.ExcludeAnomalousPrices,
		ExcludeContractFragmentation:      arg.ExcludeContractFragmentation,
		ExcludeSeasonalYearEndSpike:       arg.ExcludeSeasonalYearEndSpike,
		ExcludeDuplicatePlanCosts:         arg.ExcludeDuplicatePlanCosts,
		ExcludeUnitQuantityAnomalies:      arg.ExcludeUnitQuantityAnomalies,
		ExcludeDirectAwardConcentration:   arg.ExcludeDirectAwardConcentration,
		ExcludeRepeatedNeed:               arg.ExcludeRepeatedNeed,
		ExcludeMultiSupplierFragmentation: arg.ExcludeMultiSupplierFragmentation,
		ExcludePaymentWithoutAct:          arg.ExcludePaymentWithoutAct,
		ExcludeSharedSupplierContacts:     arg.ExcludeSharedSupplierContacts,
		ExcludeAnomalousPrepayment:        arg.ExcludeAnomalousPrepayment,
		Bin:                               arg.Bin,
		MinimumSignalCount:                arg.MinimumSignalCount,
		OffsetCount:                       arg.OffsetCount,
		LimitCount:                        arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.SearchCompaniesByExactBinRow, len(rows))
	for i, row := range rows {
		result[i] = db.SearchCompaniesByExactBinRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) SearchCompaniesByBinPrefix(ctx context.Context, arg db.SearchCompaniesByBinPrefixParams) ([]db.SearchCompaniesByBinPrefixRow, error) {
	rows, err := q.SearchCompaniesByBinPrefixGlobal(ctx, db.SearchCompaniesByBinPrefixGlobalParams{
		LowRiskLabel:                      arg.LowRiskLabel,
		SortBy:                            arg.SortBy,
		BinPrefix:                         arg.BinPrefix,
		HighRiskThreshold:                 arg.HighRiskThreshold,
		HighRiskLabel:                     arg.HighRiskLabel,
		MediumRiskThreshold:               arg.MediumRiskThreshold,
		MediumRiskLabel:                   arg.MediumRiskLabel,
		ExcludeContractSumIncrease:        arg.ExcludeContractSumIncrease,
		ExcludePartnershipIntensity:       arg.ExcludePartnershipIntensity,
		ExcludeAcceleratedPayments:        arg.ExcludeAcceleratedPayments,
		ExcludeSuperDumping:               arg.ExcludeSuperDumping,
		ExcludeMinimalDumping:             arg.ExcludeMinimalDumping,
		ExcludeJointBidders:               arg.ExcludeJointBidders,
		ExcludeAnomalousPrices:            arg.ExcludeAnomalousPrices,
		ExcludeContractFragmentation:      arg.ExcludeContractFragmentation,
		ExcludeSeasonalYearEndSpike:       arg.ExcludeSeasonalYearEndSpike,
		ExcludeDuplicatePlanCosts:         arg.ExcludeDuplicatePlanCosts,
		ExcludeUnitQuantityAnomalies:      arg.ExcludeUnitQuantityAnomalies,
		ExcludeDirectAwardConcentration:   arg.ExcludeDirectAwardConcentration,
		ExcludeRepeatedNeed:               arg.ExcludeRepeatedNeed,
		ExcludeMultiSupplierFragmentation: arg.ExcludeMultiSupplierFragmentation,
		ExcludePaymentWithoutAct:          arg.ExcludePaymentWithoutAct,
		ExcludeSharedSupplierContacts:     arg.ExcludeSharedSupplierContacts,
		ExcludeAnomalousPrepayment:        arg.ExcludeAnomalousPrepayment,
		MinimumSignalCount:                arg.MinimumSignalCount,
		OffsetCount:                       arg.OffsetCount,
		LimitCount:                        arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.SearchCompaniesByBinPrefixRow, len(rows))
	for i, row := range rows {
		result[i] = db.SearchCompaniesByBinPrefixRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) SearchCompaniesByName(ctx context.Context, arg db.SearchCompaniesByNameParams) ([]db.SearchCompaniesByNameRow, error) {
	rows, err := q.SearchCompaniesByNameGlobal(ctx, db.SearchCompaniesByNameGlobalParams{
		LowRiskLabel:                      arg.LowRiskLabel,
		SortBy:                            arg.SortBy,
		UseLiteralMatch:                   arg.UseLiteralMatch,
		LikeQuery:                         arg.LikeQuery,
		Query:                             arg.Query,
		HighRiskThreshold:                 arg.HighRiskThreshold,
		HighRiskLabel:                     arg.HighRiskLabel,
		MediumRiskThreshold:               arg.MediumRiskThreshold,
		MediumRiskLabel:                   arg.MediumRiskLabel,
		ExcludeContractSumIncrease:        arg.ExcludeContractSumIncrease,
		ExcludePartnershipIntensity:       arg.ExcludePartnershipIntensity,
		ExcludeAcceleratedPayments:        arg.ExcludeAcceleratedPayments,
		ExcludeSuperDumping:               arg.ExcludeSuperDumping,
		ExcludeMinimalDumping:             arg.ExcludeMinimalDumping,
		ExcludeJointBidders:               arg.ExcludeJointBidders,
		ExcludeAnomalousPrices:            arg.ExcludeAnomalousPrices,
		ExcludeContractFragmentation:      arg.ExcludeContractFragmentation,
		ExcludeSeasonalYearEndSpike:       arg.ExcludeSeasonalYearEndSpike,
		ExcludeDuplicatePlanCosts:         arg.ExcludeDuplicatePlanCosts,
		ExcludeUnitQuantityAnomalies:      arg.ExcludeUnitQuantityAnomalies,
		ExcludeDirectAwardConcentration:   arg.ExcludeDirectAwardConcentration,
		ExcludeRepeatedNeed:               arg.ExcludeRepeatedNeed,
		ExcludeMultiSupplierFragmentation: arg.ExcludeMultiSupplierFragmentation,
		ExcludePaymentWithoutAct:          arg.ExcludePaymentWithoutAct,
		ExcludeSharedSupplierContacts:     arg.ExcludeSharedSupplierContacts,
		ExcludeAnomalousPrepayment:        arg.ExcludeAnomalousPrepayment,
		MinimumSignalCount:                arg.MinimumSignalCount,
		OffsetCount:                       arg.OffsetCount,
		LimitCount:                        arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.SearchCompaniesByNameRow, len(rows))
	for i, row := range rows {
		result[i] = db.SearchCompaniesByNameRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) ListTopCompaniesByCountNoExclusions(ctx context.Context, arg db.ListTopCompaniesByCountNoExclusionsParams) ([]db.ListTopCompaniesByCountNoExclusionsRow, error) {
	rows, err := q.ListTopCompaniesByCountNoExclusionsGlobal(ctx, db.ListTopCompaniesByCountNoExclusionsGlobalParams{
		LowRiskLabel:        arg.LowRiskLabel,
		MinimumSignalCount:  arg.MinimumSignalCount,
		HighRiskThreshold:   arg.HighRiskThreshold,
		HighRiskLabel:       arg.HighRiskLabel,
		MediumRiskThreshold: arg.MediumRiskThreshold,
		MediumRiskLabel:     arg.MediumRiskLabel,
		OffsetCount:         arg.OffsetCount,
		LimitCount:          arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.ListTopCompaniesByCountNoExclusionsRow, len(rows))
	for i, row := range rows {
		result[i] = db.ListTopCompaniesByCountNoExclusionsRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) ListTopCompaniesByCountWithoutContractSumIncrease(ctx context.Context, arg db.ListTopCompaniesByCountWithoutContractSumIncreaseParams) ([]db.ListTopCompaniesByCountWithoutContractSumIncreaseRow, error) {
	rows, err := q.ListTopCompaniesByCountWithoutContractSumIncreaseGlobal(ctx, db.ListTopCompaniesByCountWithoutContractSumIncreaseGlobalParams{
		LowRiskLabel:        arg.LowRiskLabel,
		MinimumSignalCount:  arg.MinimumSignalCount,
		HighRiskThreshold:   arg.HighRiskThreshold,
		HighRiskLabel:       arg.HighRiskLabel,
		MediumRiskThreshold: arg.MediumRiskThreshold,
		MediumRiskLabel:     arg.MediumRiskLabel,
		OffsetCount:         arg.OffsetCount,
		LimitCount:          arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.ListTopCompaniesByCountWithoutContractSumIncreaseRow, len(rows))
	for i, row := range rows {
		result[i] = db.ListTopCompaniesByCountWithoutContractSumIncreaseRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) ListTopCompaniesByCount(ctx context.Context, arg db.ListTopCompaniesByCountParams) ([]db.ListTopCompaniesByCountRow, error) {
	rows, err := q.ListTopCompaniesByCountGlobal(ctx, db.ListTopCompaniesByCountGlobalParams{
		HighRiskThreshold:                 arg.HighRiskThreshold,
		HighRiskLabel:                     arg.HighRiskLabel,
		MediumRiskThreshold:               arg.MediumRiskThreshold,
		MediumRiskLabel:                   arg.MediumRiskLabel,
		LowRiskLabel:                      arg.LowRiskLabel,
		ExcludeContractSumIncrease:        arg.ExcludeContractSumIncrease,
		ExcludePartnershipIntensity:       arg.ExcludePartnershipIntensity,
		ExcludeAcceleratedPayments:        arg.ExcludeAcceleratedPayments,
		ExcludeSuperDumping:               arg.ExcludeSuperDumping,
		ExcludeMinimalDumping:             arg.ExcludeMinimalDumping,
		ExcludeJointBidders:               arg.ExcludeJointBidders,
		ExcludeAnomalousPrices:            arg.ExcludeAnomalousPrices,
		ExcludeContractFragmentation:      arg.ExcludeContractFragmentation,
		ExcludeSeasonalYearEndSpike:       arg.ExcludeSeasonalYearEndSpike,
		ExcludeDuplicatePlanCosts:         arg.ExcludeDuplicatePlanCosts,
		ExcludeUnitQuantityAnomalies:      arg.ExcludeUnitQuantityAnomalies,
		ExcludeDirectAwardConcentration:   arg.ExcludeDirectAwardConcentration,
		ExcludeRepeatedNeed:               arg.ExcludeRepeatedNeed,
		ExcludeMultiSupplierFragmentation: arg.ExcludeMultiSupplierFragmentation,
		ExcludePaymentWithoutAct:          arg.ExcludePaymentWithoutAct,
		ExcludeSharedSupplierContacts:     arg.ExcludeSharedSupplierContacts,
		ExcludeAnomalousPrepayment:        arg.ExcludeAnomalousPrepayment,
		MinimumSignalCount:                arg.MinimumSignalCount,
		OffsetCount:                       arg.OffsetCount,
		LimitCount:                        arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.ListTopCompaniesByCountRow, len(rows))
	for i, row := range rows {
		result[i] = db.ListTopCompaniesByCountRow(row)
	}
	return result, nil
}

func (q globalCompanySearchQueries) ListTopCompaniesByRisk(ctx context.Context, arg db.ListTopCompaniesByRiskParams) ([]db.ListTopCompaniesByRiskRow, error) {
	rows, err := q.ListTopCompaniesByRiskGlobal(ctx, db.ListTopCompaniesByRiskGlobalParams{
		HighRiskThreshold:                 arg.HighRiskThreshold,
		HighRiskLabel:                     arg.HighRiskLabel,
		MediumRiskThreshold:               arg.MediumRiskThreshold,
		MediumRiskLabel:                   arg.MediumRiskLabel,
		LowRiskLabel:                      arg.LowRiskLabel,
		ExcludeContractSumIncrease:        arg.ExcludeContractSumIncrease,
		ExcludePartnershipIntensity:       arg.ExcludePartnershipIntensity,
		ExcludeAcceleratedPayments:        arg.ExcludeAcceleratedPayments,
		ExcludeSuperDumping:               arg.ExcludeSuperDumping,
		ExcludeMinimalDumping:             arg.ExcludeMinimalDumping,
		ExcludeJointBidders:               arg.ExcludeJointBidders,
		ExcludeAnomalousPrices:            arg.ExcludeAnomalousPrices,
		ExcludeContractFragmentation:      arg.ExcludeContractFragmentation,
		ExcludeSeasonalYearEndSpike:       arg.ExcludeSeasonalYearEndSpike,
		ExcludeDuplicatePlanCosts:         arg.ExcludeDuplicatePlanCosts,
		ExcludeUnitQuantityAnomalies:      arg.ExcludeUnitQuantityAnomalies,
		ExcludeDirectAwardConcentration:   arg.ExcludeDirectAwardConcentration,
		ExcludeRepeatedNeed:               arg.ExcludeRepeatedNeed,
		ExcludeMultiSupplierFragmentation: arg.ExcludeMultiSupplierFragmentation,
		ExcludePaymentWithoutAct:          arg.ExcludePaymentWithoutAct,
		ExcludeSharedSupplierContacts:     arg.ExcludeSharedSupplierContacts,
		ExcludeAnomalousPrepayment:        arg.ExcludeAnomalousPrepayment,
		MinimumSignalCount:                arg.MinimumSignalCount,
		OffsetCount:                       arg.OffsetCount,
		LimitCount:                        arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]db.ListTopCompaniesByRiskRow, len(rows))
	for i, row := range rows {
		result[i] = db.ListTopCompaniesByRiskRow(row)
	}
	return result, nil
}
