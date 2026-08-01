package suspiciouscontracts

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

func toProtoContract(item model.Contract) *pb.SuspiciousContract {
	factors := make([]*pb.FactorBreakdown, 0, len(item.FactorBreakdown))
	for _, factor := range item.FactorBreakdown {
		factors = append(factors, &pb.FactorBreakdown{
			Factor:       factor.Factor,
			Weight:       factor.Weight,
			Value:        int32(factor.Value),
			Contribution: factor.Contribution,
			Precision:    factor.Precision,
		})
	}

	contract := &pb.SuspiciousContract{
		ContractId:       item.ContractID,
		ContractNumber:   item.ContractNumber,
		TrdBuyId:         item.TrdBuyID,
		CustomerBin:      item.CustomerBIN,
		CustomerName:     item.CustomerName,
		CustomerPid:      item.CustomerPID,
		SupplierBin:      item.SupplierBIN,
		SupplierName:     item.SupplierName,
		SupplierPid:      item.SupplierPID,
		ContractSum:      item.ContractSum,
		StatusId:         item.StatusID,
		LastUpdateDate:   timestamppb.New(item.LastUpdateDate),
		Score:            int32(item.Score),
		RiskLevel:        item.RiskLevel,
		TopReasons:       item.TopReasons,
		FactorBreakdowns: factors,
		Participants:     toProtoParticipants(item.Participants),
	}
	return contract
}
