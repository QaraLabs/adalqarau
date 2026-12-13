package contractsumincrease

import (
	"context"
	"log/slog"

	"connectrpc.com/connect"
	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetContractSumIncreasesByRootContractIds(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesByRootContractIdsRequest],
) (*connect.Response[pb.GetContractSumIncreasesByRootContractIdsResponse], error) {
	rootContractIDs := req.Msg.GetRootContractIds()
	impl.logger.DebugContext(ctx, "processing root contract ids", slog.Int("count", len(rootContractIDs)))

	if len(rootContractIDs) == 0 {
		impl.logger.WarnContext(ctx, "Empty root_contract_ids list received")
		return nil, apperror.Wrap(nil, apperror.ReasonRootContractIDsRequired, apperror.BadRequest)
	}

	results := make([]*pb.ContractSumIncreasesByRootContractIdResponse, len(rootContractIDs))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	for idx, rootContractID := range rootContractIDs {
		g.Go(func() error {
			responseItem, err := impl.processRootContractID(gctx, rootContractID)
			if err != nil {
				return err
			}
			results[idx] = responseItem
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonContractsFailed, apperror.Internal)
	}

	responseItems := make([]*pb.ContractSumIncreasesByRootContractIdResponse, 0, len(rootContractIDs))
	for _, item := range results {
		if item != nil {
			responseItems = append(responseItems, item)
		}
	}

	if len(responseItems) == 0 {
		impl.logger.WarnContext(ctx, "No contracts found for requested root contract ids", slog.Int("count", len(rootContractIDs)))
		return nil, apperror.Wrap(nil, apperror.ReasonRootContractsNotFound, apperror.NotFound)
	}

	return connect.NewResponse(&pb.GetContractSumIncreasesByRootContractIdsResponse{
		Contracts:   responseItems,
		LastUpdated: request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetLastUpdatedAt),
	}), nil
}

// processRootContractID returns the chain of one original contract, nil when
// there is none. A read that failed is an error: it says nothing about whether
// the chain exists, and the rest of the response would pass for complete.
func (impl *Implementation) processRootContractID(
	ctx context.Context,
	rootContractID int64,
) (*pb.ContractSumIncreasesByRootContractIdResponse, error) {
	if rootContractID <= 0 {
		impl.logger.ErrorContext(ctx, "Invalid root contract id", slog.Int64("root_contract_id", rootContractID))
		return nil, nil
	}

	contractDiff, contracts, err := impl.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		return nil, err
	}

	if contractDiff == nil {
		impl.logger.WarnContext(ctx, "No contract diff found for root contract id", slog.Int64("root_contract_id", rootContractID))
		return nil, nil
	}

	return &pb.ContractSumIncreasesByRootContractIdResponse{
		RootContractId:       rootContractID,
		ContractSumIncreases: []*pb.ContractSumIncrease{toProtoContractDiff(*contractDiff)},
		Contracts:            protomapping.ContractsToProto(contracts),
	}, nil
}
