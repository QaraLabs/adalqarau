package company_indicators

import (
	"context"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *pb.GetCompanyIndicatorsSummaryRequest,
) (*pb.GetCompanyIndicatorsSummaryResponse, error) {
	// Validate BIN
	if req.GetBin() == "" {
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	// Get company info
	companyInfo, err := s.customerSupplierRepo.GetCompanyByBIN(ctx, req.GetBin())
	if err != nil {
		return nil, human_error.NotFound(err, "Не удалось получить информацию о компании")
	}

	year := int32(0)
	if req.Year != nil {
		year = req.GetYear()
	}

	// Get summary
	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, req.GetBin(), year)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить сводку по компании")
	}

	riskSummary, err := s.repo.GetCompanyRiskSummary(ctx, req.GetBin(), year)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить индекс риска компании")
	}

	lastUpdated, _ := s.repo.GetLastUpdatedAt(ctx)

	return &pb.GetCompanyIndicatorsSummaryResponse{
		Company: &pb.CompanyInfo{
			Bin:       companyInfo.BIN,
			Name:      companyInfo.NameRu,
			FullName:  companyInfo.FullNameRu,
			Pid:       companyInfo.PID,
			RiskScore: riskSummary.RiskScore,
			RiskLevel: riskLevelToProto(riskSummary.RiskLevel),
		},
		Summary: &pb.IndicatorSummary{
			TotalCount:                          summary.TotalCount,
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
