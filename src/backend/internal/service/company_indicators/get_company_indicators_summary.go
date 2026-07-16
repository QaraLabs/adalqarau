package companyindicators

import (
	"context"
	"fmt"

	modelcompanyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *pb.GetCompanyIndicatorsSummaryRequest,
) (*pb.GetCompanyIndicatorsSummaryResponse, error) {
	const op = "company_indicators.Service.GetCompanyIndicatorsSummary"

	// Validate BIN
	if req.GetBin() == "" {
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	if req.Year == nil || req.GetYear() <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год")
	}
	year := req.GetYear()

	companyInfo, ok := s.cachedCompanyInfo(req.GetBin())
	if context_info.IsE2E(ctx) {
		ok = false
	}
	if !ok {
		var err error
		companyInfo, err = s.customerSupplierRepo.GetCompanyByBIN(ctx, req.GetBin())
		if err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				op,
				human_error.NotFound(err, "Не удалось получить информацию о компании"),
			)
		}
		s.cacheCompanyInfo(companyInfo)
	}

	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, req.GetBin(), year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			human_error.Internal(err, "Не удалось получить сводку по компании"),
		)
	}

	riskSummary, err := s.repo.GetCompanyRiskSummary(ctx, req.GetBin(), year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			human_error.Internal(err, "Не удалось получить индекс риска компании"),
		)
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if context_info.IsE2E(ctx) {
		ok = false
	}
	if !ok {
		lastUpdated, _ = s.repo.GetLastUpdatedAt(ctx)
	}

	return &pb.GetCompanyIndicatorsSummaryResponse{
		Company: &pb.CompanyInfo{
			Bin:        companyInfo.BIN,
			Name:       companyInfo.NameRu,
			FullName:   companyInfo.FullNameRu,
			NameKk:     companyInfo.NameKk,
			FullNameKk: companyInfo.FullNameKk,
			Pid:        companyInfo.PID,
			RiskScore:  riskSummary.RiskScore,
			RiskLevel:  riskLevelToProto(riskSummary.RiskLevel),
		},
		Summary: &pb.IndicatorSummary{
			TotalCount:                          summary.TotalCount,
			SelectedYearCount:                   summary.SelectedYearCount,
			DumpingContractsCount:               summary.DumpingContractsCount,
			MinimalDumpingContractsCount:        summary.MinimalDumpingContractsCount,
			ContractDiffCount:                   summary.ContractDiffCount,
			ContractFragmentationCount:          summary.ContractFragmentationCount,
			CustomerSupplierPairCount:           summary.CustomerSupplierPairCount,
			ProblematicContractsCount:           summary.ProblematicContractsCount,
			FrequentCobiddersCount:              summary.FrequentCobiddersCount,
			AnomalousPricesCount:                summary.AnomalousPricesCount,
			CustomerSupplierPairYearlyCount:     summary.CustomerSupplierPairYearlyCount,
			FrequentCobiddersPairsCount:         summary.FrequentCobiddersPairsCount,
			FrequentCobiddersTriplesCount:       summary.FrequentCobiddersTriplesCount,
			FrequentCobiddersPairsYearlyCount:   summary.FrequentCobiddersPairsYearlyCount,
			FrequentCobiddersTriplesYearlyCount: summary.FrequentCobiddersTriplesYearlyCount,
			IndicatorStats: buildIndicatorSummaryStatsResponse(
				summary.IndicatorStats,
			),
		},
		LastUpdated: handlers.ToProtoTimestamp(lastUpdated),
		Risk: &pb.CompanyRiskSummary{
			RiskScore:                riskSummary.RiskScore,
			RiskLevel:                riskLevelToProto(riskSummary.RiskLevel),
			SuspiciousContractsCount: riskSummary.SuspiciousContracts,
			HighRiskContractsCount:   riskSummary.HighRiskContracts,
			MediumRiskContractsCount: riskSummary.MediumRiskContracts,
			LowRiskContractsCount:    riskSummary.LowRiskContracts,
			Trend: func() []*pb.CompanyRiskTrendPoint {
				items := make([]*pb.CompanyRiskTrendPoint, 0, len(riskSummary.Trend))
				for _, point := range riskSummary.Trend {
					items = append(items, &pb.CompanyRiskTrendPoint{
						Period:         point.Period,
						RiskScore:      point.RiskScore,
						RiskLevel:      riskLevelToProto(point.RiskLevel),
						ContractsCount: point.ContractsCount,
					})
				}
				return items
			}(),
		},
	}, nil
}

func buildIndicatorSummaryStatsResponse(
	stats []modelcompanyindicators.IndicatorSummaryStat,
) []*pb.IndicatorSummaryStat {
	items := make([]*pb.IndicatorSummaryStat, 0, len(stats))
	for _, stat := range stats {
		items = append(items, &pb.IndicatorSummaryStat{
			IndicatorType:     stat.IndicatorType,
			TotalCount:        stat.TotalCount,
			SelectedYearCount: stat.SelectedYearCount,
			YearlyCounts:      buildIndicatorYearCountsResponse(stat.YearlyCounts),
			Breakdown:         buildIndicatorSummaryBreakdownResponse(stat.Breakdown),
		})
	}
	return items
}

func buildIndicatorSummaryBreakdownResponse(
	breakdown []modelcompanyindicators.IndicatorSummaryBreakdown,
) []*pb.IndicatorSummaryBreakdown {
	items := make([]*pb.IndicatorSummaryBreakdown, 0, len(breakdown))
	for _, item := range breakdown {
		items = append(items, &pb.IndicatorSummaryBreakdown{
			Key:               item.Key,
			Label:             item.Label,
			TotalCount:        item.TotalCount,
			SelectedYearCount: item.SelectedYearCount,
			YearlyCounts:      buildIndicatorYearCountsResponse(item.YearlyCounts),
		})
	}
	return items
}

func buildIndicatorYearCountsResponse(
	counts []modelcompanyindicators.IndicatorYearCount,
) []*pb.IndicatorYearCount {
	items := make([]*pb.IndicatorYearCount, 0, len(counts))
	for _, count := range counts {
		items = append(items, &pb.IndicatorYearCount{
			Year:  count.Year,
			Count: count.Count,
		})
	}
	return items
}
