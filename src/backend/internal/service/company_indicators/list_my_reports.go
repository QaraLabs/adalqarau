package companyindicators

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

func (s *Service) ListMyCompanyReports(ctx context.Context) ([]companyindicatorsmodel.UserReportResult, error) {
	if s.reportCacheRepo == nil || s.reportStorage == nil || s.customerSupplierRepo == nil {
		return []companyindicatorsmodel.UserReportResult{}, nil
	}
	info, err := authctx.GetContextInfo(ctx)
	if err != nil || strings.TrimSpace(info.Username) == "" {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserNotAuthenticated)
	}
	rows, err := s.reportCacheRepo.ListUserReports(ctx, info.Username)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("list my company reports: %w", err), apperror.ReasonReportListFailed)
	}
	rows = slices.DeleteFunc(rows, func(row companyindicatorsmodel.UserReport) bool {
		return !row.CanAccessRegions(info.Regions)
	})
	if len(rows) == 0 {
		return []companyindicatorsmodel.UserReportResult{}, nil
	}

	bins := uniqueReportBINs(rows)
	var (
		companies   map[string]*company.Company
		countsMu    sync.Mutex
		countsByBIN = make(map[string]companyindicatorsmodel.IndicatorCounts, len(bins))
	)
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	g.Go(func() error {
		loaded, loadErr := s.customerSupplierRepo.GetCompaniesByBINs(gctx, bins)
		if loadErr != nil {
			return apperror.Internal(fmt.Errorf("load companies: %w", loadErr), apperror.ReasonReportListFailed)
		}
		companies = loaded
		return nil
	})
	for _, bin := range bins {
		g.Go(func() error {
			summary, summaryErr := s.repo.GetCompanyIndicatorsSummary(gctx, bin, 0)
			if summaryErr != nil {
				return apperror.Internal(fmt.Errorf("load indicator summary: %w", summaryErr), apperror.ReasonReportListFailed)
			}
			counts := reportIndicatorCounts(summary)
			countsMu.Lock()
			countsByBIN[bin] = counts
			countsMu.Unlock()
			return nil
		})
	}
	if err = g.Wait(); err != nil {
		return nil, err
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
					s.logger.WarnContext(ctx, "Failed to generate URL for user report", logging.WithError(err), logging.WithSafeString("bin", row.BIN))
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
		}
	}
	return counts
}
