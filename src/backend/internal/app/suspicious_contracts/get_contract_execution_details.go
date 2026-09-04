package suspiciouscontracts

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetContractExecutionDetails(
	ctx context.Context,
	req *connect.Request[pb.GetContractExecutionDetailsRequest],
) (*connect.Response[pb.GetContractExecutionDetailsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetContractExecutionDetails"

	if req.Msg.GetContractId() <= 0 {
		return nil, human_error.BadRequest(nil, "contractId должен быть положительным")
	}
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить данные пользователя", human_error.Internal)
	}
	allowedRegionIDs, _ := ctxInfo.Regions.AccessFilterInt64s()
	details, err := impl.svc.GetExecutionDetails(ctx, req.Msg.GetContractId(), allowedRegionIDs)
	if errors.Is(err, model.ErrContractNotFound) {
		return nil, human_error.NotFound(err, "Договор не найден")
	}
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить исполнение договора", human_error.Internal)
	}
	return connect.NewResponse(&pb.GetContractExecutionDetailsResponse{Details: executionDetailsToProto(details)}), nil
}

func executionDetailsToProto(details model.ExecutionDetails) *pb.ContractExecutionDetails {
	events := make([]*pb.ContractExecutionEvent, 0, len(details.Events))
	for _, event := range details.Events {
		events = append(events, &pb.ContractExecutionEvent{
			Type: event.Type, SourceId: event.SourceID, ContractId: event.ContractID,
			Date: event.Date, Amount: event.Amount, Currency: event.Currency,
			ExchangeRate: event.ExchangeRate, Number: event.Number, StatusId: event.StatusID,
			StatusName: event.StatusName, StatusNameKk: event.StatusNameKk, Revoked: event.Revoked,
			OverdueDays: event.OverdueDays, FineSum: event.FineSum,
		})
	}
	amendments := make([]*pb.ContractAmendment, 0, len(details.Amendments))
	for _, amendment := range details.Amendments {
		amendments = append(amendments, &pb.ContractAmendment{
			ContractId: amendment.ContractID, ParentId: amendment.ParentID,
			ContractTypeId: amendment.ContractTypeID, ContractSum: amendment.ContractSum,
			ActualSum: amendment.ActualSum, StatusId: amendment.StatusID,
			StatusName: amendment.StatusName, StatusNameKk: amendment.StatusNameKk,
			SignedAt: amendment.SignedAt, UpdatedAt: amendment.UpdatedAt, Deleted: amendment.Deleted,
		})
	}
	return &pb.ContractExecutionDetails{
		ContractId: details.ContractID, StatusId: details.StatusID,
		StatusName: details.StatusName, StatusNameKk: details.StatusNameKk,
		Deleted: details.Deleted, ActualSum: details.ActualSum,
		CancellationBasisId: details.CancellationBasisID,
		CancellationBasis:   details.CancellationBasis, CancellationBasisKk: details.CancellationBasisKk,
		SignedAt: details.SignedAt, ElectronicEndAt: details.ElectronicEndAt,
		PlannedExecutionAt: details.PlannedExecutionAt, ActualExecutionAt: details.ActualExecutionAt,
		EndedAt: details.EndedAt, Currency: details.Currency, ExchangeRate: details.ExchangeRate,
		Events: events, Amendments: amendments,
	}
}
