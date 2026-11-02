package companyindicators

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (s *Service) ListMyCompanyReports(ctx context.Context) ([]companyindicatorsmodel.UserReportResult, error) {
	const op = "company_indicators.Service.ListMyCompanyReports"
	if s.reportCacheRepo == nil || s.reportStorage == nil || s.customerSupplierRepo == nil {
		return []companyindicatorsmodel.UserReportResult{}, nil
	}
	info, err := contextinfo.GetContextInfo(ctx)
	if err != nil || strings.TrimSpace(info.Username) == "" {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserNotAuthenticated)
	}
	rows, err := s.reportCacheRepo.ListUserReports(ctx, info.Username)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("%s: %w", op, err), apperror.ReasonReportListFailed)
	}
	rows = slices.DeleteFunc(rows, func(row companyindicatorsmodel.UserReport) bool {
		return !row.CanAccessRegions(info.Regions)
	})
	if len(rows) == 0 {
		return []companyindicatorsmodel.UserReportResult{}, nil
	}

	bins := uniqueReportBINs(rows)
	companies, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, bins)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("%s: load companies: %w", op, err), apperror.ReasonReportListFailed)
	}

	countsByBIN := make(map[string]companyindicatorsmodel.IndicatorCounts, len(bins))
	for _, bin := range bins {
		summary, summaryErr := s.repo.GetCompanyIndicatorsSummary(ctx, bin, 0)
		if summaryErr != nil {
			return nil, apperror.Internal(fmt.Errorf("%s: load indicator summary for %s: %w", op, bin, summaryErr), apperror.ReasonReportListFailed)
		}
		countsByBIN[bin] = reportIndicatorCounts(summary)
	}

	now := time.Now()
	if s.now != nil {
		now = s.now()
	}
	reports := make([]companyindicatorsmodel.UserReportResult, 0, len(rows))
	for _, row := range rows {
		url := ""
		if row.ExpiresAt != nil {
			expires := min(row.ExpiresAt.Sub(now), CompanyReportDownloadURLTTL)
			if expires > 0 {
				url, err = s.reportStorage.PresignFileDownload(ctx, row.Bucket, row.ObjectKey, expires)
				if err != nil {
					s.logger.WarnContext(ctx, "Failed to generate URL for user report", logging.WithError(err), logging.WithSafeString("bin", row.BIN), logging.WithOperation(op))
					url = ""
				}
			}
		}

		companyName := ""
		if company := companies[row.BIN]; company != nil {
			companyName = company.NameRu
			if companyName == "" {
				companyName = company.FullNameRu
			}
		}
		reports = append(reports, companyindicatorsmodel.UserReportResult{
			ID: row.ID, BIN: row.BIN, ReportDate: row.ReportDate,
			IndicatorsScope: row.IndicatorsScope, URL: url, CreatedAt: row.CreatedAt,
			CompanyName: companyName, IndicatorCounts: countsByBIN[row.BIN],
		})
	}
	return reports, nil
}

func uniqueReportBINs(rows []companyindicatorsmodel.UserReport) []string {
	seen := make(map[string]struct{}, len(rows))
	bins := make([]string, 0, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.BIN]; ok {
			continue
		}
		seen[row.BIN] = struct{}{}
		bins = append(bins, row.BIN)
	}
	return bins
}

func reportIndicatorCounts(summary *companyindicatorsmodel.IndicatorSummary) companyindicatorsmodel.IndicatorCounts {
	if summary == nil {
		return companyindicatorsmodel.IndicatorCounts{}
	}
	counts := companyindicatorsmodel.IndicatorCounts{
		ContractSumIncrease: summary.ContractDiffCount, PartnershipIntensity: summary.CustomerSupplierPairCount,
		AcceleratedPayments: summary.ProblematicContractsCount, SuperDumping: summary.DumpingContractsCount,
		MinimalDumping: summary.MinimalDumpingContractsCount, JointBidders: summary.FrequentCobiddersCount,
		AnomalousPrices: summary.AnomalousPricesCount, ContractFragmentation: summary.ContractFragmentationCount,
		SeasonalYearEndSpike: summary.SeasonalYearEndSpikeCount, DuplicatePlanCosts: summary.DuplicatePlanCostsCount,
		UnitQuantityAnomalies: summary.UnitQuantityAnomaliesCount,
	}
	for _, stat := range summary.IndicatorStats {
		switch stat.IndicatorType {
		case companyindicatorsmodel.IndicatorDirectAwardConcentration:
			counts.DirectAwardConcentration = stat.TotalCount
		case companyindicatorsmodel.IndicatorRepeatedNeed:
			counts.RepeatedNeed = stat.TotalCount
		case companyindicatorsmodel.IndicatorMultiSupplierFragmentation:
			counts.MultiSupplierFragmentation = stat.TotalCount
		case companyindicatorsmodel.IndicatorPaymentWithoutAct:
			counts.PaymentWithoutAct = stat.TotalCount
		case companyindicatorsmodel.IndicatorSharedSupplierContacts:
			counts.SharedSupplierContacts = stat.TotalCount
		case companyindicatorsmodel.IndicatorAnomalousPrepayment:
			counts.AnomalousPrepayment = stat.TotalCount
		}
	}
	return counts
}
