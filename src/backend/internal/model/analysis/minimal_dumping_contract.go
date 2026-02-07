//nolint:dupl // Similar structure to DumpingContract but different proto types
package analysis

import (
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/minimal_dumping/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
)

type MinimalDumpingContract struct {
	DumpingContractBase
}

func (d *MinimalDumpingContract) ToProto() *pb.MinimalDumpingContract {
	var reason *string
	if d.Reason != "" {
		reason = &d.Reason
	}
	return &pb.MinimalDumpingContract{
		Id:                d.ID,
		DumpingPercentage: d.DumpingPercentage,
		TotalPlannedSum:   d.TotalPlannedSum,
		TotalContractSum:  d.TotalContractSum,
		FaktTradeMethod:   d.FaktTradeName,
		Customer:          d.Customer.ToProtoCustomer(),
		Supplier:          d.Supplier.ToProtoSupplier(),
		Status:            pbshared.IndicatorStatus(d.Status),
		Reason:            reason,
		AssignedTo:        d.AssignedTo,
		AssignedToName:    d.AssignedToName,
	}
}

func (d *MinimalDumpingContract) ToProtoSlice(
	contracts []MinimalDumpingContract,
) []*pb.MinimalDumpingContract {
	var pbContracts []*pb.MinimalDumpingContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
