package company_indicators

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
)

func (i *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *pb.GetCompanyIndicatorsRequest,
) (*pb.GetCompanyIndicatorsResponse, error) {
	return i.svc.GetCompanyIndicators(ctx, req)
}
