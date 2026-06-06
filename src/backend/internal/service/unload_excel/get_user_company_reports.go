package unload_excel

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	pbcompany "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Service) GetUserCompanyReports(
	ctx context.Context,
	login string,
) ([]*pbcompany.MyCompanyReport, error) {
	const op = "unload_excel.Service.GetUserCompanyReports"

	if s.companyReportRepo == nil || s.companyReportStorage == nil {
		return nil, nil
	}

	rows, err := s.companyReportRepo.ListUserReports(ctx, login)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	reports := make([]*pbcompany.MyCompanyReport, 0, len(rows))
	for _, row := range rows {
		url, urlErr := s.companyReportStorage.GetPermanentFileURL(row.Bucket, row.ObjectKey)
		if urlErr != nil {
			continue
		}

		companyName := ""
		if s.companyInfoRepo != nil {
			company, companyErr := s.companyInfoRepo.GetCompanyByBIN(ctx, row.BIN)
			if companyErr == nil && company != nil {
				companyName = company.NameRu
			}
		}

		var indicatorCounts *pbcompany.IndicatorCounts
		if s.companySummaryRepo != nil {
			summary, summaryErr := s.companySummaryRepo.GetCompanyIndicatorsSummary(
				ctx,
				row.BIN,
				0,
			)
			if summaryErr == nil && summary != nil {
				indicatorCounts = &pbcompany.IndicatorCounts{
					ContractSumIncrease:   summary.ContractDiffCount,
					PartnershipIntensity:  summary.CustomerSupplierPairCount,
					AcceleratedPayments:   summary.ProblematicContractsCount,
					SuperDumping:          summary.DumpingContractsCount,
					MinimalDumping:        summary.MinimalDumpingContractsCount,
					JointBidders:          summary.FrequentCobiddersCount,
					AnomalousPrices:       summary.AnomalousPricesCount,
					ContractFragmentation: summary.ContractFragmentationCount,
				}
			}
		}

		reports = append(reports, &pbcompany.MyCompanyReport{
			Id:              row.ID,
			Bin:             row.BIN,
			ReportDate:      timestamppb.New(row.ReportDate),
			IndicatorsScope: row.IndicatorsScope,
			Url:             appendCreatedAtUnix(url, row.CreatedAt),
			CreatedAt:       timestamppb.New(row.CreatedAt),
			CompanyName:     companyName,
			IndicatorCounts: indicatorCounts,
		})
	}

	return reports, nil
}

func appendCreatedAtUnix(rawURL string, createdAt time.Time) string {
	if rawURL == "" || createdAt.IsZero() {
		return rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	query := parsed.Query()
	query.Set("v", strconv.FormatInt(createdAt.Unix(), 10))
	parsed.RawQuery = query.Encode()

	return parsed.String()
}
