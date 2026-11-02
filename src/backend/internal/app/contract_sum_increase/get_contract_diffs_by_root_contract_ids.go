package contractsumincrease

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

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
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("START - Received request with %d root_contract_ids: %v",
			len(rootContractIDs),
			rootContractIDs,
		))

	if len(rootContractIDs) == 0 {
		impl.logger.WarnContext(ctx, "Empty root_contract_ids list received")
		return nil, apperror.Wrap(nil, apperror.ReasonRootContractIDsRequired, apperror.BadRequest)
	}

	var responseItems []*pb.ContractSumIncreasesByRootContractIdResponse

	for idx, rootContractID := range rootContractIDs {
		impl.logger.DebugContext(
			ctx,
			fmt.Sprintf("Processing root_contract_id[%d/%d]: %d",
				idx+1,
				len(rootContractIDs),
				rootContractID,
			))
		responseItem, err := impl.processRootContractID(ctx, rootContractID)
		if err != nil {
			return nil, apperror.Wrap(err, apperror.ReasonContractsFailed, apperror.Internal)
		}
		if responseItem != nil {
			responseItems = append(responseItems, responseItem)
			impl.logger.DebugContext(
				ctx,
				fmt.Sprintf("Successfully processed root_contract_id=%d, total responses so far: %d",
					rootContractID,
					len(responseItems),
				))
		} else {
			impl.logger.DebugContext(
				ctx,
				fmt.Sprintf("No response item returned for root_contract_id=%d",
					rootContractID,
				))
		}
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("Finished processing all root_contract_ids. Total successful responses: %d out of %d",
			len(responseItems),
			len(rootContractIDs),
		))

	if len(responseItems) == 0 {
		impl.logger.WarnContext(
			ctx,
			fmt.Sprintf("No contracts found for any of the %d root_contract_ids: %v",
				len(rootContractIDs),
				rootContractIDs,
			))
		return nil, apperror.Wrap(nil, apperror.ReasonRootContractsNotFound, apperror.NotFound)
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("COMPLETE - Returning response with %d contract items",
			len(responseItems),
		))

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
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("START - Processing rootContractID=%d",
			rootContractID,
		))

	if rootContractID <= 0 {
		impl.logger.ErrorContext(
			ctx,
			fmt.Sprintf("Invalid root_contract_id=%d (must be > 0)",
				rootContractID,
			))
		return nil, nil
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("Calling service GetContractDiffsByRootContractID for rootContractID=%d",
			rootContractID,
		))

	contractDiff, contracts, err := impl.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		return nil, err
	}

	if contractDiff == nil {
		impl.logger.WarnContext(
			ctx,
			fmt.Sprintf("No contract diff found for root_contract_id=%d (service returned nil)",
				rootContractID,
			))
		return nil, nil
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("SUCCESS - Found contractDiff ID=%d with %d contracts for rootContractID=%d",
			contractDiff.ID,
			len(contracts),
			rootContractID,
		))

	// Log contract diff details
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("ContractDiff details - FirstID=%d, LastID=%d, ContractSumDiffPercent=%v",
			contractDiff.FirstID,
			contractDiff.LastID,
			formatFloat64Ptr(contractDiff.ContractSumDiffPercent),
		))

	return &pb.ContractSumIncreasesByRootContractIdResponse{
		RootContractId:       rootContractID,
		ContractSumIncreases: []*pb.ContractSumIncrease{toProtoContractDiff(*contractDiff)},
		Contracts:            protomapping.ContractsToProto(contracts),
	}, nil
}

// formatFloat64Ptr formats a *float64 value for logging, returning "nil" if the pointer is nil.
func formatFloat64Ptr(v *float64) string {
	if v == nil {
		return "nil"
	}
	return fmt.Sprintf("%.4f", *v)
}
