package analysis

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/samber/lo"
)

type ContractDiff struct {
	ID                     int64                  `json:"id"`
	LastID                 int64                  `json:"last_id"`
	FirstID                int64                  `json:"first_id"`
	ContractSumDiffPercent *float64               `json:"contract_sum_diff_percent,omitempty"`
	MaxDiffPercent         *float64               `json:"max_diff_percent,omitempty"`
	CalculatedAt           string                 `json:"calculated_at,omitempty"`
	CustomerBIN            string                 `json:"customer_bin,omitempty"`
	SupplierBIN            string                 `json:"supplier_bin,omitempty"`
	FirstContractSum       *float64               `json:"first_contract_sum,omitempty"`
	LastContractSum        *float64               `json:"last_contract_sum,omitempty"`
	Customer               company.Company        `json:"customer"`
	Supplier               company.Company        `json:"supplier"`
	ContractCount          int                    `json:"contract_count"`
	RegionID               int32                  `json:"region_id"`
	FaktTradeName          string                 `json:"fakt_trade_name"`
	Status                 common.IndicatorStatus `json:"status"`
	Reason                 *string                `json:"reason,omitempty"`
	AssignedTo             *string                `json:"assigned_to,omitempty"`
	AssignedToName         *string                `json:"assigned_to_name,omitempty"`
	LastContractDate       *string                `json:"last_contract_date,omitempty"`
}

func (d *ContractDiff) ToProto() *pb.ContractSumIncrease {
	return &pb.ContractSumIncrease{
		Id:                     d.ID,
		LastId:                 d.LastID,
		FirstId:                d.FirstID,
		ContractSumDiffPercent: lo.FromPtr(d.ContractSumDiffPercent),
		Customer:               d.Customer.ToProtoCustomer(),
		Supplier:               d.Supplier.ToProtoSupplier(),
		RegionId:               d.RegionID,
		FaktTradeMethod:        d.FaktTradeName,
		Status:                 pbshared.IndicatorStatus(d.Status),
		Reason:                 d.Reason,
		AssignedTo:             d.AssignedTo,
		AssignedToName:         d.AssignedToName,
	}
}

func (d *ContractDiff) ToProtoSlice(contractDiffs []ContractDiff) []*pb.ContractSumIncrease {
	if len(contractDiffs) == 0 {
		return nil
	}

	pbContractDiffs := make([]*pb.ContractSumIncrease, 0, len(contractDiffs))
	for _, diff := range contractDiffs {
		pbContractDiffs = append(pbContractDiffs, diff.ToProto())
	}
	return pbContractDiffs
}
