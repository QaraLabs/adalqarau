package anomalous_prices

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"
)

func (i *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *pb.UpdateAnomalousPriceRequest,
) (*pb.UpdateAnomalousPriceResponse, error) {
	var reason *string
	if reqReason := req.GetReason(); reqReason != "" {
		reason = &reqReason
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, err
	}

	err = i.svc.UpdateStatus(ctx, req.GetId(), int(req.GetStatus()), reason, ctxInfo.Username)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateAnomalousPriceResponse{Success: true}, nil
}
