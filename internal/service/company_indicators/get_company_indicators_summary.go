package company_indicators

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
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

	return &pb.GetCompanyIndicatorsSummaryResponse{
		Company: &pb.CompanyInfo{
			Bin:      companyInfo.BIN,
			Name:     companyInfo.NameRu,
			FullName: companyInfo.FullNameRu,
			Pid:      companyInfo.PID,
		},
		Summary: &pb.IndicatorSummary{
			TotalCount:                          summary.TotalCount,
			DumpingContractsCount:               summary.DumpingContractsCount,
			MinimalDumpingContractsCount:        summary.MinimalDumpingContractsCount,
			ContractDiffCount:                   summary.ContractDiffCount,
			CustomerSupplierPairCount:           summary.CustomerSupplierPairCount,
			ProblematicContractsCount:           summary.ProblematicContractsCount,
			FrequentCobiddersCount:              summary.FrequentCobiddersCount,
			AnomalousPricesCount:                summary.AnomalousPricesCount,
			CustomerSupplierPairYearlyCount:     summary.CustomerSupplierPairYearlyCount,
			FrequentCobiddersPairsCount:         summary.FrequentCobiddersPairsCount,
			FrequentCobiddersTriplesCount:       summary.FrequentCobiddersTriplesCount,
			FrequentCobiddersQuadruplesCount:    summary.FrequentCobiddersQuadruplesCount,
			FrequentCobiddersPairsYearlyCount:   summary.FrequentCobiddersPairsYearlyCount,
			FrequentCobiddersTriplesYearlyCount: summary.FrequentCobiddersTriplesYearlyCount,
			FrequentCobiddersQuadruplesYearlyCount: summary.FrequentCobiddersQuadruplesYearlyCount,
		},
	}, nil
}
