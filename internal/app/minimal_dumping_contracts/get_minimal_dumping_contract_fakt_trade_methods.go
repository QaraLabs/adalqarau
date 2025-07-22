package minimal_dumping_contracts

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
)

func (i *Implementation) GetMinimalDumpingContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetMinimalDumpingContractsFaktTradeMethodsRequest,
) (*pb.GetMinimalDumpingContractsFaktTradeMethodsResponse, error) {
	methods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"failed to get available fakt trade methods: %v",
			err,
		)
	}

	return &pb.GetMinimalDumpingContractsFaktTradeMethodsResponse{
		FaktTradeMethods: methods,
	}, nil
}
