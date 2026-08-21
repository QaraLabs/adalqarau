package contractsumincrease

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) GetContractSumIncreasesByRootContractIds(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesByRootContractIdsRequest],
) (*connect.Response[pb.GetContractSumIncreasesByRootContractIdsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreasesByRootContractIds"

	rootContractIDs := req.Msg.GetRootContractIds()
	logger.Debugf(
		ctx,
		"%s: START - Received request with %d root_contract_ids: %v",
		op,
		len(rootContractIDs),
		rootContractIDs,
	)

	if len(rootContractIDs) == 0 {
		logger.Warnf(ctx, "%s: Empty root_contract_ids list received", op)
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Пустой список root_contract_ids",
			human_error.BadRequest,
		)
	}

	var responseItems []*pb.ContractSumIncreasesByRootContractIdResponse

	for idx, rootContractID := range rootContractIDs {
		logger.Debugf(
			ctx,
			"%s: Processing root_contract_id[%d/%d]: %d",
			op,
			idx+1,
			len(rootContractIDs),
			rootContractID,
		)
		if responseItem := impl.processRootContractID(
			ctx,
			rootContractID,
			op,
		); responseItem != nil {
			responseItems = append(responseItems, responseItem)
			logger.Debugf(
				ctx,
				"%s: Successfully processed root_contract_id=%d, total responses so far: %d",
				op,
				rootContractID,
				len(responseItems),
			)
		} else {
			logger.Debugf(
				ctx,
				"%s: No response item returned for root_contract_id=%d",
				op,
				rootContractID,
			)
		}
	}

	logger.Debugf(
		ctx,
		"%s: Finished processing all root_contract_ids. Total successful responses: %d out of %d",
		op,
		len(responseItems),
		len(rootContractIDs),
	)

	if len(responseItems) == 0 {
		logger.Warnf(
			ctx,
			"%s: No contracts found for any of the %d root_contract_ids: %v",
			op,
			len(rootContractIDs),
			rootContractIDs,
		)
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Не удалось найти договоры по указанным идентификаторам основных договоров",
			human_error.NotFound,
		)
	}

	logger.Debugf(
		ctx,
		"%s: COMPLETE - Returning response with %d contract items",
		op,
		len(responseItems),
	)

	return connect.NewResponse(&pb.GetContractSumIncreasesByRootContractIdsResponse{
		Contracts:   responseItems,
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
}

func (impl *Implementation) processRootContractID(
	ctx context.Context,
	rootContractID int64,
	op string,
) *pb.ContractSumIncreasesByRootContractIdResponse {
	logger.Debugf(
		ctx,
		"%s.processRootContractID: START - Processing rootContractID=%d",
		op,
		rootContractID,
	)

	if rootContractID <= 0 {
		logger.Errorf(
			ctx,
			"%s.processRootContractID: Invalid root_contract_id=%d (must be > 0)",
			op,
			rootContractID,
		)
		return nil
	}

	logger.Debugf(
		ctx,
		"%s.processRootContractID: Calling service GetContractDiffsByRootContractID for rootContractID=%d",
		op,
		rootContractID,
	)

	contractDiff, contracts, err := impl.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s.processRootContractID: ERROR - Failed to fetch contract diffs for root_contract_id=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil
	}

	if contractDiff == nil {
		logger.Warnf(
			ctx,
			"%s.processRootContractID: No contract diff found for root_contract_id=%d (service returned nil)",
			op,
			rootContractID,
		)
		return nil
	}

	logger.Debugf(
		ctx,
		"%s.processRootContractID: SUCCESS - Found contractDiff ID=%d with %d contracts for rootContractID=%d",
		op,
		contractDiff.ID,
		len(contracts),
		rootContractID,
	)

	// Log contract diff details
	logger.Debugf(
		ctx,
		"%s.processRootContractID: ContractDiff details - FirstID=%d, LastID=%d, CustomerBIN=%s, SupplierBIN=%s, ContractSumDiffPercent=%v",
		op,
		contractDiff.FirstID,
		contractDiff.LastID,
		contractDiff.CustomerBIN,
		contractDiff.SupplierBIN,
		formatFloat64Ptr(contractDiff.ContractSumDiffPercent),
	)

	return &pb.ContractSumIncreasesByRootContractIdResponse{
		RootContractId:       rootContractID,
		ContractSumIncreases: []*pb.ContractSumIncrease{toProtoContractDiff(*contractDiff)},
		Contracts:            new(contract.Contract).ToContractsProto(contracts),
	}
}

// formatFloat64Ptr formats a *float64 value for logging, returning "nil" if the pointer is nil.
func formatFloat64Ptr(v *float64) string {
	if v == nil {
		return "nil"
	}
	return fmt.Sprintf("%.4f", *v)
}
