package company_indicators

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
)

func (i *Implementation) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *pb.GetCompanyIndicatorsSummaryRequest,
) (*pb.GetCompanyIndicatorsSummaryResponse, error) {
	return i.svc.GetCompanyIndicatorsSummary(ctx, req)
}
