package anomalous_prices

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
)

func (i *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *pb.UpdateAnomalousPriceRequest,
) (*pb.UpdateAnomalousPriceResponse, error) {
	var reason *string
	if reqReason := req.GetReason(); reqReason != "" {
		reason = &reqReason
	}

	err := i.svc.UpdateStatus(ctx, req.GetId(), int(req.GetStatus()), reason)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateAnomalousPriceResponse{Success: true}, nil
}
