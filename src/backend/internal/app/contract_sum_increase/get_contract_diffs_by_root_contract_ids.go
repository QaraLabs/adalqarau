package contractsumincrease

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractSumIncreasesByRootContractIds(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesByRootContractIdsRequest],
) (*connect.Response[pb.GetContractSumIncreasesByRootContractIdsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreasesByRootContractIds"

	rootContractIDs := req.Msg.GetRootContractIds()
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s: START - Received request with %d root_contract_ids: %v",
			op,
			len(rootContractIDs),
			rootContractIDs,
		))

	if len(rootContractIDs) == 0 {
		impl.logger.WarnContext(ctx, fmt.Sprintf("%s: Empty root_contract_ids list received", op))
		return nil, apperror.Wrap(
			op,
			nil,
			apperror.ReasonRootContractIDsRequired,
			apperror.BadRequest,
		)
	}

	var responseItems []*pb.ContractSumIncreasesByRootContractIdResponse

	for idx, rootContractID := range rootContractIDs {
		impl.logger.DebugContext(
			ctx,
			fmt.Sprintf("%s: Processing root_contract_id[%d/%d]: %d",
				op,
				idx+1,
				len(rootContractIDs),
				rootContractID,
			))
		if responseItem := impl.processRootContractID(
			ctx,
			rootContractID,
			op,
		); responseItem != nil {
			responseItems = append(responseItems, responseItem)
			impl.logger.DebugContext(
				ctx,
				fmt.Sprintf("%s: Successfully processed root_contract_id=%d, total responses so far: %d",
					op,
					rootContractID,
					len(responseItems),
				))
		} else {
			impl.logger.DebugContext(
				ctx,
				fmt.Sprintf("%s: No response item returned for root_contract_id=%d",
					op,
					rootContractID,
				))
		}
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s: Finished processing all root_contract_ids. Total successful responses: %d out of %d",
			op,
			len(responseItems),
			len(rootContractIDs),
		))

	if len(responseItems) == 0 {
		impl.logger.WarnContext(
			ctx,
			fmt.Sprintf("%s: No contracts found for any of the %d root_contract_ids: %v",
				op,
				len(rootContractIDs),
				rootContractIDs,
			))
		return nil, apperror.Wrap(
			op,
			nil,
			apperror.ReasonRootContractsNotFound,
			apperror.NotFound,
		)
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s: COMPLETE - Returning response with %d contract items",
			op,
			len(responseItems),
		))

	return connect.NewResponse(&pb.GetContractSumIncreasesByRootContractIdsResponse{
		Contracts:   responseItems,
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetLastUpdatedAt, op),
	}), nil
}

func (impl *Implementation) processRootContractID(
	ctx context.Context,
	rootContractID int64,
	op string,
) *pb.ContractSumIncreasesByRootContractIdResponse {
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s.processRootContractID: START - Processing rootContractID=%d",
			op,
			rootContractID,
		))

	if rootContractID <= 0 {
		impl.logger.ErrorContext(
			ctx,
			fmt.Sprintf("%s.processRootContractID: Invalid root_contract_id=%d (must be > 0)",
				op,
				rootContractID,
			))
		return nil
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s.processRootContractID: Calling service GetContractDiffsByRootContractID for rootContractID=%d",
			op,
			rootContractID,
		))

	contractDiff, contracts, err := impl.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		impl.logger.ErrorContext(
			ctx,
			fmt.Sprintf("%s.processRootContractID: ERROR - Failed to fetch contract diffs for root_contract_id=%d, error: %v",
				op,
				rootContractID,
				err,
			))
		return nil
	}

	if contractDiff == nil {
		impl.logger.WarnContext(
			ctx,
			fmt.Sprintf("%s.processRootContractID: No contract diff found for root_contract_id=%d (service returned nil)",
				op,
				rootContractID,
			))
		return nil
	}

	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s.processRootContractID: SUCCESS - Found contractDiff ID=%d with %d contracts for rootContractID=%d",
			op,
			contractDiff.ID,
			len(contracts),
			rootContractID,
		))

	// Log contract diff details
	impl.logger.DebugContext(
		ctx,
		fmt.Sprintf("%s.processRootContractID: ContractDiff details - FirstID=%d, LastID=%d, CustomerBIN=%s, SupplierBIN=%s, ContractSumDiffPercent=%v",
			op,
			contractDiff.FirstID,
			contractDiff.LastID,
			contractDiff.CustomerBIN,
			contractDiff.SupplierBIN,
			formatFloat64Ptr(contractDiff.ContractSumDiffPercent),
		))

	return &pb.ContractSumIncreasesByRootContractIdResponse{
		RootContractId:       rootContractID,
		ContractSumIncreases: []*pb.ContractSumIncrease{toProtoContractDiff(*contractDiff)},
		Contracts:            protomapping.ContractsToProto(contracts),
	}
}

// formatFloat64Ptr formats a *float64 value for logging, returning "nil" if the pointer is nil.
func formatFloat64Ptr(v *float64) string {
	if v == nil {
		return "nil"
	}
	return fmt.Sprintf("%.4f", *v)
}
