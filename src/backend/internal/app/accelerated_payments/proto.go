package acceleratedpayments

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
)

func toProtoProblematicContract(contract analysis.ProblematicContract) *pb.AcceleratedPayment {
	return &pb.AcceleratedPayment{
		Id:                contract.ID,
		ContractNumberSys: contract.ContractNumberSys,
		Crdate:            contract.CrDate,
		PayDate:           contract.PayDate,
		ActTypes:          contract.ActTypes,
		PaySum:            contract.PaySum,
		Supplier:          protomapping.ToProtoSupplier(contract.Supplier),
		Customer:          protomapping.ToProtoCustomer(contract.Customer),
		RegionId:          contract.RegionID,
		FaktTradeMethod:   contract.FaktTradeName,
		Year:              contract.Year,
	}
}

func toProtoProblematicContracts(
	contracts []analysis.ProblematicContract,
) []*pb.AcceleratedPayment {
	if len(contracts) == 0 {
		return nil
	}

	result := make([]*pb.AcceleratedPayment, 0, len(contracts))
	for _, contract := range contracts {
		result = append(result, toProtoProblematicContract(contract))
	}
	return result
}
