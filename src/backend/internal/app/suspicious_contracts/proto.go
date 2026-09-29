package suspiciouscontracts

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

var futureAdminOnlySuspiciousFactors = map[string]string{
	"direct_award_concentration":   indicatormodel.DirectAwardConcentration,
	"repeated_need":                indicatormodel.RepeatedNeed,
	"multi_supplier_fragmentation": indicatormodel.MultiSupplierFragmentation,
	"payment_without_act":          indicatormodel.PaymentWithoutAct,
	"shared_supplier_contacts":     indicatormodel.SharedSupplierContacts,
	"anomalous_prepayment":         indicatormodel.AnomalousPrepayment,
}

func toProtoContract(item model.Contract, isAdmin bool) *pb.SuspiciousContract {
	factors := make([]*pb.FactorBreakdown, 0, len(item.FactorBreakdown))
	topReasons := item.TopReasons
	if !isAdmin {
		topReasons = nil
	}

	for _, factor := range item.FactorBreakdown {
		if !isAdmin && isAdminOnlyFutureWorkFactor(factor.Factor) {
			continue
		}
		factors = append(factors, &pb.FactorBreakdown{
			Factor:       factor.Factor,
			Weight:       factor.Weight,
			Value:        int32(factor.Value),
			Contribution: factor.Contribution,
			Available:    &factor.Available,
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
		TopReasons:       topReasons,
		FactorBreakdowns: factors,
		Participants:     toProtoParticipants(item.Participants),
	}
	return contract
}

func isAdminOnlyFutureWorkFactor(factor string) bool {
	if factor == "collusive_competition" || factor == "dumping_early_sum_increase" {
		return true
	}

	indicatorID, ok := futureAdminOnlySuspiciousFactors[factor]
	if !ok {
		return false
	}

	definition, exists := indicatormodel.Lookup(indicatorID)
	return exists && definition.Access == indicatormodel.AccessAdminFeature
}
